/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/utils"
	"container/heap"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"sync"

	config "RelayerDeploy/config"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

type LinkAcc struct {
	ChainA string
	ChainB string
}

type ConnectionAcc struct {
	NumConnecions    int32
	SetConnections   int32
	RequireConnected bool
	Router           bool
	TargetTopology   [][2]int
	FilledTopology   map[string]bool

	// Create connections in concurrently
	ConcurrentProcesses int32
	Wg                  sync.WaitGroup
	Lock                sync.Mutex
}

type AppendChannelInfoAcc struct {
	Batons    map[string]utils.HostContainer
	Completed bool
}

/* Data Structures for Dijkstra */

type ChainVertex struct {
	Chain       config.ChainData
	PrevChainId string
	Priority    int32
	Index       int32
	Neighbours  []config.Neighbour
}

type DJQueue []*ChainVertex

func (q DJQueue) Len() int { return len(q) }

func (q DJQueue) Less(i, j int) bool {
	return q[i].Priority < q[j].Priority
}

func (q DJQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
	q[i].Index = int32(i)
	q[j].Index = int32(j)
}

func (q *DJQueue) Push(x any) {
	n := len(*q)
	item := x.(*ChainVertex)
	item.Index = int32(n)
	*q = append(*q, item)
}

func (q *DJQueue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.Index = -1 // for safety
	*q = old[0 : n-1]
	return item
}

func (q *DJQueue) Find(chain_id string) *ChainVertex {
	for _, v := range *q {
		if v.Chain.ChainID == chain_id {
			return v
		}
	}
	return nil
}

func (q *DJQueue) Update(item *ChainVertex, value config.ChainData, priority int32, prev string) {
	item.Chain = value
	item.Priority = priority
	item.PrevChainId = prev
	heap.Fix(q, int(item.Index))
}

/********************************/

// ShortestPaths computes the shortest bath from a source chain to a destination chain.
// If either the src or dst arguments are the empty string, this function can be used to determine
// whether or not the graph is connected. In that case, the boolean represents whether the
// graph is connected or not. Otherwise, the int is the number of hops from src to dst.
// If data is nil, read from config file. Otherwise, use given data. Also returns the chain IDs
// from source to destination.
func ShortestPaths(ctx context.Context, src string, dst string, data *config.ConfigData, allowed_chains []string) (bool, int, []string, error) {
	// Get the list of chains
	var conf_data config.ConfigData
	var conf *config.Config
	conf = nil

	if data == nil {
		conf = config.GetConfig(ctx)
		if conf == nil {
			return false, 0, nil, errors.New("cannot get config")
		}

		conf.Lock()
		cd, err := conf.Read()
		conf.UnLock()
		if err != nil {
			return false, 0, nil, err
		}

		conf_data = cd
	} else {
		conf_data = *data
	}

	// Check memoized result
	if conf_data.Connected && (src == "" || dst == "") {
		return true, 0, nil, nil
	}

	num_chains := len(conf_data.Chains)

	pq := make(DJQueue, num_chains)
	for index, chain := range conf_data.Chains {
		pq[index] = &ChainVertex{
			Chain:       chain,
			Priority:    int32(num_chains + 1),
			Index:       int32(index),
			PrevChainId: "",
			Neighbours:  make([]config.Neighbour, len(conf_data.ChainNeighbours[chain.ChainID])),
		}

		copy(pq[index].Neighbours, conf_data.ChainNeighbours[chain.ChainID])

		if ((src == "" || dst == "") && index == 0) ||
			(pq[index].Chain.ChainID == src) {
			pq[index].Priority = 0
		}
	}
	heap.Init(&pq)

	in := func(subject string, search_space []string) bool {
		for _, s := range search_space {
			if subject == s {
				return true
			}
		}
		return false
	}

	checked := make([]*ChainVertex, 0)
	find_path := func(src_chain string, dst_chain *ChainVertex) []string {
		chain_path := []ChainVertex{*dst_chain}
		for chain_path[0].Chain.ChainID != src_chain {
			for _, checked_chain := range checked {
				if checked_chain.Chain.ChainID == chain_path[0].PrevChainId {
					chain_path = append([]ChainVertex{*checked_chain}, chain_path...)
					break
				}
			}
		}

		chain_mirror := make([]string, 0)
		for _, cc := range chain_path {
			chain_mirror = append(chain_mirror, cc.Chain.ChainID)
		}

		return chain_mirror
	}

	// Algo
	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*ChainVertex)
		checked = append(checked, item)

		if item.Priority == int32(num_chains+1) {
			// This chain is unreachable, thus the graph is not connected
			// possibly the source or destination chain cannot be found.
			return false, 0, nil, nil
		}

		// Ignore certain chains
		if allowed_chains != nil && !in(item.Chain.ChainID, allowed_chains) {
			continue
		}

		if src != "" && dst != "" && item.Chain.ChainID == dst {
			// Print data
			// fmt.Fprintf(os.Stderr, "Neighbours: %v\n", conf_data.ChainNeighbours)

			// Found the destination chain
			return true, int(item.Priority), find_path(src, item), nil
		}

		for _, neighbour := range item.Neighbours {
			n_vertex := pq.Find(neighbour.ChainID)
			if n_vertex == nil {
				continue
			}

			alt := item.Priority + 1
			if alt < n_vertex.Priority {
				pq.Update(n_vertex, n_vertex.Chain, alt, item.Chain.ChainID)
			}
		}
	}

	// Graph is full connected
	if conf != nil {
		conf.Lock()
		defer conf.UnLock()

		conf_data, err := conf.Read()
		if err != nil {
			return true, 0, nil, err
		}
		conf_data.Connected = true
		conf.Write(&conf_data)
	}

	if data != nil {
		data.Connected = true
	}

	return true, 0, nil, nil
}

// Creates a connection between two chains
func LinkBaton(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	link_acc, ok := acc.(*LinkAcc)
	if !ok {
		return errors.New("incorrect accumulator type for LinkBaton")
	}

	a, b, err := utils.LinkChains(ctx, con, cli, link_acc.ChainA, link_acc.ChainB, false, true)
	if err != nil {
		return err
	}

	conf := config.GetConfig(ctx)
	if conf == nil {
		return errors.New("cannot get config")
	}

	conf.Lock()
	defer conf.UnLock()

	conf_data, err := conf.Read()
	if err != nil {
		return errors.New("cannot read config")
	}

	conf_data.ChainChannels[link_acc.ChainA] = a
	conf_data.ChainChannels[link_acc.ChainB] = b

	err = conf.Write(&conf_data)
	if err != nil {
		return errors.New("cannot write config")
	}

	return err
}

// Loads the topology from a topology json given that represents a already connected network
func LoadTopology(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	conn_acc, ok := acc.(*ConnectionAcc)
	if !ok {
		return errors.New("incorrect accumulator type for GenerateConnections")
	}

	// Check that there are at least two chains
	conf := config.GetConfig(ctx)
	if conf == nil {
		return errors.New("cannot get config")
	}

	// race-free pick and mark as done functions
	pick := func() (int, int) {
		conn_acc.Lock.Lock()
		defer conn_acc.Lock.Unlock()
		net := conn_acc.TargetTopology

		var x1, x2 int
		var s string
		for {
			if len(net) == 0 {
				return -1, -1
			}
			p := net[0]
			x1, x2 = p[0], p[1]
			s = fmt.Sprintf("%d-%d", x1, x2)
			if !conn_acc.FilledTopology[s] {
				break
			}
			net = net[1:]
		}

		conn_acc.SetConnections++
		conn_acc.FilledTopology[s] = true
		return x1, x2
	}

	sc := conn_acc.Router
	ri := utils.GetContainerIndex(con)

	// Wait group tings
	conn_acc.Wg.Add(1)

	// Generate connections
	make_connections := func(rly_con types.Container, set_channels bool, relayer_index int64) {
		defer conn_acc.Wg.Done()

		conf.Lock()
		cache, err := conf.Read()
		conf.UnLock()

		if err != nil {
			fmt.Printf("Error: could not read config when making connections\n")
			return
		}

		for {
			// Find two chains that are connected in topology, and the link is not created yet
			a_i, b_i := pick()
			if a_i == -1 || b_i == -1 {
				break
			}

			if a_i == b_i {
				continue
			}

			// Link those chains
			_, _, err := utils.LinkChains(ctx, &rly_con, cli, cache.Chains[a_i].ChainID, cache.Chains[b_i].ChainID, set_channels, false)
			if err != nil {
				return
			}
		}
	}

	go make_connections(*con, sc, ri)

	return nil
}

// AppendChannelInfo appends the channel information of all blockchains to the config file
func AppendChannelInfo(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	app_acc := acc.(*AppendChannelInfoAcc)
	if app_acc.Completed {
		return nil
	}

	// Successfully created channel. Write to config file
	conf := config.GetConfig(ctx)
	if conf == nil {
		return errors.New("cannot get config")
	}

	fmt.Println("Attempting lock")
	conf.Lock()
	defer conf.UnLock()
	fmt.Println("Acquired lock")

	conf_data, err := conf.Read()
	if err != nil {
		return errors.New("cannot read config")
	}

	for _, c := range conf_data.Chains {
		// Clear neighbours information if it was populated
		delete(conf_data.ChainNeighbours, c.ChainID)

		// Get channels
		lc_acc := utils.ListChannelsAcc{
			ChainID: c.ChainID,
			Channels: config.ChannelsInfo{
				Channels: make([]config.ChannelInfo, 0),
			},
		}

		utils.ListChannels(ctx, cli, con, &lc_acc)

		// Remove failed channels. TODO. fix
		// for _, channel := range lc_acc.Channels.Channels {
		// 	if channel.State != "STATE_OPEN" {
		// 		fmt.Printf("Deactivating channel %s on chain %s\n", channel.ChannelID, c.ChainID)
		// 		time.Sleep(2 * time.Second)
		// 		container := app_acc.Batons[c.ChainID]
		// 		o, _ := utils.ContainerExec(ctx, cli, &container, []string{
		// 			"batond", "tx", "router", "deactivate-channel", channel.ChannelID, "--from", "alice", "--gas", "auto", "-y",
		// 		}, false, true)
		// 		fmt.Printf("%s\n", string(o))
		// 	}
		// }

		conf_data.ChainChannels[c.ChainID] = lc_acc.Channels

		for _, channel := range lc_acc.Channels.Channels {
			found := false
			for _, n := range conf_data.ChainNeighbours[c.ChainID] {
				if n.ChainID == channel.Counterparty.ChainID {
					found = true
					break
				}
			}

			if !found {
				conf_data.ChainNeighbours[c.ChainID] = append(conf_data.ChainNeighbours[c.ChainID], config.Neighbour{
					ChainID:   channel.Counterparty.ChainID,
					RelayerID: utils.GetContainerID(con),
				})
			}
		}

		err = conf.Write(&conf_data)
		if err != nil {
			return errors.New("cannot write config")
		}
	}

	app_acc.Completed = true
	return nil
}

/* COMMANDS */

// linkCmd represents the link command
var linkCmd = &cobra.Command{
	Use:   "link",
	Short: "Link commands.",
	Long:  `Link commands.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("link commands")
	},
}

// linkCmd represents the link command
var linkLinkCmd = &cobra.Command{
	Use:   "link chain_a chain_b",
	Args:  withUsage(cobra.ExactArgs(2)),
	Short: "Creates connection between two blockchains.",
	Long: `Creates connection between two blockchains. Takes as arguments the
	chain IDs of the two chains you would like to connect.`,
	Run: func(cmd *cobra.Command, args []string) {
		link_acc := LinkAcc{
			ChainA: args[0],
			ChainB: args[1],
		}

		utils.IterateContainers(utils.SERVICE_RELAYER, LinkBaton, &link_acc)
	},
}

// connectCmd will create a given number of connections randomly
// amoung the blockchains.
var connectCmd = &cobra.Command{
	Use:   "connect num_connections num_chains",
	Args:  withUsage(cobra.MinimumNArgs(1)),
	Short: "Randomly creates connections between blockchains.",
	Long: `Creates a given number of connections randomly
	amoung the blockchains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fully_connect, err := cmd.Flags().GetBool("full")
		if err != nil {
			fully_connect = true
		}
		_ = fully_connect

		router_channel, err := cmd.Flags().GetBool("router")
		if err != nil {
			router_channel = true
		}

		num_connections, err := strconv.ParseInt(args[0], 10, 32)
		if err != nil {
			return err
		}

		num_chains, err := strconv.ParseInt(args[1], 10, 32)
		if err != nil {
			return err
		}

		// Generate the random topology
		fmt.Println("Generating Topology...")
		connectionList := make([][2]int, 0)
		for i := int64(0); i < num_connections; i++ {
			var a, b int
			for {
				a, b = rand.Intn(int(num_chains)), rand.Intn(int(num_chains))

				if a == b {
					continue
				}

				found := false
				for _, c := range connectionList {
					if (c[0] == a && c[1] == b) || (c[1] == a && c[0] == b) {
						found = true
						break
					}
				}

				if found {
					continue
				}

				// New pair
				break
			}

			connectionList = append(connectionList, [2]int{a, b})
		}

		fmt.Println("Prepare:")
		fmt.Printf("> Got Topology with %d connections. \n", num_connections)
		fmt.Printf("Pairs of connections\n")
		for _, c := range connectionList {
			fmt.Printf("%d,%d\n", c[0], c[1])
		}

		conn_acc := ConnectionAcc{
			NumConnecions:    int32(num_connections),
			SetConnections:   0,
			RequireConnected: false,
			TargetTopology:   connectionList,
			FilledTopology:   make(map[string]bool),

			ConcurrentProcesses: 1, // TODO: Probably don't need
			Router:              router_channel,
			Wg:                  sync.WaitGroup{},
			Lock:                sync.Mutex{},
		}

		// Generate connections and channels
		if err := utils.IterateContainers(utils.SERVICE_RELAYER, LoadTopology, &conn_acc); err != nil {
			return nil
		}
		conn_acc.Wg.Wait()

		// Append channel information to the configuration
		batons := utils.GetContainers(utils.SERVICE_LEADER)
		app_acc := AppendChannelInfoAcc{
			Batons:    batons,
			Completed: false,
		}
		if err := utils.IterateContainers(utils.SERVICE_RELAYER, AppendChannelInfo, &app_acc); err != nil {
			return nil
		}
		return nil
	},
}

// recreateCmd will recreate a topology from a json file
// among the blockchains.
var recreateCmd = &cobra.Command{
	Use:   "recreateTopology connection_file",
	Args:  withUsage(cobra.MinimumNArgs(1)),
	Short: "Recreate the connection based on the given topology between blockchains.",
	Long:  `Recreate the connection based on the given topology between blockchains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		router_channel, err := cmd.Flags().GetBool("router")
		if err != nil {
			router_channel = true
		}

		// /Volumes/Workspace/IBC/cosmos-analysis/full-graph.txt

		connectionList, err := utils.GetConnectionList(args[0])
		if err != nil {
			return err
		}

		num_connections := int32(len(connectionList))

		fmt.Println("Prepare:")
		fmt.Printf("> Got Topology with %d connections. \n", num_connections)
		conn_acc := ConnectionAcc{
			NumConnecions:    num_connections,
			SetConnections:   0,
			RequireConnected: false,
			TargetTopology:   connectionList,
			FilledTopology:   make(map[string]bool),

			ConcurrentProcesses: 1, // TODO: Probably don't need
			Router:              router_channel,
			Wg:                  sync.WaitGroup{},
			Lock:                sync.Mutex{},
		}

		// Generate connections and channels
		if err := utils.IterateContainers(utils.SERVICE_RELAYER, LoadTopology, &conn_acc); err != nil {
			return nil
		}
		conn_acc.Wg.Wait()

		// Append channel information to the configuration
		batons := utils.GetContainers(utils.SERVICE_LEADER)
		app_acc := AppendChannelInfoAcc{
			Batons:    batons,
			Completed: false,
		}
		if err := utils.IterateContainers(utils.SERVICE_RELAYER, AppendChannelInfo, &app_acc); err != nil {
			return nil
		}
		return nil
	},
}

// channelCmd will create a channel
var channelCmd = &cobra.Command{
	Use:   "channel src_port dst_port order version chain_ids...",
	Args:  withUsage(cobra.MinimumNArgs(6)),
	Short: "Create channel on blockchains. Assumes a single relayer. There must be connections between the chains.",
	Long:  `Create channel on blockchains. Assumes a single relayer. There must be connections between the chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		src_port, dst_port, order, version := args[0], args[1], args[2], args[3]
		chain_ids := args[4:]
		num_chains := len(chain_ids)
		completed := false

		random_relayer, err := cmd.Flags().GetBool("random-relayer")
		if err != nil {
			random_relayer = true
		}

		chosen_relayer := ""

		create_channel := func(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
			if chosen_relayer != utils.GetContainerID(con) {
				return nil
			}

			u := uuid.New()

			// intermediate paths
			if num_chains > 2 {
				for i := 0; i < len(chain_ids)-1; i++ {
					path_cmd_inter := []string{"rly", "paths", "new", chain_ids[i], chain_ids[i+1], fmt.Sprintf("path-%s-%d", u, i)}
					_, err_inter := utils.ContainerExec(ctx, cli, con, path_cmd_inter, false, true)
					if err_inter != nil {
						return err_inter
					}
				}
			}

			path_cmd := []string{"rly", "paths", "new", chain_ids[0], chain_ids[num_chains-1], fmt.Sprintf("path-%s", u)}
			if num_chains > 2 {
				path_cmd = append(path_cmd, chain_ids[1:num_chains-1]...)
			}

			o, _ := utils.ContainerExec(ctx, cli, con, path_cmd, false, true)

			fmt.Printf("Path: %v\n%s\n", path_cmd, string(o))

			o, err := utils.ContainerExec(ctx, cli, con, []string{"rly", "tx", "channel", fmt.Sprintf("path-%s", u),
				"--src-port", src_port, "--dst-port", dst_port, "--order", order, "--version", version, "--timeout", "300s", "--override"}, false, true)
			if err != nil {
				return err
			}
			fmt.Printf("%s\n", string(o))
			return nil
		}

		relayer_containers := utils.GetRelayerContainers()
		var rly utils.HostContainer
		key_index := 0
		if random_relayer {
			key_index = rand.Intn(len(relayer_containers))
		}
		for _, v := range relayer_containers {
			if key_index == 0 {
				rly = v
				break
			}
			key_index--
		}

		chosen_relayer = utils.GetContainerID(&rly.Container)

		if err := utils.IterateContainers(utils.SERVICE_RELAYER, create_channel, &completed); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(linkCmd)

	linkCmd.AddCommand(linkLinkCmd)

	linkCmd.AddCommand(connectCmd)
	connectCmd.Flags().BoolP("full", "f", true, "whether or not to fully connect the graph")
	connectCmd.Flags().BoolP("router", "", true, "if true, creates a router channel for each connection")

	linkCmd.AddCommand(recreateCmd)
	recreateCmd.Flags().BoolP("router", "", true, "if true, creates a router channel for each connection")

	linkCmd.AddCommand(channelCmd)
	channelCmd.Flags().BoolP("random-relayer", "", true, "if true, chooses a relayer at random")
}
