package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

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

func createRoute(a *appState) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "route routing_json_file src_port dst_port order ",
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
			c, src, dst, hops, err := a.config.ChainsFromPath(path_name)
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
