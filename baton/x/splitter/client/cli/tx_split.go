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

func CmdSplit() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "split [data] [dst-chain-id] [sequences]...",
		Short: "Broadcast message split",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argData := args[0]
			argDstChainId := args[1]
			argSequences := args[2:]

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgSplit(
				clientCtx.GetFromAddress().String(),
				argData,
				argDstChainId,
				argSequences,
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
