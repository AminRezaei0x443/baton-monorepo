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
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

type RlyStartAcc struct {
	Wg sync.WaitGroup
}

type RlyUpdateAcc struct {
	Done bool
}

// Check if relayer is running
func RlyIsRunning(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	is_running := acc.(*bool)
	*is_running = false

	_, err := utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "echo 'ps aux | egrep '\"'\"'rly start'\"'\"'| egrep -v grep | awk '\"'\"'{ print $2 }'\"'\"' | wc | awk '\"'\"'{ print $2 }'\"'\"'' > isrunrly.sh"}, false, false)
	if err != nil {
		return err
	}

	_, err = utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "chmod 777 ./isrunrly.sh"}, false, false)
	if err != nil {
		return err
	}

	o, err := utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "./isrunrly.sh"}, false, true)
	if err != nil {
		return err
	}

	count, err := strconv.ParseInt(string(o[:len(o)-2]), 10, 64) // remove \r\n
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		return err
	}
	// fmt.Printf("Count %s\n", string(o[:len(o)-2]))

	// Greater than one to account for grep process
	*is_running = count > 0
	return nil
}

// Start relayers
func RlyStart(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	var is_running bool

	// Use bash scripts because we may need more complex commands in the future (ex. save logs to file)
	_, err := utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "echo 'rly start -i 0 --max-msgs 15 2>&1 | tee ./logs.txt' > startrly.sh"}, false, true)
	if err != nil {
		return err
	}

	_, err = utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "chmod 777 ./startrly.sh"}, false, false)
	if err != nil {
		return err
	}

	max_tries := 20
	for tries := 0; tries < max_tries; tries++ {
		_, err = utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "./startrly.sh"}, true, false)
		if err != nil {
			return err
		}

		time.Sleep(12 * time.Second)

		RlyIsRunning(ctx, cli, con, &is_running)
		if is_running {
			return nil
		}
	}

	return errors.New("cannot start relayer")
}

// Stop relayers
func RlyStop(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	// Use bash scripts because we may need more complex commands in the future (ex. save logs to file)
	_, err := utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "echo 'kill -SIGKILL $(ps aux | egrep '\"'\"'rly start'\"'\"'| awk '\"'\"'{ print $2 }'\"'\"')' > killrly.sh"}, false, true)
	if err != nil {
		return err
	}

	_, err = utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "chmod 777 ./killrly.sh"}, false, false)
	if err != nil {
		return err
	}

	_, err = utils.ContainerExec(ctx, cli, con, []string{"bash", "-c", "./killrly.sh"}, false, false)
	if err != nil {
		return err
	}

	return nil
}

func RlyUpdate(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	update_acc := acc.(*RlyUpdateAcc)
	if update_acc.Done {
		_, err := utils.ContainerExec(ctx, cli, con, []string{"cp", "/go/baton/external/relayer/rly", "/go/bin/rly"}, false, true)
		if err != nil {
			return err
		}
		return nil
	}

	o, err := utils.ContainerExec(ctx, cli, con, []string{"make", "-C", "/go/baton/external/relayer", "install"}, false, true)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n", string(o))

	update_acc.Done = true

	return nil
}

// rlyCmd is the parent command for relayer functions
var rlyCmd = &cobra.Command{
	Use:   "rly",
	Short: "Relayer commands.",
	Long:  `Relayer commands.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Relayer commands")
	},
}

// rlyStartCmd represents the rlyStart command
var rlyStartCmd = &cobra.Command{
	Use:   "start relayer_id...",
	Short: "Starts the relayers. You may optionally specify relayers' ids.",
	Long:  `Starts the relayers. You may optionally specify relayers' ids.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting baton relayers")

		ctx := config.WithConfigContext(context.Background())
		relayer_processors, err := utils.GetRelayerProcessors()
		if err != nil {
			return err
		}

		wg := sync.WaitGroup{}

		if len(args) > 0 {
			for _, a := range args {
				if _, ok := relayer_processors[a]; !ok {
					continue
				}

				wg.Add(1)

				go func(r utils.RelayerProcessor) {
					defer wg.Done()
					if err := RlyStart(ctx, r.Cli, &r.Container, nil); err != nil {
						fmt.Printf("Error %s: %s\n", r.ID, err.Error())
					} else {
						fmt.Printf("Relayer %s started...\n", r.ID)
					}
				}(relayer_processors[a])
			}
			wg.Wait()
			return nil
		}

		for _, rly := range relayer_processors {
			wg.Add(1)

			go func(r utils.RelayerProcessor) {
				defer wg.Done()
				if err := RlyStart(ctx, r.Cli, &r.Container, nil); err != nil {
					fmt.Printf("Error %s: %s\n", r.ID, err.Error())
				} else {
					fmt.Printf("Relayer %s started...\n", r.ID)
				}
			}(rly)
		}

		wg.Wait()
		return nil
	},
}

// rlyStopCmd represents the rlyStop command
var rlyStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stops the relayers.",
	Long:  `Stops the relayers.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Stopping baton relayers")

		ctx := config.WithConfigContext(context.Background())
		relayer_processors, err := utils.GetRelayerProcessors()
		if err != nil {
			return err
		}

		wg := sync.WaitGroup{}
		for _, rly := range relayer_processors {
			wg.Add(1)

			go func(r utils.RelayerProcessor) {
				defer wg.Done()
				if err := RlyStop(ctx, r.Cli, &r.Container, nil); err != nil {
					fmt.Printf("Error %s: %s\n", r.ID, err.Error())
				} else {
					fmt.Printf("Relayer %s stopped...\n", r.ID)
				}
			}(rly)
		}

		wg.Wait()
		return nil
	},
}

// rlyUpdateCmd represents the rlyUpdate command
var rlyUpdateCmd = &cobra.Command{
	Use: "update",
	// Args:  withUsage(cobra.ExactArgs(1)),
	Short: "Updates the relayers.",
	Long: `Updates the relayers. Popies the new source code to the relayers
			and builds the relayer.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Updating baton relayers")

		update_acc := RlyUpdateAcc{
			Done: false,
		}

		utils.IterateContainers("relayer", RlyUpdate, &update_acc)
	},
}

// rlyRunningCmd represents the rlyRunning command
var rlyRunningCmd = &cobra.Command{
	Use:   "running relayer_id",
	Short: "Checks if the relayer is runnning the relayers. No relayer id is necessary when --all flag is given.",
	Long:  `Checks if the relayer is runnning the relayers. No relayer id is necessary when --all flag is given.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		all, err := cmd.Flags().GetBool("all")
		if err != nil {
			all = false
		}

		ctx := config.WithConfigContext(context.Background())

		if !all {
			if len(args) == 0 {
				return errors.New("missing relayer id")
			}

			relayer, err := utils.GetRelayer(args[0])
			if err != nil {
				return err
			}

			var is_running bool
			utils.WithContainer(ctx, &relayer, RlyIsRunning, &is_running)

			fmt.Printf("%v\n", is_running)
			return nil
		}

		relayer_processors, _ := utils.GetRelayerProcessors()

		wg := sync.WaitGroup{}
		for _, rly := range relayer_processors {
			wg.Add(1)

			go func(r utils.RelayerProcessor) {
				defer wg.Done()
				var is_running bool
				RlyIsRunning(ctx, r.Cli, &r.Container, &is_running)
				fmt.Printf("%s: %v\n", r.ID, is_running)
			}(rly)
		}

		wg.Wait()
		return nil
	},
}

// rlyLogsCmd represents the rlyLogs command
var rlyLogsCmd = &cobra.Command{
	Use:   "logs relayers...",
	Short: "Prints the logs of every relayer.",
	Long:  `Prints the logs of every relayer.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := config.WithConfigContext(context.Background())
		relayer_processors, err := utils.GetRelayerProcessors()
		if err != nil {
			return err
		}

		wg := sync.WaitGroup{}
		choose_relayers := len(args) > 0
		for name, rly := range relayer_processors {
			choose := true
			if choose_relayers {
				choose = false
				for _, chosen := range args {
					if name == chosen {
						choose = true
						break
					}
				}
			}

			if !choose {
				continue
			}

			wg.Add(1)

			go func(r utils.RelayerProcessor) {
				defer wg.Done()
				o, err := utils.ContainerExec(ctx, r.Cli, &r.Container, []string{"cat", "/go/baton/external/logs.txt"}, false, true)
				if err != nil {
					panic(err.Error())
				}
				fmt.Printf("========%s========\n%s\n", r.ID, string(o))
			}(rly)
		}

		wg.Wait()
		return nil
	},
}

// rlyMergeConfigCmd represents the rlyMergeConfig command
var rlyMergeConfigCmd = &cobra.Command{
	Use:   "merge-config base_relayer",
	Short: "Merge relayer config paths into single file.",
	Long:  `Merge relayer config paths into single file.`,
	Args:  withUsage(cobra.ExactArgs(1)),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := config.WithConfigContext(context.Background())
		relayer_processors, err := utils.GetRelayerProcessors()
		if err != nil {
			return err
		}

		rly_to_use := relayer_processors[args[0]]
		base_config, err := utils.ContainerExec(ctx, rly_to_use.Cli, &rly_to_use.Container, []string{"cat", "/root/.relayer/config/config.yaml"}, false, true)
		if err != nil {
			return nil
		}
		fmt.Printf("%s\n", string(base_config))

		wg := sync.WaitGroup{}

		for name, rly := range relayer_processors {
			if name == args[0] {
				continue
			}

			wg.Add(1)

			go func(r utils.RelayerProcessor) {
				defer wg.Done()
				o, err := utils.ContainerExec(ctx, r.Cli, &r.Container, []string{"cat", "/root/.relayer/config/config.yaml"}, false, true)
				if err != nil {
					panic(err.Error())
				}

				conf_str := string(o)
				_, conf_str, _ = strings.Cut(conf_str, "paths:")
				fmt.Printf("%s", conf_str)
			}(rly)
		}

		wg.Wait()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(rlyCmd)
	rlyCmd.AddCommand(rlyStartCmd)
	rlyCmd.AddCommand(rlyStopCmd)
	rlyCmd.AddCommand(rlyUpdateCmd)
	rlyCmd.AddCommand(rlyRunningCmd)
	rlyRunningCmd.Flags().BoolP("all", "", false, "check is running on all relayers")

	rlyCmd.AddCommand(rlyLogsCmd)
	rlyCmd.AddCommand(rlyMergeConfigCmd)
}
