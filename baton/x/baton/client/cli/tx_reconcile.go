package cli

import (
    "strconv"
	
	"github.com/spf13/cobra"
    "github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"baton/x/baton/types"
)

var _ = strconv.Itoa(0)

func CmdReconcile() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "reconcile [channel-1] [channel-2] [port] [index-1] [index-2] [msg]",
		Short: "Broadcast message reconcile",
		Args:  cobra.ExactArgs(6),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
      		 argChannel1 := args[0]
             argChannel2 := args[1]
             argPort := args[2]
             argIndex1 := args[3]
             argIndex2 := args[4]
             argMsg := args[5]
            
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			msg := types.NewMsgReconcile(
				clientCtx.GetFromAddress().String(),
				argChannel1,
				argChannel2,
				argPort,
				argIndex1,
				argIndex2,
				argMsg,
				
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