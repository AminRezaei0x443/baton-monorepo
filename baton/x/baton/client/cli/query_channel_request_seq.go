package cli

import (
    "strconv"
	
	"github.com/spf13/cobra"
    "github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"baton/x/baton/types"
)

var _ = strconv.Itoa(0)

func CmdChannelRequestSeq() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel-request-seq",
		Short: "Query channel-request-seq",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}

			queryClient := types.NewQueryClient(clientCtx)

			params := &types.QueryChannelRequestSeqRequest{
				
            }

            

			res, err := queryClient.ChannelRequestSeq(cmd.Context(), params)
            if err != nil {
                return err
            }

            return clientCtx.PrintProto(res)
		},
	}

	flags.AddQueryFlagsToCmd(cmd)

    return cmd
}
