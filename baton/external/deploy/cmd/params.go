/*
Copyright © 2024 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"RelayerDeploy/utils"
	"errors"
	"fmt"
	"math/rand"
	"strconv"

	"github.com/spf13/cobra"
)

// paramsCmd represents the params command
var paramsCmd = &cobra.Command{
	Use:   "params",
	Short: "Edit parameters for benchmarking",
	Long:  `Edit parameters for benchmarking`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("params called")
	},
}

// sparsifyCmd represents the params command
var sparsifyCmd = &cobra.Command{
	Use:   "sparsify pair_file num_links degree_percentage_min degree_percentage_max delta",
	Args:  withUsage(cobra.ExactArgs(5)),
	Short: "Sparsifies connections",
	Long: `Sparsifies connections. Takes in pair of connections. The csv file
	has on each new line:
	
	<chain a #>,<chain b #>
	
	The degree of each chain will be at least 'degree percentage min' and at most 
	'degree percentage max' of the original. Degrees are allowed to violate restraint
	if the absolute number of links is no more than 'delta' away from the original.
	That percentage value should be between 1 and 100`,
	RunE: func(cmd *cobra.Command, args []string) error {
		max_tries := 300

		num, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errors.New("invalid number of links")
		}

		perc, err := strconv.ParseInt(args[2], 10, 64)
		if err != nil || perc < 1 || perc > 99 {
			return errors.New("invalid percentage")
		}

		perc_m, err := strconv.ParseInt(args[3], 10, 64)
		if err != nil || perc_m < 1 || perc_m > 99 || perc_m <= perc {
			return errors.New("invalid percentage max")
		}

		delta, err := strconv.ParseInt(args[4], 10, 64)
		if err != nil {
			return errors.New("invalid delta")
		}

		connectionList, err := utils.GetConnectionList(args[0])
		if err != nil {
			return err
		}
		num_connections := len(connectionList)

		if num_connections < int(num) {
			return errors.New("number of connections greater than sparsification number")
		}

		// Get original degrees
		orig_degrees := make([]int, 0)
		lod := 0
		for _, c := range connectionList {
			max_val := c[0]
			if c[1] > max_val {
				max_val = c[1]
			}

			if max_val+1 > lod {
				// extend
				tmp := make([]int, max_val+1-lod)
				orig_degrees = append(orig_degrees, tmp...)
				lod = max_val + 1
			}

			orig_degrees[c[0]]++
			orig_degrees[c[1]]++
		}

		new_connection_list := make([][2]int, 0)
		i := 0

		for ; i < max_tries; i++ {
			// Choose links
			choices := make([]int, 0)
			for chosen := int64(0); chosen < num; chosen++ {
				val := rand.Intn(num_connections)
				for {
					found := false
					for _, v := range choices {
						if v == val {
							found = true
							break
						}
					}

					if !found {
						choices = append(choices, val)
						break
					}

					val = rand.Intn(num_connections)
				}
			}

			// Make new connections
			for _, c := range choices {
				new_connection_list = append(new_connection_list, connectionList[c])
			}

			// Check degrees
			new_degrees := make([]int, len(orig_degrees))
			for _, c := range new_connection_list {
				new_degrees[c[0]]++
				new_degrees[c[1]]++
			}

			// Ensure no node is completely disconnected
			for _, c := range connectionList {
				if new_degrees[c[0]] == 0 || new_degrees[c[1]] == 0 {
					new_connection_list = append(new_connection_list, c)
					new_degrees[c[0]]++
					new_degrees[c[1]]++
				}
			}

			success := true
			for j, c := range new_degrees {
				// Check delta
				if orig_degrees[j]-c < int(delta) {
					continue
				}

				if orig_degrees[j] != 0 && (100.0*float64(c)/float64(orig_degrees[j]) < float64(perc) ||
					100.0*float64(c)/float64(orig_degrees[j]) > float64(perc_m)) {
					// fmt.Printf("Incorrect degree! %d -> [%d, %d], %v\n", j, c, orig_degrees[j], float64(perc))
					success = false
					break
				}
			}

			if success {
				break
			}

			// failed try again
			new_connection_list = make([][2]int, 0)
		}

		if i == max_tries {
			return fmt.Errorf("reached max tries (%d)", max_tries)
		}

		for _, c := range new_connection_list {
			fmt.Printf("%d,%d\n", c[0], c[1])
		}

		return nil
	},
}

// condenseCmd represents the params command
var condenseCmd = &cobra.Command{
	Use:   "condense pair_file cluster_size",
	Args:  withUsage(cobra.MinimumNArgs(2)),
	Short: "Condenses chains.",
	Long:  `Condenses chains.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cl, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return errors.New("invalid cluster size")
		}
		_ = cl

		connectionList, err := utils.GetConnectionList(args[0])
		if err != nil {
			return err
		}
		num_connections := len(connectionList)
		_ = num_connections

		// Get original degrees
		orig_degrees := make([]int, 0)
		lod := 0
		for _, c := range connectionList {
			max_val := c[0]
			if c[1] > max_val {
				max_val = c[1]
			}

			if max_val+1 > lod {
				// extend
				tmp := make([]int, max_val+1-lod)
				orig_degrees = append(orig_degrees, tmp...)
				lod = max_val + 1
			}

			orig_degrees[c[0]]++
			orig_degrees[c[1]]++
		}

		// Order of most connected chains
		mccs := make([]int, 0)
		tmp := make([]int, 0)
		inf := 100000000
		for i := 0; i < lod; {
			top := -1
			for i, c := range orig_degrees {
				if c > top && c < inf {
					tmp = make([]int, 0)
					tmp = append(tmp, i)
					top = c
				} else if c == top {
					tmp = append(tmp, i)
				}
			}

			mccs = append(mccs, tmp...)
			inf = top
			i += len(tmp)
		}

		// fmt.Printf("%v\n", mccs)

		// reindex connection list
		cluster_number := 1
		for j := 0; j < lod; j += int(cl) {
			cluster := make([]int, 0)
			for k := 0; k < int(cl); k++ {
				cluster = append(cluster, mccs[j+k])
			}

			for k, c := range connectionList {
				for pair := range []int{0, 1} {
					found := false
					for _, l := range cluster {
						if c[pair] == l {
							found = true
						}
					}

					if found {
						connectionList[k][pair] = -1 * cluster_number
					}
				}
			}

			cluster_number++
		}

		for k := range connectionList {
			connectionList[k][0] = (connectionList[k][0] * (-1)) - 1
			connectionList[k][1] = (connectionList[k][1] * (-1)) - 1
		}

		for _, c := range connectionList {
			if c[0] != c[1] {
				fmt.Printf("%d,%d\n", c[0], c[1])
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(paramsCmd)
	paramsCmd.AddCommand(sparsifyCmd)
	paramsCmd.AddCommand(condenseCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// paramsCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// paramsCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
