/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"RelayerDeploy/config"
	"RelayerDeploy/utils"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

type MakeValidatorsAcc struct {
	Wg sync.WaitGroup
}

func GenerateKeys(ctx context.Context, cli *client.Client, con *types.Container, amount int) ([]*KeyJSON, error) {
	keys := make([]*KeyJSON, 0)
	const retries = 5

	for i := 0; i < amount; i++ {
		key := &KeyJSON{}
		j := 0

		for ; j < retries; j++ {
			u := uuid.New()

			// Command to generate a key for the relayer
			key_json, err := utils.ContainerExec(ctx, cli, con,
				[]string{"batond", "keys", "add", fmt.Sprintf("key-%s", u.String()), "--output", "json", "--keyring-backend", "test"}, false, true)

			if err != nil {
				return nil, err
			}

			// Store output
			err = json.Unmarshal(key_json, key)
			if err == nil {
				break
			}

			fmt.Printf("Error: %s\n", err.Error())
		}

		if j == retries {
			return nil, fmt.Errorf("reached max retries: %d", retries)
		}

		key.ContainerName = con.Names[0][1:] // removes leading slash

		fmt.Printf("Generating Key %s: %v\n\n", con.Names[0], *key)
		keys = append(keys, key)
	}

	return keys, nil
}

func TransferFunds(ctx context.Context, cli *client.Client, con *types.Container, address string) error {
	type Balance struct {
		Denom  string `json:"denom"`
		Amount string `json:"amount"`
	}

	type Balances struct {
		Balances []Balance `json:"balances"`
	}

	completed := false
	retry := 25

	for !completed && retry > 0 {
		_, err := utils.ContainerExec(ctx, cli, con, []string{"/go/bin/batond", "tx", "bank",
			"send", "alice", address, "10000000000000000stake", "--gas", "auto", "--from", "alice", "-y"}, false, true)
		if err != nil {
			return err
		}

		// Check that there is a balance
		o, err := utils.ContainerExec(ctx, cli, con, []string{"/go/bin/batond", "query", "bank",
			"balances", address, "--output", "json"}, false, true)
		if err != nil {
			return err
		}

		var balances Balances
		err = json.Unmarshal(o, &balances)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}

		for _, b := range balances.Balances {
			if b.Denom == "stake" {
				fmt.Printf("Balance transfered to %s\n", address)
				return nil
			}
		}

		retry--
	}

	return fmt.Errorf("correct amount or denom not transfered to %s on chain %s", address, con.Names[0])
}

// GatherKeys processes the container
func GatherKeys(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	calibrate_acc, ok := acc.(*CalibrateAcc)
	if !ok {
		return errors.New("incorrect type for calibrate accumulator")
	}

	bi := utils.GetContainerIndex(con)
	calibrate_acc.Wg.Add(1)

	process := func(baton_con types.Container, baton_index int64) error {
		defer calibrate_acc.Wg.Done()

		for i := 0; i < int(calibrate_acc.Replicas); i++ {
			// Generate the keys
			keys, err := GenerateKeys(ctx, cli, &baton_con, 1)
			for err != nil {
				return err
			}
			(*calibrate_acc).Keys[baton_index] = append((*calibrate_acc).Keys[baton_index], keys[0])

			// Transfer funds to the account
			err = TransferFunds(ctx, cli, &baton_con, keys[0].Address)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
		}

		return nil
	}

	go process(*con, bi)

	return nil
}

// calibrateCmd represents the calibrate command
var calibrateCmd = &cobra.Command{
	Use:   "calibrate",
	Short: "Provide relayer with accounts to transact on blockchains.",
	Long: `The relayer needs to have accounts on each of the blockchains to
	execute transactions and perform connection/channel handshakes. This command will
	go to each of the running baton blockchains (docker containers) and generate accounts
	for the relayer. It will then populate configuration information that can later be
	tweaked.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Get path to the relayer source code
		rly_dir := os.Getenv("RELAYER_DIR")
		baton_dir := os.Getenv("BATON_DIR")

		// Get the number of replicas
		relayers, err := cmd.Flags().GetUint64("relayers")
		if err != nil {
			relayers = 1
		}

		// Start the relayer
		ctx := config.WithConfigContext(context.Background())
		err = utils.StartRelayer(ctx, relayers, rly_dir, baton_dir)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}

		// Get the number of baton chains
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		num_chains := uint64(len(baton_containers))

		// Generate the keys on each blockchain for each relayer
		calibrate_acc := NewCalibrateAcc(relayers, num_chains)
		utils.IterateContainers(utils.SERVICE_LEADER, GatherKeys, calibrate_acc)
		calibrate_acc.Wg.Wait()

		// Check that the relayers are running
		check_relayer_running := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			if con.State != "running" {
				return errors.New("relayer not running")
			}

			return nil
		}

		// Save keys on relayer
		save_keys := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			cal_acc, ok := acc.(*CalibrateAcc)
			if !ok {
				return errors.New("incorrect type for calibrate accumulator")
			}

			relayer_index := utils.GetContainerIndex(con)
			// fmt.Printf("Got index %d for container %s\n", relayer_index, con.Names[0])

			cal_acc.Wg.Add(1)
			configure_keys := func(rly_con types.Container, i int64) {
				defer cal_acc.Wg.Done()

				// Initialize relayer
				_, err := utils.ContainerExec(ctx, cli, &rly_con, []string{"rm", "-rf", "/root/.relayer/"}, false, false)
				if err != nil {
					return
				}

				_, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "config", "init"}, false, false)
				if err != nil {
					return
				}

				// Load config
				for _, key := range (*cal_acc).Keys {
					chain_id, _ := strconv.ParseInt(strings.Split(key[i].ContainerName, ".")[1], 10, 64)
					fmt.Printf("Relayer %d with chain %d\n", i, chain_id)

					_, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"cp", "/go/baton/external/chain-config.json",
						fmt.Sprintf("/go/baton/external/chain%d-config.json", chain_id)}, false, false)
					if err != nil {
						return
					}

					_, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"sed", "-i",
						fmt.Sprintf("s/baton-0/baton-%d/g", chain_id), fmt.Sprintf("/go/baton/external/chain%d-config.json", chain_id)}, false, false)
					if err != nil {
						return
					}

					_, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"sed", "-i",
						fmt.Sprintf("s/chain0/%s/g", key[i].ContainerName), fmt.Sprintf("/go/baton/external/chain%d-config.json", chain_id)}, false, false)
					if err != nil {
						return
					}

					_, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "chains", "add", "--file",
						fmt.Sprintf("chain%d-config.json", chain_id), fmt.Sprintf("baton-%d", chain_id)}, false, false)
					if err != nil {
						return
					}

					fmt.Printf("Assigning relayer: %v\n", []string{"rly", "keys", "restore", fmt.Sprintf("baton-%d", chain_id),
						fmt.Sprintf("k%d", chain_id), fmt.Sprintf("\"%s\"", key[i].Mnemonic)})

					o, err := utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "keys", "restore", fmt.Sprintf("baton-%d", chain_id),
						fmt.Sprintf("k%d", chain_id), key[i].Mnemonic}, false, true)
					if err != nil {
						return
					}

					fmt.Printf("Key set %s: %s\n", fmt.Sprintf("baton-%d", chain_id), string(o))

					o, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "keys", "use", fmt.Sprintf("baton-%d", chain_id),
						fmt.Sprintf("k%d", chain_id)}, false, true)
					if err != nil {
						return
					}
					fmt.Printf("%s\n", string(o))
				}
			}

			go configure_keys(*con, relayer_index)

			return nil
		}
		_ = save_keys
		_ = check_relayer_running

		// Wait for all relayers to start running
		err = utils.IterateContainers(utils.SERVICE_RELAYER, check_relayer_running, nil)
		for err != nil {
			time.Sleep(2 * time.Second)
			err = utils.IterateContainers(utils.SERVICE_RELAYER, check_relayer_running, nil)
		}

		// Configure keys on each of the relayers
		utils.IterateContainers(utils.SERVICE_RELAYER, save_keys, calibrate_acc)
		calibrate_acc.Wg.Wait()
	},
}

// keygenCmd represents the key generation command
var keygenCmd = &cobra.Command{
	Use:   "keygen num_keys",
	Args:  withUsage(cobra.MinimumNArgs(1)),
	Short: "Generate 'num_keys' keys.",
	Long:  `Generate 'num_keys' keys.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		nk, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return err
		}

		// Get the number of baton chains
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		num_chains := uint64(len(baton_containers))

		// Generate the keys on each blockchain for each relayer
		calibrate_acc := NewCalibrateAcc(nk, num_chains)
		utils.IterateContainers(utils.SERVICE_LEADER, GatherKeys, calibrate_acc)
		calibrate_acc.Wg.Wait()

		return nil
	},
}

// makePeersValidatorsCmd will assign keys to Baton peers so that
// they can also be validators
var makePeersValidatorsCmd = &cobra.Command{
	Use:   "makePeersValidators",
	Short: "Gives peers keys so that they can be validators.",
	Long:  `Gives peers keys so that they can be validators.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := config.WithConfigContext(context.Background())
		conf, err := config.NewConfig(ctx)
		if err != nil {
			return err
		}

		conf.Lock()
		conf_data, err := conf.Read()
		conf.UnLock()

		if err != nil {
			return err
		}

		pv_acc := NewCalibrateAcc(conf_data.NumPeers, uint64(len(conf_data.Chains)))
		utils.IterateContainers(utils.SERVICE_LEADER, GatherKeys, pv_acc)
		pv_acc.Wg.Wait()

		make_validators := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			cal_acc, ok := acc.(*CalibrateAcc)
			if !ok {
				return errors.New("incorrect type for calibrate accumulator")
			}
			cal_acc.Wg.Add(1)

			chain_id := utils.GetPeerChainID(con, int(pv_acc.Replicas))

			go func(baton_con types.Container, cid string) error {
				defer cal_acc.Wg.Done()

				u := uuid.New()
				peers_index := int(utils.GetPeersIndex(&baton_con, int(pv_acc.Replicas)))
				baton_index := int(utils.GetBatonIndexForPeer(&baton_con, int(pv_acc.Replicas)))
				key_name := fmt.Sprintf("validator-%s", u)

				_, err := utils.ContainerExec(ctx, cli, &baton_con,
					[]string{"/bin/bash", "-c", fmt.Sprintf("echo 'echo %s | batond keys add %s --recover --keyring-backend test' > /root/.baton/recover.sh",
						fmt.Sprintf("'\"'\"'%s'\"'\"'", cal_acc.Keys[baton_index][peers_index].Mnemonic), key_name)}, false, false)
				if err != nil {
					return err
				}

				_, err = utils.ContainerExec(ctx, cli, &baton_con,
					[]string{"/bin/bash", "-c", "chmod 777 /root/.baton/recover.sh"}, false, false)
				if err != nil {
					return err
				}

				o, err := utils.ContainerExec(ctx, cli, &baton_con,
					[]string{"/bin/bash", "-c", "/root/.baton/recover.sh"}, false, true)
				if err != nil {
					return err
				}
				fmt.Printf("%s\n", string(o))

				o, err = utils.ContainerExec(ctx, cli, &baton_con,
					[]string{"batond", "tendermint", "show-validator"}, false, true)
				if err != nil {
					return err
				}

				// tx staking create-validator --amount=1000000000000000000000${STAKING_TOKEN} --chain-id $CHAINID --pubkey=\"\$(./${BINARY} tendermint show-validator --home /${2})\" --moniker=$MONIKER --commission-rate=\"0.1\" --commission-max-rate=\"0.20\" --commission-max-change-rate=\"0.01\" --gas=\"auto\"
				o, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "tx", "staking", "create-validator", "--amount=5000000000000000stake", fmt.Sprintf("--pubkey=%s", string(o)),
					"--commission-rate=0.1", "--commission-max-rate=0.20", "--commission-max-change-rate=0.01", "--min-self-delegation=1", "--gas=auto", "--keyring-backend=test", fmt.Sprintf("--from=%s", cal_acc.Keys[baton_index][peers_index].Address), "-y"}, false, true)
				if err != nil {
					return err
				}
				fmt.Printf("%s %s %d: %s\n", cid, baton_con.Names[0], baton_index, string(o))

				return nil
			}(*con, chain_id)

			return nil
		}

		utils.IterateContainers(utils.SERVICE_PEER, make_validators, pv_acc)
		pv_acc.Wg.Wait()

		return nil
	},
}

// calibrateRootCmd represents the calibrate command
var calibrateRootCmd = &cobra.Command{
	Use:   "calibrate",
	Short: "Calibration commands.",
	Long:  `Calibration commands.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("calibrate command.")
	},
}

func init() {
	rootCmd.AddCommand(calibrateRootCmd)

	calibrateRootCmd.AddCommand(calibrateCmd)
	calibrateCmd.Flags().Uint64P("relayers", "", 1, "number of relayer replicas")

	calibrateRootCmd.AddCommand(keygenCmd)
	calibrateRootCmd.AddCommand(makePeersValidatorsCmd)
}
