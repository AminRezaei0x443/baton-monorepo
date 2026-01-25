/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/config"
	"RelayerDeploy/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

type ConsensusConfig struct {
	Propose        string
	ProposeDelta   string
	Prevote        string
	PrevoteDelta   string
	PreCommit      string
	PreCommitDelta string
	Commit         string
}

type ServeAcc struct {
	Wg        sync.WaitGroup
	Consensus ConsensusConfig
}

type ServePeersAcc struct {
	ServeAcc
	Chains    []config.ChainData
	NumPeers  int
	Consensus ConsensusConfig
}

func ServeBaton(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	serve_acc := acc.(*ServeAcc)
	chain_id := utils.GetChainID(con)

	serve_acc.Wg.Add(1)

	go func(baton_con types.Container, cid string) error {
		defer serve_acc.Wg.Done()

		// init chain
		o, err := utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "init", "baton", fmt.Sprintf("--chain-id=%s", cid)}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		// Change chain config
		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "config", "chain-id", cid}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		// Create alice account
		key_json, err := utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "keys", "add", "alice", "--output", "json", "--keyring-backend=test"}, false, true)
		if err != nil {
			return err
		}

		// Store output
		alice_key := &KeyJSON{}
		err = json.Unmarshal(key_json, alice_key)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
			return err
		}

		fmt.Printf("alice key on chain %s:\n%v\n", cid, alice_key)

		// Genesis transactions
		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "add-genesis-account", alice_key.Name, "20000000000000000000stake", "--keyring-backend=test"}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "gentx", alice_key.Name, "10000000000000000000stake", fmt.Sprintf("--chain-id=%s", cid), "--keyring-backend=test"}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "collect-gentxs"}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "validate-genesis"}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		// Copy over genesis file info
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"chmod", "777", "/go/baton/external/deploy/genesis_script.sh"},
			false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"/bin/bash", "-c", "/go/baton/external/deploy/genesis_script.sh"},
			false, false)
		if err != nil {
			return err
		}

		// Make genesis file available to peers
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"mkdir", fmt.Sprintf("/go/baton/shared/%s/", cid)},
			false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"cp", utils.GENESIS_LOCATION, fmt.Sprintf("/go/baton/shared/%s/genesis.json", cid)},
			false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "tendermint", "unsafe-reset-all", "--home", "/root/.baton"},
			false, false)
		if err != nil {
			return err
		}

		// Consensus Parameters
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_propose = \".+\"$/timeout_propose = \"%s\"/g", serve_acc.Consensus.Propose),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_propose_delta = \".+\"$/timeout_propose_delta = \"%s\"/g", serve_acc.Consensus.ProposeDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_prevote = \".+\"$/timeout_prevote = \"%s\"/g", serve_acc.Consensus.Prevote),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_prevote_delta = \".+\"$/timeout_prevote_delta = \"%s\"/g", serve_acc.Consensus.PrevoteDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_precommit = \".+\"$/timeout_precommit = \"%s\"/g", serve_acc.Consensus.PreCommit),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_precommit_delta = \".+\"$/timeout_precommit_delta = \"%s\"/g", serve_acc.Consensus.PreCommitDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_commit = \".+\"$/timeout_commit = \"%s\"/g", serve_acc.Consensus.Commit),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		// Serve the blockchain
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "start", "--pruning", "custom", "--pruning-interval", "2000", "--pruning-keep-recent", "25000", "--grpc.address",
			"0.0.0.0:9090", "--rpc.laddr", "tcp://0.0.0.0:26657", "--home", "/root/.baton"},
			true, false)
		if err != nil {
			return err
		}

		// Get node id
		i := 0
		retries := 10
		for ; i < retries; i++ {
			d, _ := time.ParseDuration("1s")
			time.Sleep(d)

			o, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "tendermint", "show-node-id"},
				false, true)
			if err != nil {
				return err
			}

			// Always takes the form '9f0d18b8056650924ec8576b95503bd150541c96'. Error returns blank (newline and carriage return)
			if len(o) < 4 {
				continue
			}

			fmt.Printf("%s's seed is %s\n", cid, string(o))

			_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"/bin/bash", "-c", fmt.Sprintf("echo '%s' > /go/baton/shared/%s/seed.txt", string(o), cid)},
				false, false)
			if err != nil {
				return err
			}

			// Store seed in config file
			conf := config.GetConfig(ctx)
			conf.Lock()
			conf_data, err := conf.Read()
			if err != nil {
				conf.UnLock()
				return err
			}

			for index, c := range conf_data.Chains {
				if c.ChainID == cid {
					conf_data.Chains[index].Seed = string(o[:len(o)-2]) // remove /r/n
					break
				}
			}

			defer conf.UnLock()

			err = conf.Write(&conf_data)
			if err != nil {
				return err
			}

			break
		}

		if i == retries {
			return errors.New("unable to get node id")
		}

		return nil
	}(*con, chain_id)

	return nil
}

// This will serve containers that are peers to leader nodes. This requires that ServeBaton be called first.
func ServeBatonPeers(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	peers_acc := acc.(*ServePeersAcc)
	chain_id := utils.GetPeerChainID(con, peers_acc.NumPeers)

	peers_acc.Wg.Add(1)

	go func(baton_con types.Container, cid string) error {
		defer peers_acc.Wg.Done()

		// Get the appropriate chain data
		var chain_data config.ChainData
		for _, c := range peers_acc.Chains {
			if c.ChainID == cid {
				chain_data = c
				break
			}
		}

		// init chain
		o, err := utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "init", fmt.Sprintf("baton-%s", utils.GetContainerID(&baton_con)), fmt.Sprintf("--chain-id=%s", cid)}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		// Change chain config
		o, err = utils.ContainerExec(ctx, cli, &baton_con,
			[]string{"batond", "config", "chain-id", cid}, false, true)
		if err != nil {
			return err
		}
		fmt.Printf("%s\n", string(o))

		// Configurations
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"chmod", "777", "/go/baton/external/deploy/genesis_script.sh"},
			false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"/bin/bash", "-c", "/go/baton/external/deploy/genesis_script.sh"},
			false, false)
		if err != nil {
			return err
		}

		// Consensus Parameters
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_propose = \".+\"$/timeout_propose = \"%s\"/g", peers_acc.Consensus.Propose),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_propose_delta = \".+\"$/timeout_propose_delta = \"%s\"/g", peers_acc.Consensus.ProposeDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_prevote = \".+\"$/timeout_prevote = \"%s\"/g", peers_acc.Consensus.Prevote),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_prevote_delta = \".+\"$/timeout_prevote_delta = \"%s\"/g", peers_acc.Consensus.PrevoteDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_precommit = \".+\"$/timeout_precommit = \"%s\"/g", peers_acc.Consensus.PreCommit),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_precommit_delta = \".+\"$/timeout_precommit_delta = \"%s\"/g", peers_acc.Consensus.PreCommitDelta),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", "-E", fmt.Sprintf("s/timeout_commit = \".+\"$/timeout_commit = \"%s\"/g", peers_acc.Consensus.Commit),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		// Copy over genesis of leader chain
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"cp", fmt.Sprintf("/go/baton/shared/%s/genesis.json", cid), utils.GENESIS_LOCATION},
			false, false)
		if err != nil {
			return err
		}

		// Set the peers
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"sed", "-i", fmt.Sprintf("s/seeds = .*/seeds = \"%s@%s:26656\"/g", chain_data.Seed, chain_data.Hostname),
			utils.CONFIG_LOCATION}, false, false)
		if err != nil {
			return err
		}

		// Start!
		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "start", "--pruning", "custom", "--pruning-interval", "2000", "--pruning-keep-recent", "25000", "--grpc.address",
			"0.0.0.0:9090"}, true, false)
		if err != nil {
			return err
		}

		return nil
	}(*con, chain_id)

	return nil
}

func RunBaton(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	serve_acc := acc.(*ServeAcc)
	chain_id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	serve_acc.Wg.Add(1)

	go func(baton_con types.Container, cid int64) error {
		defer serve_acc.Wg.Done()

		_, err := utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "start", "--pruning", "custom", "--pruning-interval", "2000", "--pruning-keep-recent", "25000", "--grpc.address",
			"0.0.0.0:9090", "--rpc.laddr", "tcp://0.0.0.0:26657", "--home", "/root/.baton"},
			true, false)
		if err != nil {
			return err
		}

		return nil
	}(*con, chain_id)
	return nil
}

func StopBaton(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	serve_acc := acc.(*ServeAcc)
	chain_id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	serve_acc.Wg.Add(1)

	go func(baton_con types.Container, cid int64) error {
		defer serve_acc.Wg.Done()

		_, err := utils.ContainerExec(ctx, cli, &baton_con, []string{"bash", "-c", "echo 'kill -SIGKILL $(ps aux | egrep '\"'\"'batond start'\"'\"'| awk '\"'\"'{ print $2 }'\"'\"')' > /go/killbaton.sh"}, false, true)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"bash", "-c", "chmod 777 /go/killbaton.sh"}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, &baton_con, []string{"bash", "-c", "/go/killbaton.sh"}, false, false)
		if err != nil {
			return err
		}

		return nil
	}(*con, chain_id)
	return nil
}

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serves baton on the running containers.",
	Long:  `Serves baton on the running containers.`,
	Run: func(cmd *cobra.Command, args []string) {
	},
}

// serveServeCmd represents the serve command
var serveServeCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serves baton on the running containers.",
	Long:  `Serves baton on the running containers.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get the consensus parameters
		propose, err := cmd.Flags().GetString("propose")
		if err != nil {
			propose = "1s"
		}
		propose_delta, err := cmd.Flags().GetString("propose-delta")
		if err != nil {
			propose_delta = "500ms"
		}
		prevote, err := cmd.Flags().GetString("prevote")
		if err != nil {
			prevote = "1s"
		}
		prevote_delta, err := cmd.Flags().GetString("prevote-delta")
		if err != nil {
			prevote_delta = "500ms"
		}
		precommit, err := cmd.Flags().GetString("precommit")
		if err != nil {
			precommit = "1s"
		}
		precommit_delta, err := cmd.Flags().GetString("precommit-delta")
		if err != nil {
			precommit_delta = "500ms"
		}
		commit, err := cmd.Flags().GetString("commit")
		if err != nil {
			commit = "1s"
		}
		consensus_params := ConsensusConfig{
			Propose:        propose,
			ProposeDelta:   propose_delta,
			Prevote:        prevote,
			PrevoteDelta:   prevote_delta,
			PreCommit:      precommit,
			PreCommitDelta: precommit_delta,
			Commit:         commit,
		}

		fmt.Printf("Params: %v\n", consensus_params)

		serve_acc := ServeAcc{
			Wg:        sync.WaitGroup{},
			Consensus: consensus_params,
		}
		utils.IterateContainers(utils.SERVICE_LEADER, ServeBaton, &serve_acc)
		serve_acc.Wg.Wait()

		// Get the number of peers
		ctx := config.WithConfigContext(context.Background())
		conf := config.GetConfig(ctx)

		conf.Lock()
		conf_data, err := conf.Read()
		if err != nil {
			conf.UnLock()
			return err
		}
		conf.UnLock()

		peers_acc := ServePeersAcc{
			ServeAcc: ServeAcc{
				Wg: sync.WaitGroup{},
			},
			NumPeers:  int(conf_data.NumPeers),
			Chains:    conf_data.Chains, // needed for hostnames
			Consensus: consensus_params,
		}

		utils.IterateContainers(utils.SERVICE_PEER, ServeBatonPeers, &peers_acc)
		peers_acc.Wg.Wait()

		return nil
	},
}

// runCmd represents the serve command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run baton on the running containers.",
	Long:  `Run baton on the running containers.`,
	Run: func(cmd *cobra.Command, args []string) {
		serve_acc := ServeAcc{
			Wg: sync.WaitGroup{},
		}
		utils.IterateContainers(utils.SERVICE_BATON, RunBaton, &serve_acc)
		serve_acc.Wg.Wait()
	},
}

// stopCmd represents the serve command
var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop baton on the running containers.",
	Long:  `Stop baton on the running containers.`,
	Run: func(cmd *cobra.Command, args []string) {
		serve_acc := ServeAcc{
			Wg: sync.WaitGroup{},
		}
		utils.IterateContainers(utils.SERVICE_BATON, StopBaton, &serve_acc)
		serve_acc.Wg.Wait()
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	serveCmd.AddCommand(serveServeCmd)
	serveServeCmd.Flags().StringP("propose", "", "1s", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("propose-delta", "", "500ms", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("prevote", "", "1s", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("prevote-delta", "", "500ms", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("precommit", "", "1s", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("precommit-delta", "", "500ms", "consensus parameter (see config.toml)")
	serveServeCmd.Flags().StringP("commit", "", "1s", "consensus parameter (see config.toml)")

	serveCmd.AddCommand(runCmd)
	serveCmd.AddCommand(stopCmd)
}
