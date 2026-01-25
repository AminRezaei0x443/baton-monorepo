package cli

import (
	"strconv"

	"baton/x/splitter/types"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdCheckEndpoint() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check-endpoint [base] [base_port] [compare] [compare_port]",
		Short: "Broadcast message check-endpoint",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argBase := args[0]
			argBasePort := args[1]
			argCompare := args[2]
			argComparePort := args[3]

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgCheckEndpoint(
				clientCtx.GetFromAddress().String(),
				argBase,
				argBasePort,
				argCompare,
				argComparePort,
			)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}

	flags.AddTxFlagsToCmd(cmd)

	return cmd
}
