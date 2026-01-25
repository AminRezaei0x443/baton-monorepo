package cli

import (
	"strconv"

	"baton/x/baton/types"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdSubmitMapping() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-mapping [channel] [port] [chain-ids]...",
		Short: "Broadcast message submit-mapping",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argChannel := args[0]
			argPort := args[1]
			argChainIds := args[2:]

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgSubmitMapping(
				clientCtx.GetFromAddress().String(),
				argChannel,
				argPort,
				argChainIds,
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
