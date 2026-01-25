package cli

import (
	"strconv"

	"baton/x/evme/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdDeployContract() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deploy-contract [deployer] [code]",
		Short: "Query deploy_contract",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			reqDeployer := args[0]
			reqCode := args[1]

			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}

			queryClient := types.NewQueryClient(clientCtx)

			params := &types.QueryDeployContractRequest{

				Deployer: reqDeployer,
				Code:     reqCode,
			}

			res, err := queryClient.DeployContract(cmd.Context(), params)
			if err != nil {
				return err
			}

			return clientCtx.PrintProto(res)
		},
	}

	flags.AddQueryFlagsToCmd(cmd)

	return cmd
}
