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
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

type TriggerFloodAcc struct {
	MsgLock *sync.Mutex
	Wg      *sync.WaitGroup

	// Minimum and maximum time in seconds chains should wait before flooding
	MinWait int64
	MaxWait int64
}

type LinkFlipAcc struct {
	MsgLock *sync.Mutex
	Wg      *sync.WaitGroup

	Rate     int64
	Interval int64
}

type SendsAcc struct {
	ChainID string
	Channel string
	Dest    string
	Rate    int64
}

type RouterEntryMin struct {
	ChainId string `json:"chain_id"`
}

type FloodMsgMin struct {
	RouterEntry *RouterEntryMin `json:"router_entry"`
}

type FloodTableMin struct {
	RouterEntries []*FloodMsgMin `json:"router_entries"`
}

type FloodTableRes struct {
	Table FloodTableMin `json:"flood_table"`
	Size  int           `json:"size"`
}

func ConfigureFlooding(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	// First configure.
	// TODO: Verify this in Baton code. There is likely a way to wrap this into the same flood call.
	// Example: docker exec -it chain1 batond tx router configure --from alice --fees 1000stake -y
	_, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "tx", "router", "configure", "--from", "alice", "--gas",
		"auto", "-y"}, false, false)

	return err
}

// TriggerFlood tells the given blockchain to flood an LSA
func TriggerFlood(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	trigger_acc, ok := acc.(*TriggerFloodAcc)
	if !ok {
		return errors.New("invalid accumulator for TriggerFloodAcc")
	}
	chain_id, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	trigger_acc.Wg.Add(1)

	go func(con_internal types.Container) {
		// Infinite loop
		defer trigger_acc.Wg.Done()

		for {
			// Sleep
			sleep_time := rand.Intn(int(trigger_acc.MaxWait-trigger_acc.MinWait)) + int(trigger_acc.MinWait)
			d, err := time.ParseDuration(fmt.Sprintf("%ds", sleep_time))
			if err != nil {
				return
			}
			time.Sleep(d)

			// Flood
			o, err := utils.ContainerExec(ctx, cli, &con_internal, []string{"batond", "tx", "router", "flood", "--from", "alice", "--gas",
				"auto", "-y"}, false, true)
			if err != nil {
				return
			}
			fmt.Printf("Flood output: %s\n", string(o))

			trigger_acc.MsgLock.Lock()
			fmt.Printf("Chain %d sent a flood message\n", chain_id)
			trigger_acc.MsgLock.Unlock()
		}
	}(*con)

	return nil
}

// LinkFlip tells the given blockchain to flip a link
func LinkFlip(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	flip_acc, ok := acc.(*LinkFlipAcc)
	if !ok {
		return errors.New("invalid accumulator for LinkFlipAcc")
	}
	cid, _ := strconv.ParseInt(strings.Split(con.Names[0], ".")[1], 10, 64)

	flip_acc.Wg.Add(1)

	// Read the config data
	conf := config.GetConfig(ctx)
	if conf == nil {
		return errors.New("cannot get config")
	}

	conf.Lock()
	conf_data, err := conf.Read()
	conf.UnLock()

	if err != nil {
		return err
	}

	go func(con_internal types.Container, chain_id string, config_data config.ConfigData) {
		// Infinite loop
		defer flip_acc.Wg.Done()

		for {
			// Sleep
			d, err := time.ParseDuration(fmt.Sprintf("%ds", flip_acc.Interval))
			if err != nil {
				return
			}
			time.Sleep(d)

			conf := config.GetConfig(ctx)

			for _, channel := range config_data.ChainChannels[chain_id].Channels {
				if channel.State != "STATE_OPEN" {
					// Only attempt to flip channels that completed 3-way handshake
					continue
				}

				n := rand.Intn(int(flip_acc.Rate))
				if n != 0 {
					// Do not flip
					continue
				}

				// Flip
				o, err := utils.ContainerExec(ctx, cli, &con_internal, []string{"batond", "tx", "router", "flip-channel-status", channel.ChannelID,
					"--from", "alice", "--gas", "auto", "-y"}, false, true)
				if err != nil {
					return
				}

				fmt.Printf("Flip output: %s\n", string(o))

				// If the transaction did not execute, continue
				if e := string(o[:5]); e == "Error" {
					fmt.Printf("Will not flip %s link %s\n", chain_id, channel.ChannelID)
					continue
				}

				// Flip the link in the config file
				conf.Lock()
				cd, err := conf.Read()
				if err != nil {
					conf.UnLock()
					return
				}

				// Flip links in the config file
				var new_id string
				for i, n := range cd.ChainNeighbours[chain_id] {
					new_id = n.ChainID
					flip := true
					if n.ChainID[0] == '-' {
						new_id = n.ChainID[1:]
						flip = false
					}

					if channel.Counterparty.ChainID == new_id {
						if flip {
							cd.ChainNeighbours[chain_id][i].ChainID = fmt.Sprintf("-%s", new_id)
						} else {
							cd.ChainNeighbours[chain_id][i].ChainID = new_id
						}
						break
					}
				}

				for i, n := range cd.ChainNeighbours[new_id] {
					if n.ChainID == chain_id {
						cd.ChainNeighbours[new_id][i].ChainID = fmt.Sprintf("-%s", chain_id)
						break
					} else if n.ChainID == fmt.Sprintf("-%s", chain_id) {
						cd.ChainNeighbours[new_id][i].ChainID = chain_id
						break
					}
				}

				conf.Write(&cd)
				conf.UnLock()

				flip_acc.MsgLock.Lock()
				fmt.Printf("Chain %s flipped link %s\n", chain_id, channel.ChannelID)
				flip_acc.MsgLock.Unlock()
			}
		}
	}(*con, fmt.Sprintf("baton-%d", cid), conf_data)

	return nil
}

func Sends(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	sends_acc := acc.(*SendsAcc)
	chain_id := utils.GetChainID(con)
	if chain_id != sends_acc.ChainID {
		return nil
	}

	// Get the keys
	type Key struct {
		Name    string `json:"name"`
		Address string `json:"address"`
	}
	type Keys []Key

	var keys Keys
	o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "keys", "list", "--output", "json"}, false, true)
	if err != nil {
		return nil
	}

	fmt.Printf("KEYS: %s\n", string(o))

	err = json.Unmarshal(o, &keys)
	if err != nil {
		return err
	}

	//  batond tx ibc-transfer transfer transfer channel-1 cosmos1unh6ecqlkaa09t65dt5wyxt7yrv9ffkq9z7nnd 100000stake --from alice --fees 4000stake --packet-timeout-height 0-0 -y

	for {
		// infinite loop
		for _, key := range keys {
			_, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "tx", "router", "flood", "--from", key.Address, "--gas", "auto", "-y"}, true, false)
			if err != nil {
				return err
			}
			// fmt.Printf("%s\n", string(o))
			fmt.Printf("Sending key %s\n", key.Address)
		}

		d, _ := time.ParseDuration(fmt.Sprintf("%dms", sends_acc.Rate))
		time.Sleep(d)
	}

	return nil
}

// linkStateStartCmd represents the linkStateStart command
var linkStateStartCmd = &cobra.Command{
	Use:   "lsa min_wait max_wait",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Starts an infinite loop where flood messages are periodically sent on each blockchain.",
	Long: `Starts an infinite loop where flood messages are periodically sent on each blockchain.
	The min_wait and max_wait arguments represet the minimum and maximum time respectively a blockchain
	should wait before flooding another LSA.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure min_wait and max_wait are integers
		min, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New("min_wait is not an integer")
		}

		max, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errors.New("max_wait is not an integer")
		}

		if !(max > min) {
			return errors.New("max_wait must be larger than min_wait")
		}

		// Setup accumulator and all associated locks
		trigger_acc := TriggerFloodAcc{
			MsgLock: new(sync.Mutex),
			Wg:      new(sync.WaitGroup),
			MinWait: min,
			MaxWait: max,
		}

		// Start flood loop for each blockchain
		os.Setenv("DOCKER_HOST", "")
		fmt.Printf("Starting flooding on chains...\n")
		utils.IterateContainers(utils.SERVICE_LEADER, TriggerFlood, &trigger_acc)

		trigger_acc.Wg.Wait()
		return nil
	},
}

// linkFlipCmd represents the linkFlip command
var linkFlipCmd = &cobra.Command{
	Use:   "flip rate interval",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Starts a process to randomly flip links at a rate of 1/rate every interval seconds.",
	Long:  `Starts a process to randomly flip links at a rate of 1/rate every interval seconds.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure min_wait and max_wait are integers
		rate, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New("rate is not an integer")
		}

		interval, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errors.New("interval is not an integer")
		}

		// Setup accumulator and all associated locks
		flip_acc := LinkFlipAcc{
			MsgLock:  new(sync.Mutex),
			Wg:       new(sync.WaitGroup),
			Rate:     rate,
			Interval: interval,
		}

		// Start flood loop for each blockchain
		fmt.Printf("Starting link flips...\n")
		utils.IterateContainers(utils.SERVICE_LEADER, LinkFlip, &flip_acc)

		flip_acc.Wg.Wait()
		return nil
	},
}

// sendsCmd represents the linkFlip command
var sendsCmd = &cobra.Command{
	Use:   "sends rate chain_id",
	Args:  withUsage(cobra.MinimumNArgs(2)),
	Short: "Sends many transfers.",
	Long:  `Sends many transfers.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure min_wait and max_wait are integers
		rate, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New("rate is not an integer")
		}

		// Start flood loop for each blockchain
		sends_acc := SendsAcc{
			ChainID: args[1],
			// Channel: args[2],
			Rate: rate,
		}

		fmt.Printf("Starting sends...\n")
		utils.IterateContainers(utils.SERVICE_LEADER, Sends, &sends_acc)

		return nil
	},
}

// populateCmd populates flood tables
var populateCmd = &cobra.Command{
	Use:   "populate rate",
	Args:  withUsage(cobra.MinimumNArgs(1)),
	Short: "Sends LSA for each chain at given rate once.",
	Long:  `Sends LSA for each chain at given rate once.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure min_wait and max_wait are integers
		rate, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return errors.New("rate is not an integer")
		}
		first := true
		d, _ := time.ParseDuration(fmt.Sprintf("%ds", rate))

		flood := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			if first {
				first = false
			} else {
				time.Sleep(d)
			}

			fmt.Printf("Flooding for %s\n", utils.GetChainID(con))

			o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "tx", "router", "flood", "--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			return nil
		}
		_ = flood

		dij := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			fmt.Printf("Flooding for %s\n", utils.GetChainID(con))

			o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "tx", "router", "update-routing-table",
				"--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			return nil
		}

		fmt.Printf("Flooding...\n")
		utils.IterateContainers(utils.SERVICE_LEADER, flood, nil)

		time.Sleep(d)

		fmt.Printf("Updating Routing Table...\n")
		utils.IterateContainers(utils.SERVICE_LEADER, dij, nil)

		// Now we need to iterate over every chain to make sure that their flood tables are complete
		time.Sleep(d)
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		expected_table_size := len(baton_containers)

		complete_view := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			var table FloodTableRes
			missing := acc.(*string)

			o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "query", "router", "flood-table", "--output", "json"}, false, true)
			if err != nil {
				return err
			}

			err = json.Unmarshal(o, &table)
			if err != nil {
				return err
			}

			if len(table.Table.RouterEntries) == expected_table_size {
				*missing = ""
				return nil
			}

			// A chain is missing
			for i := 0; i < expected_table_size; i++ {
				chain_id := fmt.Sprintf("baton-%d", i+1)
				found := false
				for _, entry := range table.Table.RouterEntries {
					if entry.RouterEntry.ChainId == chain_id {
						found = true
						break
					}
				}

				if found {
					continue
				}

				*missing = chain_id
				break
			}

			fmt.Printf("Chain %s missing chain %s", utils.GetChainID(con), missing)

			return nil
		}
		_ = complete_view

		// var miss string
		// utils.IterateContainers(utils.SERVICE_LEADER, complete_view, &miss)

		return nil
	},
}

// checkCmd checks the flood table for chains
var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Checks the flood tables for the chains.",
	Long:  `Checks the flood tables for the chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		expected_table_size := len(baton_containers)

		complete_view := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			var table FloodTableRes
			missing := acc.(*string)

			o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "query", "router", "flood-table", "--output", "json"}, false, true)
			if err != nil {
				return err
			}

			err = json.Unmarshal(o, &table)
			if err != nil {
				fmt.Printf("ERROR: %s\n", err.Error())
				return err
			}

			if len(table.Table.RouterEntries) == expected_table_size {
				fmt.Printf("Chain %s has all required entries\n", utils.GetChainID(con))
				*missing = ""
				return nil
			}

			// A chain is missing
			i := 0
			for ; i < expected_table_size; i++ {
				chain_id := fmt.Sprintf("baton-%d", i+1)
				found := false
				for _, entry := range table.Table.RouterEntries {
					if entry.RouterEntry.ChainId == chain_id {
						found = true
						break
					}
				}

				if found {
					continue
				}

				*missing = chain_id
				break
			}

			if i < expected_table_size {
				fmt.Printf("Chain %s missing chain %s\n", utils.GetChainID(con), *missing)
			}

			return nil
		}

		var miss string
		utils.IterateContainers(utils.SERVICE_LEADER, complete_view, &miss)

		return nil
	},
}

// sendMailCmd sends mail between chains
var sendMailCmd = &cobra.Command{
	Use:   "mail src_chain channel port message batch",
	Args:  withUsage(cobra.ExactArgs(5)),
	Short: "Sends mail.",
	Long:  `Sends mail.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		src_chain, channel, port, message, batch := args[0], args[1], args[2], args[3], args[4]

		send_mail := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			// Ensure we have the correct chain
			cid := utils.GetChainID(con)
			if cid != src_chain {
				return nil
			}

			// batond tx mail send channel-0 mail "m1" false --from alice --gas auto -y
			o, err := utils.ContainerExec(ctx, cli, con, []string{"batond", "tx", "mail", "send", channel, port, message, batch,
				"--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			return nil
		}

		var miss string
		utils.IterateContainers(utils.SERVICE_LEADER, send_mail, &miss)

		return nil
	},
}

func mailTo(src_chain string, dst_chain string, relayer_id string, port string, message string, batch string, key string) error {
	send_channel := ""
	relayer, err := utils.GetRelayer(relayer_id)
	if err != nil {
		return err
	}

	// Choose the key that will send this message
	if key == "" {
		key = "alice"
	}

	baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
	ctx, _ := utils.GetContextAndCli()

	_, _, path, err := ShortestPaths(ctx, src_chain, dst_chain, nil, nil)
	if err != nil {
		return err
	}

	fmt.Printf("Got Path: %v\n", path)

	get_channels := func(ctx_sm context.Context, cli_sm *client.Client, con_sm *types.Container, acc interface{}) error {
		channels_acc_a := utils.ListChannelsAcc{
			ChainID: src_chain,
		}
		err = utils.ListChannels(ctx_sm, cli_sm, con_sm, &channels_acc_a)
		if err != nil {
			fmt.Printf("Error: %s\n", err.Error())
			return err
		}

		for _, channel := range channels_acc_a.Channels.Channels {
			if channel.Counterparty.ChainID == dst_chain && channel.PortID == "mail" && channel.State == "STATE_OPEN" {
				send_channel = channel.ChannelID
				return nil
			}
		}

		return nil
	}

	utils.WithContainer(ctx, &relayer, get_channels, nil)

	send_mail := func(ctx_sm context.Context, cli_sm *client.Client, con_sm *types.Container, acc interface{}) error {
		fmt.Printf("Using key: %s\b", key)
		o, _ := utils.ContainerExec(ctx_sm, cli_sm, con_sm, []string{"batond", "tx", "mail", "send", send_channel, port, message, batch,
			"--from", key, "--gas", "auto", "-y"}, false, true)
		fmt.Printf("%s\n", string(o))
		return nil
	}

	src := baton_containers[src_chain]
	utils.WithContainer(ctx, &src, send_mail, nil)

	return nil
}

// sendMailToChainCmd sends mail between chains
var sendMailToChainCmd = &cobra.Command{
	Use:   "mailTo src_chain dst_chain port message batch relayer",
	Args:  withUsage(cobra.ExactArgs(6)),
	Short: "Sends mail.",
	Long:  `Sends mail.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return mailTo(args[0], args[1], args[5], args[2], args[3], args[4], "")
	},
}

// sendMailToAllChainCmd sends mail between chains
var sendMailToAllChainCmd = &cobra.Command{
	Use:   "mailToAll port message batch [chain_pairs]...",
	Args:  withUsage(cobra.MinimumNArgs(3)),
	Short: "Sends mail between all pairs of chains. Pairs of chain IDs can be listed to only send between pairs.",
	Long:  `Sends mail between all pairs of chains. Pairs of chain IDs can be listed to only send between pairs.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		initializeChannelsList()

		chain_processors, err := utils.GetChainProcessors()
		if err != nil {
			return err
		}

		deploy_ctx, _ := utils.GetContextAndCli()
		_ = deploy_ctx

		wg := sync.WaitGroup{}

		duration, err := cmd.Flags().GetInt64("duration")
		if err != nil {
			duration = -1
		}

		// Every transaction will be sent at the same time
		burst_dur, _ := time.ParseDuration("60s")
		if duration > 0 {
			burst_dur, _ = time.ParseDuration(fmt.Sprintf("%ds", duration))
		}
		burst_time := time.Now().Add(burst_dur)

		// Parameters for sending
		const (
			rand_delay_time    = 12000 // milliseconds
			wait_between_sends = 8     // seconds
		)

		// Add a barrier so that all threads send at the same time
		barr_lock := sync.Mutex{}
		barr_cap := len(chain_processors) * (len(chain_processors) - 1)
		barr_ready := 0
		barr_cond := sync.NewCond(&barr_lock)

		pairs := args[3:]
		len_pairs := len(pairs)
		use_pair := func(a, b string) bool {
			if len_pairs == 0 {
				return true
			}

			for i := 0; i+1 < len_pairs; i += 2 {
				if (pairs[i] == a && pairs[i+1] == b) || (pairs[i] == b && pairs[i+1] == a) {
					return true
				}
			}

			return false
		}

		if len_pairs > 0 {
			// change the barrier capacity
			barr_cap = len_pairs
		}

		// TMP
		missing_mu := sync.Mutex{}
		missings := make([][2]string, 0)
		missing_mu.Lock()
		defer missing_mu.Unlock()
		add_if_missing := func(a, b string) {
			if a == b {
				return
			}

			if strings.Compare(b, a) < 0 {
				c := a
				a = b
				b = c
			}

			for _, m := range missings {
				if m[0] == a && m[1] == b {
					return
				}
			}

			missings = append(missings, [2]string{a, b})
		}

		output_missings := func() {
			for _, m := range missings {
				fmt.Printf("%s %s ", m[0], m[1])
			}
			fmt.Printf("\n")
		}

		for src, src_con := range chain_processors {
			// Get the keys on the source chain
			src_keys, err := utils.GetChainKeys(src)
			if err != nil {
				panic(err.Error())
			}

			// TODO: remove
			src_keys = src_keys[:11]

			// Get channels on source chain
			channels_acc_a := ListChannels[src]

			wg.Add(1)
			// Go through and send to every destination chain
			go func(src_con utils.ChainProcessor, keys []string, src_channels config.ChannelsInfo) {
				defer wg.Done()
				num_keys := len(keys)
				keys_per_channel := num_keys / len(chain_processors)
				di := 0
				wg_dst := sync.WaitGroup{}

				for dst := range chain_processors {
					if src_con.ChainID != dst && use_pair(src_con.ChainID, dst) {
						// Get channel to send on
						send_channel := ""
						for _, channel := range src_channels.Channels {
							if channel.Counterparty.ChainID == dst && channel.PortID == "mail" && channel.State == "STATE_OPEN" {
								send_channel = channel.ChannelID
								break
							}
						}

						// Get the key to use
						key := keys[di : di+keys_per_channel]

						// Send along a given channel using given key
						wg_dst.Add(1)
						go func(channel_burst string, key_burst []string, dst_chain string) {
							defer wg_dst.Done()

							// Wait for all chains to catch up!
							barr_cond.L.Lock()
							barr_ready++
							fmt.Printf("%d/%d ready threads!\n", barr_ready, barr_cap)
							for barr_ready < barr_cap {
								barr_cond.Wait()
							}
							barr_cond.Broadcast()
							barr_cond.L.Unlock()

							// All sends
							sends_wg := sync.WaitGroup{}
							iterations := 1
							if duration > 0 {
								iterations = keys_per_channel
							}

							for t := 0; t < iterations; t++ {
								sends_wg.Add(1)
								go func(it_count int) {
									defer sends_wg.Done()
									for {
										if duration > 0 {
											wait_dur, _ := time.ParseDuration(fmt.Sprintf("%dms", rand.Intn(rand_delay_time)))
											time.Sleep(wait_dur)
										} else {
											time.Sleep(time.Until(burst_time))
										}

										if channel_burst == "" {
											add_if_missing(src_con.ChainID, dst_chain)
										}

										fmt.Printf("Using key: %s | %s -> %s\n", key_burst[it_count], src_con.ChainID, channel_burst)
										utils.ContainerExec(deploy_ctx, src_con.Cli, &src_con.Container, []string{"batond", "tx", "mail", "send", channel_burst, args[0], args[1], args[2],
											"--from", key_burst[it_count], "--gas", "auto", "--broadcast-mode", "sync", "-y"}, true, false)

										// fmt.Printf("%s\n", string(o))
										// Check if we are done sending
										if time.Now().After(burst_time) {
											return
										}

										wait_dur, _ := time.ParseDuration(fmt.Sprintf("%ds", wait_between_sends))
										time.Sleep(wait_dur)
									}
								}(t)
							}
							sends_wg.Wait()
						}(send_channel, key, dst)

						di += keys_per_channel
						if di >= num_keys {
							// make sure there is at least one key per destination chain. Otherwise, we will run
							// into account sequence mismatch from trying to send to frequently with the same key.
							break
						}
					}
				}

				wg_dst.Wait()
			}(src_con, src_keys, channels_acc_a.Channels)
		}

		wg.Wait()

		output_missings()
		return nil
	},
}

var autoCmd = &cobra.Command{
	Use:   "auto",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Automation commands.",
	Long:  `Automation commands.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure min_wait and max_wait are integers
		fmt.Printf("Automation commands.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(autoCmd)
	autoCmd.AddCommand(linkStateStartCmd)
	autoCmd.AddCommand(linkFlipCmd)
	autoCmd.AddCommand(sendsCmd)
	autoCmd.AddCommand(populateCmd)
	autoCmd.AddCommand(checkCmd)
	autoCmd.AddCommand(sendMailCmd)
	autoCmd.AddCommand(sendMailToChainCmd)

	autoCmd.AddCommand(sendMailToAllChainCmd)
	sendMailToAllChainCmd.Flags().Int64P("duration", "", -1, "how many seconds to flood messages for. Turns off burst if > 0.")
}
