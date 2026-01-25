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

func CmdChannelRequest() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "channel-request [dst] [policy] [creation-tip] [validation-tip] [memo]",
		Short: "Broadcast message channel-request",
		Args:  cobra.ExactArgs(5),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argDst := args[0]
			argPolicy := args[1]
			argCreationTip := args[2]
			argValidationTip := args[3]
			argMemo := args[4]

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgChannelRequest(
				clientCtx.GetFromAddress().String(),
				argDst,
				argPolicy,
				argCreationTip,
				argValidationTip,
				argMemo,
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
