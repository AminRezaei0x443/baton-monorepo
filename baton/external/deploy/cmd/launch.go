/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/config"
	"RelayerDeploy/utils"
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

// launchCmd represents the launch command
var launchCmd = &cobra.Command{
	Use:   "launch replicas peers",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Launches baton blockchains by serving them on each running container.",
	Long: `Launches baton blockchains by serving them on each running container.
	The first argument is the number of replicas. The second argument is the
	absolut path to Baton's root directory. The peers argument is an integer that
	indicates how many additional nodes to peer with each blockchain. For example,
	peer of 3 means that every chain will have 4 node total. Use "--relayers" flag
	to specify the number of relayers.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := config.WithConfigContext(context.Background())

		// Get the number of replicas
		relayers, err := cmd.Flags().GetUint64("relayers")
		if err != nil {
			relayers = 1
		}

		err = utils.CreateOverlayNetwork(ctx)
		if err != nil {
			return err
		}

		// Start the relayer
		err = utils.StartRelayer(ctx, relayers, os.Getenv("RELAYER_DIR"), os.Getenv("BATON_DIR"))
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
		}

		peers, err := strconv.ParseUint(args[1], 10, 64)
		if err != nil {
			peers = 0
		}

		// Remove baton service
		utils.RemoveBaton(ctx)

		// Start baton service
		replicas, err := strconv.ParseUint(args[0], 10, 64)
		if err != nil {
			return err
		}

		err = utils.StartBaton(ctx, replicas, os.Getenv("BATON_DIR"))
		if err != nil {
			return err
		}

		err = utils.StartBatonPeers(ctx, replicas, peers, os.Getenv("BATON_DIR"))
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(launchCmd)
	launchCmd.Flags().Uint64P("relayers", "", 1, "number of relayer replicas")
}
