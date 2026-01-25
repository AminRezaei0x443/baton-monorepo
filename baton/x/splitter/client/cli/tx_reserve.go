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

func CmdReserve() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reserve [port] [channel] [bcrypt-hash]",
		Short: "Reserves a channel id on the destination chain using the given port and channel id as the base channel",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			argPort := args[0]
			argChannel := args[1]
			argBcryptHash := args[2]

			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgReserve(
				clientCtx.GetFromAddress().String(),
				argPort,
				argChannel,
				argBcryptHash,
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
