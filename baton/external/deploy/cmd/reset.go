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
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

// resetCmd represents the reset command
var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("reset called")
	},
}

type ActivateChannelsAcc struct {
	Wg sync.WaitGroup
}

func ActivateChannels(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	a_acc := acc.(*ActivateChannelsAcc)
	a_acc.Wg.Add(1)

	chain_id := utils.GetChainID(con)
	_ = chain_id

	conf := config.GetConfig(ctx)
	if conf == nil {
		return errors.New("cannot get config")
	}

	conf.Lock()
	conf_data, err := conf.Read()
	if err != nil {
		conf.UnLock()
		return err
	}
	conf.UnLock()

	go func(baton_con types.Container, cid string, data config.ConfigData) {
		defer a_acc.Wg.Done()

		// Since each chain writes to a seperate location of the config file,
		// We can write concurrently. No need to read before write.
		for j, n := range data.ChainNeighbours[cid] {
			var c_id string
			if n.ChainID[0] == '-' {
				c_id = n.ChainID[1:]
			} else {
				c_id = n.ChainID
			}

			for _, c := range data.ChainChannels[cid].Channels {
				if c.Counterparty.ChainID == c_id && c.State == "STATE_OPEN" {
					data.ChainNeighbours[cid][j].ChainID = c_id

					for i := 0; i < 3; i++ {
						o, err := utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "tx", "router", "activate-channel",
							c.ChannelID, "--from", "alice", "--gas", "auto", "-y"}, false, true)
						if err != nil {
							return
						}

						if string(o[:5]) != "Error" {
							// Either the channel does not exist in the channel list (handshake did not complete), or
							// the sequence number is off (need to wait for another block).
							fmt.Printf("%s-%s\n%s\n", cid, c.ChannelID, string(o))
							break
						} else {
							// fmt.Printf("%s-%s\n%s\n", cid, c.ChannelID, string(o))
							time.Sleep(1 * time.Second)
						}

						time.Sleep(1 * time.Second)
					}
				}
			}

		}

		conf.Lock()
		defer conf.UnLock()
		new_data, err := conf.Read()
		if err != nil {
			return
		}
		new_data.ChainNeighbours[cid] = data.ChainNeighbours[cid]
		err = conf.Write(&new_data)
		if err != nil {
			return
		}
	}(*con, chain_id, conf_data)

	return nil
}

func ClearFloodTable(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	a_acc := acc.(*ActivateChannelsAcc)
	a_acc.Wg.Add(1)

	chain_id := utils.GetChainID(con)
	_ = chain_id

	go func(baton_con types.Container, cid string) {
		defer a_acc.Wg.Done()

		for i := 0; i < 3; i++ {
			o, err := utils.ContainerExec(ctx, cli, &baton_con, []string{"batond", "tx", "router", "clear",
				"--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				return
			}

			if string(o[:5]) != "Error" {
				// Either the channel does not exist in the channel list (handshake did not complete), or
				// the sequence number is off (need to wait for another block).
				fmt.Printf("%s\n%s\n", cid, string(o))
				break
			} else {
				// fmt.Printf("%s-%s\n%s\n", cid, c.ChannelID, string(o))
				time.Sleep(1 * time.Second)
			}

			time.Sleep(1 * time.Second)
		}
	}(*con, chain_id)

	return nil
}

// activateLinksCmd represents the activateLinks command
var activateLinksCmd = &cobra.Command{
	Use:   "activateChannels",
	Args:  withUsage(cobra.ExactArgs(0)),
	Short: "Activates all the channels (open).",
	Long:  `Activates all the channels (open).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		acc := ActivateChannelsAcc{
			Wg: sync.WaitGroup{},
		}
		utils.IterateContainers("baton", ActivateChannels, &acc)
		acc.Wg.Wait()
		return nil
	},
}

// clearFloodTableCmd represents the activateLinks command
var clearFloodTableCmd = &cobra.Command{
	Use:   "clearTable",
	Args:  withUsage(cobra.ExactArgs(0)),
	Short: "Clears all chains flood table.",
	Long:  `Clears all chains flood table.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		acc := ActivateChannelsAcc{
			Wg: sync.WaitGroup{},
		}
		utils.IterateContainers("baton", ClearFloodTable, &acc)
		acc.Wg.Wait()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(resetCmd)
	resetCmd.AddCommand(activateLinksCmd)
	resetCmd.AddCommand(clearFloodTableCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// resetCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// resetCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
