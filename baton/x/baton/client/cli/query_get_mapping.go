package cli

import (
    "strconv"
	
	"github.com/spf13/cobra"
    "github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"baton/x/baton/types"
)

var _ = strconv.Itoa(0)

func CmdGetMapping() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get-mapping [channel] [port]",
		Short: "Query get-mapping",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			 reqChannel := args[0]
			 reqPort := args[1]
			
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}

			queryClient := types.NewQueryClient(clientCtx)

			params := &types.QueryGetMappingRequest{
				
                Channel: reqChannel, 
                Port: reqPort, 
            }

            

			res, err := queryClient.GetMapping(cmd.Context(), params)
            if err != nil {
                return err
            }

            return clientCtx.PrintProto(res)
		},
	}

	flags.AddQueryFlagsToCmd(cmd)

    return cmd
}
