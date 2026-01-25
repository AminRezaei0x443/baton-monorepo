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
	"os"
	"sync"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

type PathInfo struct {
	HopCount int
}

type SPOptimalAcc struct {
	Src            string
	Dst            string
	Current        string
	PathInfo       PathInfo
	ConnectionHops []string
	ChainIDs       []string
	Quiet          bool
	Valid          bool
	Done           bool
}

// Optimal path with hub and spokes model. If the src and dst are connected,
// will return 2. Otherwise, return zero indicating no such path exists
func HubOptimalPath(ctx context.Context, src string, dst string, hubs []string) (PathInfo, error) {
	hubs = append(hubs, []string{src, dst}...)

	found, hop, _, err := ShortestPaths(ctx, src, dst, nil, hubs)
	if !found || err != nil {
		return PathInfo{HopCount: 0}, err
	}

	return PathInfo{HopCount: hop}, nil
}

// Optimal path in the graph
func OptimalPath(ctx context.Context, src string, dst string) (PathInfo, error) {
	found, hop, _, err := ShortestPaths(ctx, src, dst, nil, nil)
	if !found || err != nil {
		return PathInfo{}, err
	}

	return PathInfo{HopCount: hop}, nil
}

// Path that baton chooses
func SPOptimal(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	spo_acc := acc.(*SPOptimalAcc)
	if spo_acc.Done {
		return nil
	}

	pi, err := OptimalPath(ctx, spo_acc.Src, spo_acc.Dst)
	if err != nil {
		return err
	}

	spo_acc.PathInfo = pi
	spo_acc.Done = true
	return nil
}

func SP(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	spo_acc := acc.(*SPOptimalAcc)
	chain_id := utils.GetChainID(con)
	if chain_id != spo_acc.Current {
		// This is not the current hop along the path
		return nil
	}

	type NextHop struct {
		ConnectionId string `json:"connectionId"`
		ChainId      string `json:"chainId"`
	}

	// Get next hop
	var nh NextHop
	o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "query", "router", "next-hop", spo_acc.Dst,
		"--output", "json"}, false, true)
	if err != nil {
		spo_acc.Current = spo_acc.Dst
		return err
	}

	if err := json.Unmarshal(o, &nh); err != nil {
		spo_acc.Current = spo_acc.Dst
		return err
	}

	if nh.ConnectionId == "" {
		// path cannot be reached
		spo_acc.Current = spo_acc.Dst
		return nil
	}

	if !spo_acc.Quiet {
		fmt.Printf("%v\n", nh)
	}

	// Check if we are actually connected to that chain
	// Read the config data
	conf := config.GetConfig(ctx)
	if conf == nil {
		spo_acc.Current = spo_acc.Dst
		return errors.New("cannot get config")
	}

	conf.Lock()
	conf_data, _ := conf.Read()
	conf.UnLock()

	for _, n := range conf_data.ChainNeighbours[spo_acc.Current] {
		if n.ChainID == fmt.Sprintf("-%s", nh.ChainId) {
			// the link is actually down
			spo_acc.Valid = false
		}
	}

	spo_acc.PathInfo.HopCount++
	spo_acc.Current = nh.ChainId
	spo_acc.ChainIDs = append(spo_acc.ChainIDs, nh.ChainId)
	return nil
}

// shortestPathCmd represents the shortestPath command
var shortestPathCmd = &cobra.Command{
	Use:   "shortestPath src dst",
	Args:  withUsage(cobra.MinimumNArgs(2)),
	Short: "Finds the shortest path from src to dst.",
	Long:  `Finds the shortest path from src to dst.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		optimal, err := cmd.Flags().GetBool("optimal")
		if err != nil {
			optimal = false
		}

		quiet, err := cmd.Flags().GetBool("quiet")
		if err != nil {
			quiet = false
		}

		connected, err := cmd.Flags().GetBool("connected")
		if err != nil {
			connected = false
		}

		all, err := cmd.Flags().GetBool("all")
		if err != nil {
			all = false
		}

		ctx, _ := utils.GetContextAndCli()

		if all {
			chain_processors, _ := utils.GetChainProcessors()
			wg := sync.WaitGroup{}
			for i := range chain_processors {
				for j := range chain_processors {
					if i != j {
						wg.Add(1)

						go func(s, d string) {
							defer wg.Done()
							_, hops, _, _ := ShortestPaths(ctx, s, d, nil, nil)
							fmt.Printf("%s -> %s | %d\n", s, d, hops)
						}(i, j)
					}
				}
			}
			wg.Wait()
			return nil
		}

		if connected {
			c, _, _, _ := ShortestPaths(ctx, "", "", nil, nil)
			fmt.Printf("%v\n", c)
			return nil
		}

		spo_acc := SPOptimalAcc{
			Src:   args[0],
			Dst:   args[1],
			Valid: true,
			Done:  false,
		}

		if optimal {
			// Optimal
			utils.IterateContainers("relayer", SPOptimal, &spo_acc)
		} else {
			// Baton Calculation
			spo_acc.Current = spo_acc.Src
			spo_acc.Quiet = quiet
			for spo_acc.Current != spo_acc.Dst {
				os.Setenv("DOCKER_HOST", "")
				utils.IterateContainers("baton", SP, &spo_acc)
			}
		}

		fmt.Printf("%v\n%v\n", spo_acc.PathInfo.HopCount, spo_acc.Valid)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(shortestPathCmd)
	shortestPathCmd.Flags().BoolP("optimal", "", false, "if true, finds the optimal path")
	shortestPathCmd.Flags().BoolP("quiet", "", false, "if true, only print final hop count")
	shortestPathCmd.Flags().BoolP("connected", "", false, "if true, check whether or not graph is connected.")
	shortestPathCmd.Flags().BoolP("all", "", false, "if true, find all shortest paths.")
}
