package cli

import (
	"strconv"

	"github.com/sdavidson1177/baton/x/router/types"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/spf13/cobra"
)

var _ = strconv.Itoa(0)

func CmdSubmitPath() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-path [destination] [hops]...",
		Short: "Submit a path to be stored by this chain's router.",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argDestination := args[0]
			var argHops []string
			if len(args) > 1 {
				argHops = args[1:]
			} else {
				argHops = make([]string, 0)
			}

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgSubmitPath(
				clientCtx.GetFromAddress().String(),
				argDestination,
				argHops,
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
