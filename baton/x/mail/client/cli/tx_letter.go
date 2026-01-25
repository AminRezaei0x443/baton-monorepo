package cli

import (
    "strconv"
    
	"github.com/spf13/cobra"
    "github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"baton/x/mail/types"
	channelutils "github.com/cosmos/ibc-go/v7/modules/core/04-channel/client/utils"
)

var _ = strconv.Itoa(0)

func CmdSendLetter() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send-letter [src-port] [src-channel] [from] [message]",
		Short: "Send a letter over IBC",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			creator := clientCtx.GetFromAddress().String()
            srcPort := args[0]
            srcChannel := args[1]

             argFrom := args[2]
      		 argMessage := args[3]
      		

            // Get the relative timeout timestamp
            timeoutTimestamp, err := cmd.Flags().GetUint64(flagPacketTimeoutTimestamp)
            if err != nil {
                return err
            }
            consensusState, _, _, err := channelutils.QueryLatestConsensusState(clientCtx, srcPort, srcChannel)
            if err != nil {
                return err
            }
            if timeoutTimestamp != 0 {
                timeoutTimestamp = consensusState.GetTimestamp() + timeoutTimestamp
            }

			msg := types.NewMsgSendLetter(creator, srcPort, srcChannel, timeoutTimestamp, argFrom, argMessage)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}

	cmd.Flags().Uint64(flagPacketTimeoutTimestamp, DefaultRelativePacketTimeoutTimestamp, "Packet timeout timestamp in nanoseconds. Default is 10 minutes.")
	flags.AddTxFlagsToCmd(cmd)

    return cmd
}
