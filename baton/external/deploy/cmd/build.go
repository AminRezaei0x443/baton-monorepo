/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/config"
	"RelayerDeploy/utils"
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

// TODO: Put a cap on the max allowed number of concurrent go routines. (maybe 150-200)

type BuildAcc struct {
	Wg         sync.WaitGroup
	Built      bool
	Fresh      bool
	NumLeaders uint
	NumPeers   uint
}

func BuildBaton(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	// Get the accumulator
	build_acc := acc.(*BuildAcc)

	if !build_acc.Built {
		fmt.Printf("Building batond...\n")

		// Clear config on first iteration
		conf := config.GetConfig(ctx)
		if conf == nil {
			return errors.New("cannot get config")
		}

		conf.Lock()
		if err := conf.Clear(); err != nil {
			conf.UnLock()
			return errors.New("cannot get config")
		}
		conf.UnLock()

		// Build the binary
		_, err := utils.ContainerExec(ctx, cli, con, []string{"go", "mod", "tidy"}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, con, []string{"ignite", "generate", "proto-go", "-y"}, false, false)
		if err != nil {
			return err
		}

		_, err = utils.ContainerExec(ctx, cli, con, []string{"go", "build", "-o", "/go/baton/build/batond", "/go/baton/cmd/batond/main.go"}, false, false)
		if err != nil {
			return err
		}

		// make shared directory
		_, err = utils.ContainerExec(ctx, cli, con, []string{"mkdir", "/go/baton/shared/"}, false, false)
		if err != nil {
			return err
		}

		fmt.Printf("Successfully build batond!\n")
		build_acc.Built = true
	}

	con_id := utils.GetContainerID(con)
	chain_id := utils.GetChainID(con)

	// Make logs directory
	_, err := utils.ContainerExec(ctx, cli, con, []string{"mkdir", "-p", "/go/logs"}, false, false)
	if err != nil {
		return err
	}

	fmt.Printf("checking chain %s\n", con_id)

	if build_acc.Fresh {
		fmt.Println("Fresh build!")
		_, err = utils.ContainerExec(ctx, cli, con, []string{"rm", "-rf", "/root/.baton"}, false, false)
		if err != nil {
			return err
		}
	}

	_, err = utils.ContainerExec(ctx, cli, con, []string{"cp", "/go/baton/build/batond", "/go/bin/"}, false, false)
	if err != nil {
		return err
	}

	// Add chain endpoint to config file
	if chain_id != "" {
		build_acc.Wg.Add(1)
		go func(id string, c types.Container) {
			defer build_acc.Wg.Done()

			// write to config file
			conf := config.GetConfig(ctx)
			if conf == nil {
				fmt.Printf("Could not open config for %s\n", c.Names[0])
				return
			}

			conf.Lock()
			defer conf.UnLock()

			config_data, err := conf.Read()
			if err != nil {
				fmt.Printf("Error reading config for %s\n", c.Names[0])
				return
			}

			config_data.Chains = append(config_data.Chains, config.ChainData{
				ChainID:  id,
				Hostname: c.Names[0][1:],
			})

			config_data.NumPeers = uint64(build_acc.NumPeers / build_acc.NumLeaders)

			if err = conf.Write(&config_data); err != nil {
				fmt.Printf("Error writing config for %s\n", c.Names[0])
			}
		}(chain_id, *con)
	}

	return nil
}

// buildCmd represents the build command
var buildCmd = &cobra.Command{
	Use:   "baton",
	Short: "Builds baton blockchain.",
	Long:  `Builds baton blockchain.`,
	Run: func(cmd *cobra.Command, args []string) {
		fresh, err := cmd.Flags().GetBool("fresh")
		if err != nil {
			fresh = true
		}

		// Important: All of the containers share a volume. Therefore,
		// we only need to build in a single container. Afterwards, we
		// copy the binary to /go/bin in each contaier.
		build_acc := BuildAcc{Wg: sync.WaitGroup{}, Built: false, Fresh: fresh}

		// Count the number of peers and leaders. Must be called with SERVICE_BATON
		count := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			b_acc := acc.(*BuildAcc)
			chain_id := utils.GetChainID(con)
			if chain_id == "" {
				b_acc.NumPeers++
			} else {
				b_acc.NumLeaders++
			}
			return nil
		}
		err = utils.IterateContainers(utils.SERVICE_BATON, count, &build_acc)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}

		err = utils.IterateContainers(utils.SERVICE_BATON, BuildBaton, &build_acc)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}

		build_acc.Wg.Wait()
	},
}

// latencyCmd adds network latency
var latencyCmd = &cobra.Command{
	Use:   "latency amount",
	Args:  withUsage(cobra.ExactArgs(1)),
	Short: "How much latency in milliseconds to add between nodes.",
	Long:  `How much latency in milliseconds to add between nodes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		amount, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return err
		}

		set_latency := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			fmt.Printf("Setting qdisc delay for %s to %dms\n", utils.GetContainerID(con), amount)
			if _, err_latency := utils.ContainerExec(ctx, cli, con, []string{"tc", "qdisc", "add", "dev", "eth0", "root", "netem", "delay",
				fmt.Sprintf("%dms", amount)}, true, false); err_latency != nil {
				return err_latency
			}
			return nil
		}

		utils.IterateContainers(utils.SERVICE_BATON, set_latency, nil)
		utils.IterateContainers(utils.SERVICE_RELAYER, set_latency, nil)

		return nil
	},
}

// buildRootCmd root command for builds
var buildRootCmd = &cobra.Command{
	Use:   "build",
	Short: "Root command for building baton.",
	Long:  `Root command for building baton.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Root command for building baton\n")
	},
}

func init() {
	rootCmd.AddCommand(buildRootCmd)

	buildRootCmd.AddCommand(buildCmd)
	buildCmd.Flags().BoolP("fresh", "", true, "if true, clears chain data")

	buildRootCmd.AddCommand(latencyCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// buildCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// buildCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
