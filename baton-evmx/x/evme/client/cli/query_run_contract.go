package cli

import (
	"strconv"

	"baton/x/evme/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdRunContract() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run-contract [addr] [caller] [data]",
		Short: "Query run_contract",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			reqAddr := args[0]
			reqCaller := args[1]
			reqData := args[2]

			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}

			queryClient := types.NewQueryClient(clientCtx)

			params := &types.QueryRunContractRequest{

				Addr:   reqAddr,
				Caller: reqCaller,
				Data:   reqData,
			}

			res, err := queryClient.RunContract(cmd.Context(), params)
			if err != nil {
				return err
			}

			return clientCtx.PrintProto(res)
		},
	}

	flags.AddQueryFlagsToCmd(cmd)

	return cmd
}
