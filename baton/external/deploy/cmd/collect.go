/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/config"
	"RelayerDeploy/utils"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

// collectCmd represents the collect command
var collectCmd = &cobra.Command{
	Use:   "collect",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("collect called")
	},
}

// shortestPathsCmd represents the shortestPaths command
var shortestPathsCmd = &cobra.Command{
	Use:   "shortestPaths probe_interval hub_chains...",
	Args:  withUsage(cobra.MinimumNArgs(2)),
	Short: "Returns the shortest paths from Baton vs. the optimal path.",
	Long: `Returns the shortest paths from Baton vs. the optimal path.
	probe_interval is how often in seconds to retreive the shortest paths.
	
	Format: <baton>,<optimal>,<hub>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		interval, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return err
		}

		d, err := time.ParseDuration(fmt.Sprintf("%ds", interval))
		if err != nil {
			return err
		}

		ctx := config.WithConfigContext(context.Background())

		for {
			time.Sleep(d)

			// Choose chains
			chainA, chainB, err := utils.TwoChains(ctx)
			if err != nil {
				return err
			}

			// Hub
			hub_sp, err := HubOptimalPath(ctx, chainA, chainB, args[1:])
			if err != nil {
				return err
			}

			// Optimal
			optimal_sp, err := OptimalPath(ctx, chainA, chainB)
			if err != nil {
				return err
			}

			// Baton
			baton_sp := SPOptimalAcc{
				Src:   chainA,
				Dst:   chainB,
				Valid: true,
			}

			baton_sp.Current = baton_sp.Src
			baton_sp.Quiet = true
			for baton_sp.Current != baton_sp.Dst {
				os.Setenv("DOCKER_HOST", "")
				utils.IterateContainers("baton", SP, &baton_sp)
			}

			fmt.Printf("%d,%d,%d,%v\n", baton_sp.PathInfo.HopCount, optimal_sp.HopCount, hub_sp.HopCount, baton_sp.Valid)
		}
	},
}

// numTxsCmd represents the numTxs command
var numTxsCmd = &cobra.Command{
	Use: "numTxs",
	// Args:  withUsage(cobra.MinimumNArgs(2)),
	Short: "Returns the number of transactions containing given events: send, recv, update",
	Long:  `Returns the number of transactions containing given events: send, recv, update`,
	RunE: func(cmd *cobra.Command, args []string) error {
		type tx_count struct {
			Total string `json:"total_count"`
		}

		events_to_query := map[string]string{
			"receives":        "recv_packet.packet_src_port=mail",        // Receives
			"acknowledgments": "acknowledge_packet.packet_src_port=mail", // Acks
			"sends":           "send_packet.packet_src_port=mail",        // Sends
			"updates":         "update_client.client_type=07-tendermint", // Updates
		}

		r, a, s, u := int64(0), int64(0), int64(0), int64(0)

		wg := sync.WaitGroup{}
		lock := sync.Mutex{}

		get_tx_count := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			wg.Add(1)

			go func(baton_con types.Container) error {
				defer wg.Done()
				for event_type, event_query := range events_to_query {
					var txc tx_count

					o, err := utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "query", "txs", "--events",
						event_query, "--output=json", "--limit=10000"}, false, true)
					if err != nil {
						return err
					}

					if err := json.Unmarshal(o, &txc); err != nil {
						return err
					}

					fmt.Printf("TX Count for event %s on chain %s is %s\n", event_type, utils.GetChainID(&baton_con), txc.Total)

					count, _ := strconv.ParseInt(txc.Total, 10, 64)

					lock.Lock()
					switch event_type {
					case "receives":
						r += count
					case "acknowledgments":
						a += count
					case "sends":
						s += count
					case "updates":
						u += count
					}
					lock.Unlock()
				}

				return nil
			}(*con)

			return nil
		}

		utils.IterateContainers(utils.SERVICE_LEADER, get_tx_count, nil)
		wg.Wait()

		fmt.Printf("Total TXs: Recv = %d, Send = %d, Ack = %d, Update = %d, Total = %d\n",
			r, s, a, u, r+s+a+u)

		return nil
	},
}

// blockHeightCmd represents the blockHeight command
var blockHeightCmd = &cobra.Command{
	Use:   "blockHeight chain",
	Args:  withUsage(cobra.ExactArgs(1)),
	Short: "Get a chain's block height.",
	Long:  `Get a chain's block height.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		get_bh := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			if args[0] != utils.GetChainID(con) {
				return nil
			}

			o, _ := utils.ContainerExec(ctx, cli, con, []string{"/bin/bash", "-c", "batond query block | jq .block.header.height"}, false, true)
			o_str := string(o)
			o_str = strings.Trim(o_str, "\n")

			o2, _ := utils.ContainerExec(ctx, cli, con, []string{"/bin/bash", "-c", "batond query block | jq .block.header.time"}, false, true)
			o2_str := string(o2)
			o2_str = strings.Trim(o2_str, "\n")

			fmt.Printf("Time: %s\nBlock: %s\n", o2_str, o_str)
			return nil
		}

		utils.IterateContainers(utils.SERVICE_LEADER, get_bh, nil)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(collectCmd)
	collectCmd.AddCommand(shortestPathsCmd)
	collectCmd.AddCommand(numTxsCmd)
	collectCmd.AddCommand(blockHeightCmd)
}
