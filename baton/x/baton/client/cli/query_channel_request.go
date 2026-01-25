package cli

import (
	"strconv"

	"baton/x/baton/types"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdChannelRequestQuery() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel-request [sequence]",
		Short: "Query channel-request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			reqInt, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return err
			}

			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}

			queryClient := types.NewQueryClient(clientCtx)

			params := &types.QueryChannelRequestRequest{

				Sequence: uint64(reqInt),
			}

			res, err := queryClient.ChannelRequest(cmd.Context(), params)
			if err != nil {
				return err
			}

			return clientCtx.PrintProto(res)
		},
	}

	flags.AddQueryFlagsToCmd(cmd)

	return cmd
}
