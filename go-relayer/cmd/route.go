package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	routertypes "github.com/sdavidson1177/baton/x/router/types"
	"github.com/spf13/cobra"
)

/* STRUCTS FOR CONFIGURING ROUTER */

type RouteInfo struct {
	Path []string `json:"path"`
}

type RoutingConfig struct {
	Info        RouteInfo `json:"route_info"`
	RouteString string    `json:"route_str"`
	Signature   string    `json:"signature"`
}

/* ****************************** */

// getRouteFromFile reads a JSON-formatted routing file and
// generates a set of instructions to connect the chains across
// channels.
func getRouteFromFile(a *appState, file string) (RoutingConfig, error) {
	// If the user passes in a file, attempt to read the route config from that file
	var config RoutingConfig
	if _, err := os.Stat(file); err != nil {
		return RoutingConfig{}, err
	}

	byt, err := os.ReadFile(file)
	if err != nil {
		return RoutingConfig{}, err
	}

	if err = json.Unmarshal(byt, &config); err != nil {
		return RoutingConfig{}, err
	}

	return config, nil
}

// TODO: RECONCILE CODE AND REMOVE DUPLICATES

// createRouteFromSource generates a multihop channel from a given
// router JSON file.
func createRouteFromSource(a *appState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "route-source routing_json_file src_port dst_port order ",
		Aliases: []string{"rt"},
		Short:   "create a route from source to destination using given JSON file.",
		Long:    strings.TrimSpace(`Create a route from source to destination using given JSON file.`),
		Args:    withUsage(cobra.ExactArgs(4)),
		Example: strings.TrimSpace(fmt.Sprintf(`
$ %s transact route test_route.json
$ %s tx rt route test_route.json`,
			appName, appName,
		)),
		RunE: func(cmd *cobra.Command, args []string) error {
			routeFile := args[0]
			srcPort := args[1]
			dstPort := args[2]
			order := args[3]

			config, err := getRouteFromFile(a, routeFile)
			if err != nil {
				return err
			}

			// Make sure there are enough chains
			num_chains := len(config.Info.Path)
			if num_chains < 2 {
				return fmt.Errorf("not enough chains given. Require at least 2")
			}

			// Create a path using the config information
			path_name := "path"
			for _, chain_name := range config.Info.Path {
				path_name += "_" + chain_name
			}

			// Create the path
			cp_args := make([]string, num_chains+1)
			cp_args[0] = config.Info.Path[0]
			cp_args[1] = config.Info.Path[num_chains-1]
			cp_args[2] = path_name
			for i := 1; i < num_chains-1; i++ {
				cp_args[2+i] = config.Info.Path[i]
			}

			if err := a.CreatePath(cmd, cp_args); err != nil {
				return err
			}

			// Get the chains involved
			c, src, dst, hops, err := a.config.ChainsFromPath(path_name, false)
			if err != nil {
				return err
			}

			// Create the channel along the path

			// create channel if it isn't already created
			// TODO: Version is determined by the security parameters
			//		 Set proper timeout.
			dur, _ := time.ParseDuration("20s")
			return c[src].CreateOpenChannels(cmd.Context(), c[dst], hops, 5, dur, srcPort, dstPort, order, "ics20-1/validators:1", true, a.config.memo(cmd), path_name)
		},
	}

	return cmd
}

// createRoute generates a multihop channel from the source chain to the destination chain.
// Similar to link state protocols, this queries each chain along the path for the next hop.
// Once every chain along the path is known, the channel is created. The source and destination
// chains do not need to be connected directly. However, there must exist a sequence of
// connections from the source chain to the destination.
func createRoute(a *appState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "route src_chain dst_chain src_port dst_port order ",
		Aliases: []string{"rt"},
		Short:   "create a route from source to destination using given JSON file.",
		Long:    strings.TrimSpace(`Create a route from source to destination using given JSON file.`),
		Args:    withUsage(cobra.ExactArgs(5)),
		Example: strings.TrimSpace(fmt.Sprintf(`
$ %s transact route test_route.json
$ %s tx rt route test_route.json`,
			appName, appName,
		)),
		RunE: func(cmd *cobra.Command, args []string) error {
			srcPort := args[2]
			dstPort := args[3]
			order := args[4]
			path := make([]string, 0)

			dst_chain_id := args[1]
			if args[0] == dst_chain_id {
				return fmt.Errorf("cannot have the same chain as source and destination")
			}

			chain, ok := a.config.Chains[args[0]]
			if !ok {
				return errChainNotFound(args[0])
			}

			// Get each hop
			for {
				res, err := chain.ChainProvider.QueryNextHop(cmd.Context(), dst_chain_id)
				if err != nil {
					return err
				}

				// Unmarshal the result
				var route_response routertypes.QueryNextHopResponse
				err = route_response.Unmarshal(res.Response.Value)
				if err != nil {
					return err
				}

				fmt.Printf("Next Hop: %s\n", route_response.String())
				path = append(path, route_response.ChainId)

				// Check if we are at the end
				if route_response.ChainId == dst_chain_id {
					break
				}

				chain, ok = a.config.Chains[route_response.ChainId]
				if !ok {
					return errChainNotFound(route_response.ChainId)
				}
			}

			// Create a path using the config information
			path_name := "path_" + args[0]
			for _, chain_name := range path {
				path_name += "_" + chain_name
			}

			// Create the path
			num_chains := len(path) + 1
			cp_args := make([]string, num_chains+1)
			cp_args[0] = args[0]
			cp_args[1] = args[1]
			cp_args[2] = path_name
			cp_args = append(cp_args[:3], path[:len(path)-1]...)

			if err := a.CreatePath(cmd, cp_args); err != nil {
				return err
			}

			// Create the channel
			// Get the chains involved
			c, src, dst, hops, err := a.config.ChainsFromPath(path_name, false)
			if err != nil {
				return err
			}

			// Create the channel along the path

			// create channel if it isn't already created
			// TODO: Version is determined by the security parameters
			//		 Set proper timeout.
			dur, _ := time.ParseDuration("20s")
			return c[src].CreateOpenChannels(cmd.Context(), c[dst], hops, 5, dur, srcPort, dstPort, order, "ics20-1/validators:1", true, a.config.memo(cmd), path_name)
		},
	}

	return cmd
}
