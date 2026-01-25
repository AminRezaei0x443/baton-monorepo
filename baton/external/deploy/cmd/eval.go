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
	"unicode"

	deployctx "RelayerDeploy/context"

	"cosmossdk.io/math"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
)

type RelayerPathChain struct {
	ChainID string `json:"chain-id"`
}

type RelayerPath struct {
	Src RelayerPathChain `json:"src"`
	Dst RelayerPathChain `json:"dst"`
}

type MBBlockHeader struct {
	Height string `json:"height"`
}

type MBBlock struct {
	Header MBBlockHeader `json:"header"`
}

type MinimalBlock struct {
	BlockID string  `json:"block_id"`
	Block   MBBlock `json:"block"`
}

type RelayerPaths []map[string]RelayerPath

type Balance struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
}

var ListChannels map[string]utils.ListChannelsAcc

type GenerateChannelsAcc struct {
	Path    []string
	Wg      sync.WaitGroup
	Port    string
	Version string
	Order   string
	Force   bool // if true, will always create channel

	// Relayers will report the channels to take from src to dst
	// Each thread should interact with a single index, therefore,
	// no need for a lock.
	Channels []string
}

func GenerateMHTransferChannels(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	g_acc, ok := acc.(*GenerateChannelsAcc)
	if !ok {
		return errors.New("incorrect paths format")
	}
	src, dst := g_acc.Path[0], g_acc.Path[len(g_acc.Path)-1]

	// Set defaults
	if g_acc.Port == "" {
		g_acc.Port = "transfer"
	}
	if g_acc.Version == "" {
		g_acc.Version = "ics20-1/validators:1"
	}
	if g_acc.Order == "" {
		g_acc.Order = "unordered"
	}

	tries := 0
	const max_tries = 100
	for ; tries < max_tries; tries++ {
		channel_exists := false

		// Src
		channels_acc_a := ListChannels[src]

		counterparty_channels := make([]string, 0)
		src_channel_id := ""

		for _, ch := range channels_acc_a.Channels.Channels {
			if ch.PortID == g_acc.Port && ch.Counterparty.ChainID == dst && ch.State == "STATE_OPEN" {
				counterparty_channels = append(counterparty_channels, ch.Counterparty.ChannelID)
			}
		}

		if len(counterparty_channels) > 0 {
			// Check dst
			channels_acc_b := ListChannels[dst]

			for _, ch := range channels_acc_b.Channels.Channels {
				for _, counter := range counterparty_channels {
					if ch.ChannelID == counter && ch.PortID == g_acc.Port && ch.State == "STATE_OPEN" {
						channel_exists = true
						src_channel_id = ch.Counterparty.ChannelID
						break
					}
				}
			}
		}

		if !channel_exists {
			// Stop the relayer
			RlyStop(ctx, cli, con, nil)

			// Start relayer when completed successfully
			// defer RlyStart(ctx, cli, con, nil)

			// Create intermediate paths hop by hop
			rly_id := utils.GetContainerID(con)

			num_paths := len(g_acc.Path) - 1
			if num_paths > 1 {
				for i := 0; i < num_paths; i++ {
					path_name := fmt.Sprintf("path-%s-mh-transfer-%s-%d", src, dst, i)
					fmt.Printf("%s: Relayer %s creates channel between %s and %s\n", path_name, rly_id, g_acc.Path[i], g_acc.Path[i+1])

					path_cmd := []string{"rly", "paths", "new", g_acc.Path[i], g_acc.Path[i+1], path_name}
					fmt.Printf("%v\n", path_cmd)
					o, err := utils.ContainerExec(ctx, cli, con, path_cmd, false, true)
					if err != nil {
						return err
					}
					fmt.Printf("%s\n", string(o))

					o, err = utils.ContainerExec(ctx, cli, con, []string{"rly", "paths", "match", path_name, "--disable=true"}, false, true)
					if err != nil {
						return err
					}
					fmt.Printf("%s\n", string(o))
				}
			}

			path_name := fmt.Sprintf("path-%s-mh-transfer-%s", src, dst)
			fmt.Printf("%s: Relayer %s creates channel between %s and %s\n", path_name, rly_id, src, dst)

			// rly paths new baton-0 baton-2 path4 baton-1
			path_cmd := []string{"rly", "paths", "new", src, dst, path_name}
			if num_paths > 1 {
				path_cmd = append(path_cmd, g_acc.Path[1:len(g_acc.Path)-1]...)
			}
			fmt.Printf("%v\n", path_cmd)
			o, err := utils.ContainerExec(ctx, cli, con, path_cmd, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			o, err = utils.ContainerExec(ctx, cli, con, []string{"rly", "paths", "match", path_name}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			// rly tx channel path4 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override
			o, err = utils.ContainerExec(ctx, cli, con, []string{"rly", "tx", "channel", path_name, "--src-port", g_acc.Port, "--dst-port", g_acc.Port,
				"--order", g_acc.Order, "--version", g_acc.Version, "--timeout", "900s", "--override"}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))

			success, err := utils.ChannelIsState(ctx, cli, con, src, dst, g_acc.Port, "STATE_OPEN")
			if err == nil && success {
				break
			}

			// if strings.Contains(string(o), "Successfully created new channel") {
			// 	// Success!
			// 	break
			// }
		} else {
			// Keep track of the channels
			fmt.Printf("Sending on channel %s\n", src_channel_id)
			g_acc.Channels = []string{src_channel_id}
			break
		}
	}

	if tries == max_tries {
		panic(fmt.Sprintf("could not create path from %s to %s on relayer %s", src, dst, utils.GetContainerID(con)))
	}

	return nil
}

func GenerateSHTransferChannels(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	g_acc, ok := acc.(*GenerateChannelsAcc)
	if !ok {
		return errors.New("incorrect paths format")
	}
	g_acc.Wg.Add(1)

	relayer_id := utils.GetContainerID(con)
	num_hops := len(g_acc.Path)
	_ = num_hops

	// Set defaults
	if g_acc.Port == "" {
		g_acc.Port = "transfer"
	}
	if g_acc.Version == "" {
		g_acc.Version = "ics20-1/validators:1"
	}
	if g_acc.Order == "" {
		g_acc.Order = "unordered"
	}

	go func(rly_con types.Container, rly_id string) {
		defer g_acc.Wg.Done()

		// Get the paths that this relayer is responsible for
		paths := make(RelayerPaths, 0)

		o, err := utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "paths", "list", "-j"}, false, true)
		if err != nil {
			return
		}
		o = append([]byte{'['}, append(o, ']')...)

		err = json.Unmarshal(o, &paths)
		if err != nil {
			fmt.Printf("Error: %s\n%s\n", err.Error(), string(o))
			return
		}

		// We now know our paths. For every path that we are responsible for, check
		// if there is a transfer channel between src and dst chains
		for i := 0; i < num_hops-1; i++ {
			for _, path_map := range paths {
				for path_name, path := range path_map { // there will only be one iteration here
					directions := [][2]int{{i, i + 1}, {i + 1, i}}

					for d_i, d := range directions {
						if path.Src.ChainID == g_acc.Path[d[0]] && path.Dst.ChainID == g_acc.Path[d[1]] {
							tries := 0
							const max_tries = 5
							for ; tries < max_tries; tries++ {
								// Query both chains
								channel_exists := false
								src_id, dst_id := path.Src.ChainID, path.Dst.ChainID
								if d_i == 1 {
									// reverse direction
									src_id = path.Dst.ChainID
									dst_id = path.Src.ChainID
								}

								// Check src
								channels_acc_a := ListChannels[src_id]
								counterparty_channels := make([]string, 0)
								primary_channels := make([]string, 0)

								for _, ch := range channels_acc_a.Channels.Channels {
									if ch.PortID == g_acc.Port && ch.Counterparty.ChainID == dst_id && ch.State == "STATE_OPEN" {
										counterparty_channels = append(counterparty_channels, ch.Counterparty.ChannelID)
										primary_channels = append(primary_channels, ch.ChannelID)
									}
								}

								counter_index := 0

								if len(counterparty_channels) > 0 {
									// Check dst
									channels_acc_b := ListChannels[dst_id]

									for _, ch := range channels_acc_b.Channels.Channels {
										for ci, counter := range counterparty_channels {
											if ch.ChannelID == counter && ch.PortID == g_acc.Port && ch.State == "STATE_OPEN" {
												channel_exists = true
												counter_index = ci
												break
											}
										}
									}
								}

								if !channel_exists {
									// Stop the relayer
									RlyStop(ctx, cli, &rly_con, nil)

									// Start relayer when complete
									defer RlyStart(ctx, cli, &rly_con, nil)

									_ = path_name
									fmt.Printf("%s: Relayer %s creates channel between %s and %s\n", path_name, rly_id, src_id, dst_id)

									// rly tx channel path4 --src-port transfer --dst-port transfer --order unordered --version "ics20-1/validators:1" --override
									o, err = utils.ContainerExec(ctx, cli, &rly_con, []string{"rly", "tx", "channel", path_name, "--src-port", g_acc.Port, "--dst-port", g_acc.Port,
										"--order", g_acc.Order, "--version", g_acc.Version, "--timeout", "300s", "--override"}, false, true)
									if err != nil {
										return
									}
									fmt.Printf("%s\n", string(o))
								} else {
									// Keep track of the channels
									g_acc.Channels[i] = primary_channels[counter_index]
									break
								}
							}

							if tries == max_tries {
								panic(fmt.Sprintf("Error: Could not create the transfer channel for %s\n", path_name))
							}
						}
					}
				}
			}
		}
	}(*con, relayer_id)

	return nil
}

func SHSend(ctx context.Context, cli *client.Client, baton_containers *map[string]utils.HostContainer, path []string, channels []string) error {
	// Hardcoded key for simplicity
	key := KeyJSON{
		Name:     "sh_key",
		Type:     "local",
		Address:  "cosmos10xmxewk0cch2lwdxjza8g39j8uek82ydete20x",
		PubKey:   `{"@type":"/cosmos.crypto.secp256k1.PubKey","key":"A0YIEjUc2mXBjW3QFgWNcn0S5oofGqnU5WJuyq2W5SFW"}`,
		Mnemonic: "into science festival assume thrive bacon rubber cricket old mouse sibling vast hire frost seat monitor battle mushroom rack brown park blade hand early",
	}
	_ = key

	// Iterate over baton containers. Send on src. Check receive on dst. Rince and repeat until
	// we have sent on all chains.
	send := func(ctx context.Context, s_cli *client.Client, con *types.Container, acc interface{}) error {
		// Perform send: batond tx ibc-transfer transfer transfer channel-1 cosmos10xmxewk0cch2lwdxjza8g39j8uek82ydete20x 100000stake --from alice --fees 4000stake --packet-timeout-height 0-0 -y
		channel := ctx.Value(deployctx.GetCtxKey("CHANNEL")).(string)
		for {
			o, err := utils.ContainerExec(ctx, s_cli, con, []string{"batond", "tx", "mail", "send", channel, "mail", "message", "false",
				"--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				fmt.Printf("Error: %s\n", channel)
				return err
			}
			fmt.Printf("%s\n", string(o))
			if string(o[:5]) != "Error" {
				break
			}

			// try again in one second
			time.Sleep(1 * time.Second)
		}
		return nil
	}

	recv := func(ctx context.Context, r_cli *client.Client, con *types.Container, acc interface{}) error {
		s_acc := acc.(*[]byte)

		// Check the bank balances on the receiving chain
		o, err := utils.ContainerExec(ctx, r_cli, con, []string{"batond", "query", "mail", "read-letters"}, false, true)
		if err != nil {
			return err
		}
		*s_acc = make([]byte, len(o))
		copy(*s_acc, o)
		return nil
	}

	num_chains := len(path)
	for i := 0; i < num_chains-1; i++ {
		var account_details []byte
		var new_details []byte

		fmt.Printf("Sending from %s to %s...\n", path[i], path[i+1])

		con, ok := (*baton_containers)[path[i]]
		if !ok {
			return fmt.Errorf("container %s not found", path[i])
		}
		if err := utils.WithContainer(ctx, &con, recv, &account_details); err != nil {
			return err
		}

		con, ok = (*baton_containers)[path[i]]
		if !ok {
			return fmt.Errorf("container %s not found", path[i])
		}

		ctx = context.WithValue(ctx, deployctx.GetCtxKey("CHANNEL"), channels[i])
		if err := utils.WithContainer(ctx, &con, send, nil); err != nil {
			return err
		}

		fmt.Println("Waiting for account details to update...")

		for {
			con, ok = (*baton_containers)[path[i]]
			if !ok {
				return fmt.Errorf("container %s not found", path[i+1])
			}
			if err := utils.WithContainer(ctx, &con, recv, &new_details); err != nil {
				return err
			}

			if !utils.BytesMatch(new_details, account_details) {
				break
			}

			// try again in one second
			time.Sleep(1 * time.Second)
		}
	}

	return nil
}

func MHSend(ctx context.Context, cli *client.Client, baton_containers *map[string]utils.HostContainer, path []string, channel string) error {
	// Hardcoded key for simplicity
	key := KeyJSON{
		Name:     "sh_key",
		Type:     "local",
		Address:  "cosmos10xmxewk0cch2lwdxjza8g39j8uek82ydete20x",
		PubKey:   `{"@type":"/cosmos.crypto.secp256k1.PubKey","key":"A0YIEjUc2mXBjW3QFgWNcn0S5oofGqnU5WJuyq2W5SFW"}`,
		Mnemonic: "into science festival assume thrive bacon rubber cricket old mouse sibling vast hire frost seat monitor battle mushroom rack brown park blade hand early",
	}
	_ = key

	// Iterate over baton containers. Send on src. Check receive on dst. Rince and repeat until
	// we have sent on all chains.
	send := func(ctx context.Context, s_cli *client.Client, con *types.Container, acc interface{}) error {
		// Perform send: batond tx ibc-transfer transfer transfer channel-1 cosmos10xmxewk0cch2lwdxjza8g39j8uek82ydete20x 100000stake --from alice --fees 4000stake --packet-timeout-height 0-0 -y
		channel := ctx.Value(deployctx.GetCtxKey("CHANNEL")).(string)
		for {
			fmt.Printf("Container ID: %s\n", utils.GetContainerID(con))
			o, err := utils.ContainerExec(ctx, s_cli, con, []string{"batond", "tx", "mail", "send", channel, "mail", "message", "false",
				"--from", "alice", "--gas", "auto", "-y"}, false, true)
			if err != nil {
				fmt.Printf("Error: %s\n", channel)
				return err
			}
			fmt.Printf("%s\n", string(o))
			if string(o[:5]) != "Error" {
				break
			}

			// try again in one second
			time.Sleep(1 * time.Second)
		}
		return nil
	}

	recv := func(ctx context.Context, r_cli *client.Client, con *types.Container, acc interface{}) error {
		s_acc := acc.(*[]byte)

		// Check the bank balances on the receiving chain
		o, err := utils.ContainerExec(ctx, r_cli, con, []string{"batond", "query", "mail", "read-letters"}, false, true)
		if err != nil {
			return err
		}
		*s_acc = make([]byte, len(o))
		copy(*s_acc, o)
		return nil
	}

	var account_details []byte
	var new_details []byte
	src, dst := path[0], path[len(path)-1]
	fmt.Printf("Sending from %s to %s...\n", src, dst)

	con, ok := (*baton_containers)[src]
	if !ok {
		return fmt.Errorf("container %s not found", dst)
	}

	ctx = context.WithValue(ctx, deployctx.GetCtxKey("CHANNEL"), channel)

	if err := utils.WithContainer(ctx, &con, recv, &account_details); err != nil {
		return err
	}

	if err := utils.WithContainer(ctx, &con, send, nil); err != nil {
		return err
	}

	fmt.Println("Waiting for account details to update...")

	for {
		if err := utils.WithContainer(ctx, &con, recv, &new_details); err != nil {
			return err
		}

		if !utils.BytesMatch(new_details, account_details) {
			break
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}

// Performs round trip multi-hop send. Returns the
// starting block height and the finishing block height
// on the source chain.
func mhSendRun(src, dst string, force bool) (int, int, error) {
	ctx := config.WithConfigContext(context.Background())

	baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
	rly_containers := utils.GetRelayerContainers()
	var rly_to_use utils.HostContainer
	for _, r := range rly_containers {
		rly_to_use = r
		break
	}

	_, cli := utils.GetContextAndCli()
	_ = cli
	start_height, finish_height := 0, 0

	// Get the block height
	get_block_height := func(gb_ctx context.Context, gb_cli *client.Client, gb_con *types.Container, acc interface{}) error {
		h := acc.(*int)

		var block MinimalBlock
		o, _ := utils.ContainerExec(gb_ctx, gb_cli, gb_con, []string{"batond", "query", "block"}, false, true)
		json.Unmarshal(o, &block)

		tmp, _ := strconv.ParseInt(block.Block.Header.Height, 10, 64)
		*h = int(tmp)
		return nil
	}

	src_con := baton_containers[src]
	utils.WithContainer(ctx, &src_con, get_block_height, &start_height)

	_, _, path, err := ShortestPaths(ctx, src, dst, nil, nil)
	if err != nil {
		return -1, -1, err
	}

	g_acc := GenerateChannelsAcc{
		Path:     path,
		Wg:       sync.WaitGroup{},
		Channels: make([]string, 1),
		Version:  "mail-1",
		Order:    "unordered",
		Port:     "mail",
		Force:    force,
	}
	fmt.Printf("Path 1: %v\n", path)
	utils.WithContainer(ctx, &rly_to_use, GenerateMHTransferChannels, &g_acc)

	// Send the multi hop messages along the channel
	// MHSend(ctx, cli, &baton_containers, g_acc.Path, g_acc.Channels[0])

	// Get the block height
	utils.WithContainer(ctx, &src_con, get_block_height, &finish_height)
	return start_height, finish_height, nil
}

// Performs round trip single-hop send. Returns the
// starting block height and the finishing block height
// on the source chain.
func shSendRun(src, dst string, force bool) (int, int, error) {
	ctx := config.WithConfigContext(context.Background())

	baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
	_, cli := utils.GetContextAndCli()
	_ = cli
	start_height, finish_height := 0, 0

	// Get the block height
	get_block_height := func(gb_ctx context.Context, gb_cli *client.Client, gb_con *types.Container, acc interface{}) error {
		h := acc.(*int)

		var block MinimalBlock
		o, _ := utils.ContainerExec(gb_ctx, gb_cli, gb_con, []string{"batond", "query", "block"}, false, true)
		json.Unmarshal(o, &block)

		tmp, _ := strconv.ParseInt(block.Block.Header.Height, 10, 64)
		*h = int(tmp)
		return nil
	}

	src_con := baton_containers[src]
	utils.WithContainer(ctx, &src_con, get_block_height, &start_height)

	// Ensure there are single hop transfer channels on this path
	_, _, path, err := ShortestPaths(ctx, src, dst, nil, nil)
	if err != nil {
		return -1, -1, err
	}

	fmt.Printf("Generating path: %v\n", path)

	g_acc := GenerateChannelsAcc{
		Path:     path,
		Wg:       sync.WaitGroup{},
		Channels: make([]string, len(path)-1),
		Version:  "mail-1",
		Order:    "unordered",
		Port:     "mail",
		Force:    force,
	}
	utils.IterateContainers(utils.SERVICE_RELAYER, GenerateSHTransferChannels, &g_acc)
	g_acc.Wg.Wait()

	// Get the reverse direction
	_, _, path_2, err := ShortestPaths(ctx, dst, src, nil, nil)
	if err != nil {
		return -1, -1, err
	}

	fmt.Printf("Generating reverse path: %v\n", path_2)

	g_acc_rev := GenerateChannelsAcc{
		Path:     path_2,
		Wg:       sync.WaitGroup{},
		Channels: make([]string, len(path)-1),
		Version:  "mail-1",
		Order:    "unordered",
		Port:     "mail",
		Force:    force,
	}
	utils.IterateContainers(utils.SERVICE_RELAYER, GenerateSHTransferChannels, &g_acc_rev)
	g_acc_rev.Wg.Wait()

	// Send the single hop messages along the channel
	SHSend(ctx, cli, &baton_containers, g_acc.Path, g_acc.Channels)

	// Send in the reverse direction
	SHSend(ctx, cli, &baton_containers, g_acc_rev.Path, g_acc_rev.Channels)

	// Get the block height
	utils.WithContainer(ctx, &src_con, get_block_height, &finish_height)

	return start_height, finish_height, nil
}

func initializeChannelsList() error {
	relayers, err := utils.GetRelayerProcessors()
	if err != nil {
		return err
	}

	baton_nodes, err := utils.GetChainProcessors()
	if err != nil {
		return err
	}
	baton_nodes_list := make([]utils.ChainProcessor, 0)
	for _, n := range baton_nodes {
		baton_nodes_list = append(baton_nodes_list, n)
	}
	num_chains := len(baton_nodes_list)

	ListChannels = make(map[string]utils.ListChannelsAcc)
	ctx, _ := utils.GetContextAndCli()

	wg := sync.WaitGroup{}
	count := 0
	edit_lock := sync.Mutex{}
	count_lock := sync.Mutex{}

	for _, node := range relayers {
		wg.Add(1)

		go func(rly_node utils.RelayerProcessor) {
			defer wg.Done()

			count_lock.Lock()
			for count < num_chains {
				it := count
				count++
				count_lock.Unlock()

				// Check src
				channels_acc_a := utils.ListChannelsAcc{
					ChainID: baton_nodes_list[it].ChainID,
				}
				err = utils.ListChannels(ctx, rly_node.Cli, &rly_node.Container, &channels_acc_a)
				if err != nil {
					panic("error listing channels")
				}

				edit_lock.Lock()
				ListChannels[baton_nodes_list[it].ChainID] = channels_acc_a
				edit_lock.Unlock()
				count_lock.Lock()
			}
			count_lock.Unlock()
		}(node)
	}

	wg.Wait()
	return nil
}

// mhSendCmd represents the multihop send command
var mhSendCmd = &cobra.Command{
	Use:   "mhSend src dst",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Send a multihop packet",
	Long:  `Send a multihop packet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		initializeChannelsList()

		start_height, finish_height, err := mhSendRun(args[0], args[1], false)
		if err != nil {
			return err
		}
		fmt.Printf("Start Height: %d, End Height %d, RTT: %d\n", start_height, finish_height, finish_height-start_height)
		return nil
	},
}

// shSendCmd represents the single hop send command
var shSendCmd = &cobra.Command{
	Use:   "shSend src dst",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Send multiple single hop packet",
	Long:  `Send multiple single hop packet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		initializeChannelsList()

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			force = false
		}

		start_height, finish_height, err := shSendRun(args[0], args[1], force)
		if err != nil {
			return err
		}
		fmt.Printf("Start Height: %d, End Height %d, RTT: %d\n", start_height, finish_height, finish_height-start_height)
		return nil
	},
}

// mhSendCmd represents the multihop send command
var mhSendAllCmd = &cobra.Command{
	Use:   "mhSendAll <chain 1> <chain 2>...",
	Short: "Send a multihop packet. Appending pairs of chain ID's will send only between adjacent chains.",
	Long:  `Send a multihop packet. Appending pairs of chain ID's will send only between adjacent chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		total_blocks := 0
		initializeChannelsList()

		// Get the number of replicas
		runs, err := cmd.Flags().GetInt64("runs")
		if err != nil {
			runs = -1
		}

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			force = false
		}

		// Pairs of chains to send between
		arg_len := len(args)
		if arg_len > 0 && arg_len%2 != 0 {
			return errors.New("must have even number of chain pairs")
		}

		allow_pair := func(s, d string) bool {
			if s == d {
				return false
			}

			if arg_len == 0 {
				return true
			}

			for i := 0; i < arg_len-1; i += 2 {
				if (args[i] == s && args[i+1] == d) || (args[i] == d && args[i+1] == s) {
					return true
				}
			}

			return false
		}

		for src := range baton_containers {
			for dst := range baton_containers {
				if allow_pair(src, dst) {
					if runs == 0 {
						break
					}

					start_height, finish_height, err := mhSendRun(src, dst, force)
					if err != nil {
						return err
					}
					total_blocks += finish_height - start_height
					fmt.Printf("%s <-> %s: Start Height: %d, End Height %d, RTT: %d, Total %d\n", src, dst, start_height, finish_height, finish_height-start_height, total_blocks)

					if runs > 0 {
						runs--
					}
				}
			}
		}
		return nil
	},
}

var shSendAllCmd = &cobra.Command{
	Use:   "shSendAll <chain 1> <chain 2>...",
	Short: "Send a single-hop packet. Appending pairs of chain ID's will send only between adjacent chains.",
	Long:  `Send a single-hop packet. Appending pairs of chain ID's will send only between adjacent chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		total_blocks := 0
		initializeChannelsList()

		// Get the number of replicas
		runs, err := cmd.Flags().GetInt64("runs")
		if err != nil {
			runs = -1
		}

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			force = false
		}

		// Pairs of chains to send between
		arg_len := len(args)
		if arg_len > 0 && arg_len%2 != 0 {
			return errors.New("must have even number of chain pairs")
		}

		allow_pair := func(s, d string) bool {
			if s == d {
				return false
			}

			if arg_len == 0 {
				return true
			}

			for i := 0; i < arg_len-1; i += 2 {
				if (args[i] == s && args[i+1] == d) || (args[i] == d && args[i+1] == s) {
					return true
				}
			}

			return false
		}

		for src := range baton_containers {
			for dst := range baton_containers {
				if allow_pair(src, dst) {
					if runs == 0 {
						break
					}

					start_height, finish_height, err := shSendRun(src, dst, force)
					if err != nil {
						return err
					}
					total_blocks += finish_height - start_height
					fmt.Printf("%s <-> %s: Start Height: %d, End Height %d, RTT: %d, Total %d\n", src, dst, start_height, finish_height, finish_height-start_height, total_blocks)

					if runs > 0 {
						runs--
					}
				}
			}
		}
		return nil
	},
}

// pathCmd represents the single hop send command
var pathCmd = &cobra.Command{
	Use:   "path relayer src dst",
	Args:  withUsage(cobra.ExactArgs(3)),
	Short: "Ensure there is a multi-hop path between src and dst.",
	Long:  `Ensure there is a multi-hop path between src and dst.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := config.WithConfigContext(context.Background())

		rly_containers := utils.GetRelayerContainers()

		var rly_to_use utils.HostContainer
		found := false
		for _, r := range rly_containers {
			fmt.Printf("%s\n", utils.GetContainerID(&r.Container))
			if args[0] == utils.GetContainerID(&r.Container) {
				rly_to_use = r
				found = true
			}
		}

		if !found {
			fmt.Printf("Relayer %s is not found\n", args[0])
			return nil
		}

		_, _, path, err := ShortestPaths(ctx, args[1], args[2], nil, nil)
		if err != nil {
			return err
		}

		g_acc := GenerateChannelsAcc{
			Path:     path,
			Wg:       sync.WaitGroup{},
			Channels: make([]string, 1),
		}
		fmt.Printf("Path: %v\n", path)
		utils.WithContainer(ctx, &rly_to_use, GenerateMHTransferChannels, &g_acc)

		return nil
	},
}

// longestPathsCmd represents the single hop send command
var longestPathsCmd = &cobra.Command{
	Use:   "longestPaths",
	Short: "Ensure there is a multi-hop path between src and dst.",
	Long:  `Ensure there is a multi-hop path between src and dst.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		ctx := config.WithConfigContext(context.Background())

		for src := range baton_containers {
			for dst := range baton_containers {
				if src != dst {
					// Ensure there are single hop transfer channels on this path
					_, hops, _, err := ShortestPaths(ctx, src, dst, nil, nil)
					if err != nil {
						return err
					}

					fmt.Printf("Hops from %s %s: %d\n", src, dst, hops)
				}
			}
		}

		return nil
	},
}

var balancesPathsCmd = &cobra.Command{
	Use:   "balances amount",
	Args:  withUsage(cobra.ExactArgs(1)),
	Short: "Ensure there is a multi-hop path between src and dst.",
	Long:  `Ensure there is a multi-hop path between src and dst.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		rly_containers := utils.GetRelayerContainers()
		ctx := config.WithConfigContext(context.Background())

		amount, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return err
		}

		total := math.NewInt(0)
		total_lock := sync.Mutex{}

		wg := sync.WaitGroup{}

		get_balances := func(ctx context.Context, r_cli *client.Client, con *types.Container, acc interface{}) error {
			wg.Add(1)

			go func(t types.Container) {
				defer wg.Done()
				for i := int64(0); i < amount; i++ {
					o, err := utils.ContainerExec(ctx, r_cli, &t, []string{"rly", "q", "balance", fmt.Sprintf("baton-%d", i+1), fmt.Sprintf("k%d", i+1)}, false, true)
					if err != nil {
						panic(err.Error())
					}

					var bl Balance
					if err := json.Unmarshal(o, &bl); err != nil {
						panic("cannot unmarshal balance")
					}

					fmt.Printf("%v\n", bl)

					j := len(bl.Balance) - 1
					for !unicode.IsDigit(rune(bl.Balance[j])) {
						j--
					}

					val, ok := math.NewIntFromString(bl.Balance[:j+1])
					if !ok {
						panic("cannot get integer balance")
					}

					total_lock.Lock()
					total = total.Add(val)
					total_lock.Unlock()

					fmt.Printf("%s : baton-%d : %s\n", utils.GetContainerID(&t), i+1, string(o))
				}
			}(*con)

			return nil
		}

		for _, container := range rly_containers {
			utils.WithContainer(ctx, &container, get_balances, nil)
		}

		wg.Wait()

		fmt.Printf("Total stake: %s\n", total.String())

		return nil
	},
}

// evalCmd represents the eval command
var evalCmd = &cobra.Command{
	Use:   "eval",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("eval called")
	},
}

// genChannelsCmd uses the topology of the network to generate multi-hop channels
// between ever pair of chains.
var genChannelsCmd = &cobra.Command{
	Use:   "genChannels relayer port order version [chain_pairs]...",
	Args:  withUsage(cobra.MinimumNArgs(4)),
	Short: "Generates multi-hop channels between every pair of chains.",
	Long:  `Generates multi-hop channels between every pair of chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		initializeChannelsList()

		baton_containers := utils.GetContainers(utils.SERVICE_LEADER)
		rly_containers, err := utils.GetRelayerProcessors()
		if err != nil {
			return err
		}
		port, order, version := args[1], args[2], args[3]
		ctx := config.WithConfigContext(context.Background())

		// Blocking call that chooses an available relayer
		num_rlys := len(rly_containers)
		type RelayerPicker struct {
			Name     string
			Mu       sync.Mutex
			Selected bool
		}
		relayer_pickers := make([]RelayerPicker, num_rlys)
		j := 0
		for name := range rly_containers {
			relayer_pickers[j].Mu = sync.Mutex{}
			relayer_pickers[j].Selected = false
			relayer_pickers[j].Name = name
			j++
		}

		pick_index := 0
		total_picked := 0
		tp_mu := sync.Mutex{}
		tp_cond := sync.NewCond(&tp_mu)

		pick_relayer := func() (utils.RelayerProcessor, int) {
			var retval utils.RelayerProcessor
			var retind int
			tp_cond.L.Lock()
			for total_picked == num_rlys {
				tp_cond.Wait()
			}

			// find the open relayer
			for i := 0; i < num_rlys; i++ {
				relayer_pickers[pick_index].Mu.Lock()
				if relayer_pickers[pick_index].Selected {
					relayer_pickers[pick_index].Mu.Unlock()
					pick_index = (pick_index + 1) % num_rlys
					continue
				}

				relayer_pickers[pick_index].Selected = true
				retval = rly_containers[relayer_pickers[pick_index].Name]
				relayer_pickers[pick_index].Mu.Unlock()
				total_picked++
				break
			}

			retind = pick_index
			pick_index = (pick_index + 1) % num_rlys
			tp_cond.L.Unlock()

			return retval, retind
		}

		wg := sync.WaitGroup{}

		pairs := args[4:]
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

		for src := range baton_containers {
			for dst := range baton_containers {
				if src != dst && strings.Compare(src, dst) > 0 && use_pair(src, dst) {
					wg.Add(1)
					go func(s, d string) {
						defer wg.Done()
						// Ensure there are single hop transfer channels on this path
						_, _, path, err := ShortestPaths(ctx, s, d, nil, nil)
						if err != nil {
							panic(err.Error())
						}

						rly_to_use, ind := pick_relayer()

						g_acc := GenerateChannelsAcc{
							Path:     path,
							Wg:       sync.WaitGroup{},
							Port:     port,
							Order:    order,
							Version:  version,
							Channels: make([]string, 1),
						}

						fmt.Printf("Generating Path with relayer: %v | %s\n", path, rly_to_use.ID)
						GenerateMHTransferChannels(ctx, rly_to_use.Cli, &rly_to_use.Container, &g_acc)

						tp_cond.L.Lock()
						relayer_pickers[ind].Mu.Lock()
						total_picked--
						relayer_pickers[ind].Selected = false
						relayer_pickers[ind].Mu.Unlock()
						tp_cond.Signal()
						tp_cond.L.Unlock()
					}(src, dst)
				}
			}
		}

		wg.Wait()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(evalCmd)

	evalCmd.AddCommand(mhSendCmd)
	mhSendCmd.Flags().BoolP("force", "", false, "if true, will create channels for all paths")

	evalCmd.AddCommand(shSendCmd)

	evalCmd.AddCommand(mhSendAllCmd)
	mhSendAllCmd.Flags().Int64P("runs", "", -1, "number of sends")
	mhSendAllCmd.Flags().BoolP("force", "", false, "if true, will create channels for all paths")
	mhSendAllCmd.Flags().BoolP("only-channels", "", false, "if true, only create channels. Will not send")

	evalCmd.AddCommand(shSendAllCmd)
	shSendAllCmd.Flags().Int64P("runs", "", -1, "number of sends")
	shSendAllCmd.Flags().BoolP("force", "", false, "if true, will create channels for all paths")

	evalCmd.AddCommand(pathCmd)
	evalCmd.AddCommand(longestPathsCmd)
	evalCmd.AddCommand(balancesPathsCmd)

	evalCmd.AddCommand(genChannelsCmd)
}
