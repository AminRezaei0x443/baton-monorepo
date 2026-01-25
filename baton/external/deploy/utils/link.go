package utils

import (
	"RelayerDeploy/config"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

type ListChannelsAcc struct {
	ChainID  string
	Channels config.ChannelsInfo
}

type ListConnectionsAcc struct {
	Connections config.ConnectionInfo
}

func ConnectionIsState(ctx context.Context, cli *client.Client, con *types.Container, chainA string, chainB string, state string) (bool, error) {
	// TODO: Fix this function to check properly
	chains := []string{chainA, chainB}
	states_match := 0
	counter_conn := ""

	for i, chain := range chains {
		counterparty := chains[(i+1)%2]

		// Get channels so we can find the chain IDs
		channels_acc := ListChannelsAcc{
			ChainID: chain,
		}
		err := ListChannels(ctx, cli, con, &channels_acc)
		if err != nil {
			return false, err
		}

		if len(channels_acc.Channels.Channels) == 0 {
			// channels not created
			return true, nil
		}

		// Find connection id
		conn_id := ""
		if counter_conn == "" {
			for _, channel := range channels_acc.Channels.Channels {
				if channel.Counterparty.ChainID == counterparty {
					conn_id = channel.ConnectionHops[0]
					break
				}
			}
		} else {
			conn_id = counter_conn
		}

		if conn_id == "" {
			return false, errors.New("connection not found")
		}

		// Get the connection
		var connection config.Connection
		o, err := ContainerExec(ctx, cli, con, []string{"rly", "q", "connection", chain, conn_id, "--log-format", "json"}, false, true)
		if err != nil {
			return false, err
		}

		err = json.Unmarshal(o, &connection)
		if err != nil {
			return false, err
		}

		if connection.Connection.State == state {
			states_match++
			counter_conn = connection.Connection.Counterparty.ConnectionID
		}
	}

	return (states_match == 2), nil
}

func ChannelIsState(ctx context.Context, cli *client.Client, con *types.Container, chainA, chainB, port_id, state string) (bool, error) {
	channels_acc_a := ListChannelsAcc{
		ChainID: chainA,
	}
	err := ListChannels(ctx, cli, con, &channels_acc_a)
	if err != nil {
		return false, err
	}

	channels_acc_b := ListChannelsAcc{
		ChainID: chainB,
	}
	err = ListChannels(ctx, cli, con, &channels_acc_b)
	if err != nil {
		return false, err
	}

	for _, channel := range channels_acc_a.Channels.Channels {
		if channel.Counterparty.ChainID == chainB && channel.State == state && channel.PortID == port_id {
			for _, channel_b := range channels_acc_b.Channels.Channels {
				if channel_b.ChannelID == channel.Counterparty.ChannelID && channel_b.State == state && channel_b.PortID == port_id {
					return true, nil
				}
			}
		}
	}

	return false, nil
}

func ListChannels(ctx context.Context, cli *client.Client, con *types.Container, acc interface{}) error {
	lc_acc, ok := acc.(*ListChannelsAcc)
	if !ok {
		return errors.New("incorrect channel accumulator")
	}

	// Get channels
	o_chan, err := ContainerExec(ctx, cli, con, []string{"rly", "q", "channels", lc_acc.ChainID, "--log-format", "json",
		"--limit", "1500000"}, false, true) // Set pagination limit very high
	if err != nil {
		return err
	}

	// Remove trailing bytes
	o_len := len(o_chan) - 1
	if o_len <= 0 {
		return nil
	}

	fmt.Printf("Checking relayer %s chain %s\n", con.Names[0], lc_acc.ChainID)
	for ; o_len >= 0 && o_chan[o_len] != '}'; o_len-- {
	}

	if o_len <= 0 {
		return nil
	}
	o_chan = o_chan[:o_len+1]

	// Iterate and extract each channel info
	curly_count := 0
	i, j := 0, 0
	var channel_info config.ChannelInfo

	for j < o_len+1 {
		if o_chan[j] == '{' {
			curly_count++
		} else if o_chan[j] == '}' {
			curly_count--
		}

		if curly_count == 0 {
			// parse new channel info
			chan_bytes := o_chan[i : j+1]
			err = json.Unmarshal(chan_bytes, &channel_info)
			if err != nil {
				fmt.Printf("Error marshalling (rly: %s, chain: %s): %v\n from: %s \n", con.Names[0], lc_acc.ChainID,
					string(chan_bytes), string(o_chan))
			} else {
				lc_acc.Channels.Channels = append(lc_acc.Channels.Channels, channel_info)
			}

			i = j + 1

			for i < o_len && (o_chan[i] != '{') {
				i++
				j++
			}
		}
		j++
	}

	// fmt.Printf("%v\n", lc_acc.Channels)

	return nil
}

// Creates a connection between two baton blockchains. Requires the chain ID of
// both blockchains. When the router argument is true, the relayer will create a
// channel that connects the routers on both blockchains. Returns channel info
// for chains A and B. If get_channels is true, return ChannelInfo for both chains.
func LinkChains(ctx context.Context, con *types.Container, cli *client.Client, chainA string, chainB string, router bool, get_channels bool) (config.ChannelsInfo, config.ChannelsInfo, error) {
	if chainA == chainB {
		return config.ChannelsInfo{}, config.ChannelsInfo{}, nil
	}

	path_name := fmt.Sprintf("path-%s-%s", chainA, chainB)

	for {
		// Create path
		_, err := ContainerExec(ctx, cli, con, []string{"rly", "paths", "new", chainA, chainB, path_name}, false, false)
		if err != nil {
			return config.ChannelsInfo{}, config.ChannelsInfo{}, err
		}

		// Check that path exists
		o, err := ContainerExec(ctx, cli, con, []string{"rly", "paths", "show", path_name, "-j"}, false, true)
		if err != nil {
			return config.ChannelsInfo{}, config.ChannelsInfo{}, err
		}

		if string(o[:5]) != "Error" {
			break
		}
	}

	// Create clients
	o_cli, err := ContainerExec(ctx, cli, con, []string{"rly", "tx", "clients", path_name, "--override"}, false, true)
	if err != nil {
		return config.ChannelsInfo{}, config.ChannelsInfo{}, err
	}
	_ = o_cli
	fmt.Printf("%s\n", string(o_cli))

	// Create Connection
	o_con, err := ContainerExec(ctx, cli, con, []string{"rly", "tx", "connection", path_name, "--override"}, false, true)
	if err != nil {
		return config.ChannelsInfo{}, config.ChannelsInfo{}, err
	}
	_ = o_con
	fmt.Printf("%s\n", string(o_con))

	if router {
		// Create router channel
		// rly tx channel path1 --src-port router --dst-port router --order unordered --version "router-1"
		for {
			o_chan, err := ContainerExec(ctx, cli, con, []string{"rly", "tx", "channel", path_name, "--src-port", "router",
				"--dst-port", "router", "--order", "unordered", "--version", "router-1", "--timeout", "300s", "--max-retries", "5", "--override"}, false, true)
			if err != nil {
				return config.ChannelsInfo{}, config.ChannelsInfo{}, err
			}
			_ = o_chan
			fmt.Printf("%s\n", string(o_chan))

			success, err := ChannelIsState(ctx, cli, con, chainA, chainB, "router", "STATE_OPEN")
			if err != nil {
				fmt.Printf("ERROR: %s\n", err.Error())
				return config.ChannelsInfo{}, config.ChannelsInfo{}, err
			}

			if success {
				break
			}

			fmt.Printf("ERROR: Channel between %s and %s not created\n", chainA, chainB)

			// Sometimes we need to recreate the connection. Since 1 retry is enough in most cases, don't bother
			// check whether or not we can get away with not recreating the connection. Just recreate.
			_, err = ContainerExec(ctx, cli, con, []string{"rly", "tx", "connection", path_name, "--override"}, false, true)
			if err != nil {
				return config.ChannelsInfo{}, config.ChannelsInfo{}, err
			}
		}

		if get_channels {
			// Get channels
			lc_acc_a := ListChannelsAcc{
				ChainID: chainA,
				Channels: config.ChannelsInfo{
					Channels: make([]config.ChannelInfo, 0),
				},
			}

			ListChannels(ctx, cli, con, &lc_acc_a)

			lc_acc_b := ListChannelsAcc{
				ChainID: chainB,
				Channels: config.ChannelsInfo{
					Channels: make([]config.ChannelInfo, 0),
				},
			}

			ListChannels(ctx, cli, con, &lc_acc_b)

			return lc_acc_a.Channels, lc_acc_b.Channels, nil
		}
	}

	return config.ChannelsInfo{}, config.ChannelsInfo{}, nil
}

func GetConnectionList(filename string) ([][2]int, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	c := string(content)
	conns := strings.Split(c, "\n")

	connectionList := make([][2]int, 0)
	for _, ct := range conns {
		if ct[0] == '#' {
			continue
		}

		cx := strings.Split(ct, ",")
		c1, c2 := cx[0], cx[1]
		c1i, err := strconv.Atoi(c1)
		if err != nil {
			return nil, err
		}
		c2i, err := strconv.Atoi(c2)
		if err != nil {
			return nil, err
		}
		connectionList = append(connectionList, [2]int{c1i, c2i})
	}

	return connectionList, nil
}
