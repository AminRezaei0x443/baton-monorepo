package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	// "github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/sdavidson1177/baton/x/router/types"
)

var (
	DefaultRelativePacketTimeoutTimestamp = uint64((time.Duration(10) * time.Minute).Nanoseconds())
)

const (
	flagPacketTimeoutTimestamp = "packet-timeout-timestamp"
	listSeparator              = ","
)

// GetTxCmd returns the transaction commands for this module
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      fmt.Sprintf("%s transactions subcommands", types.ModuleName),
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(CmdFlood())
	cmd.AddCommand(CmdUpdateRoutingTable())
	cmd.AddCommand(CmdConfigure())
	cmd.AddCommand(CmdDeactivateChannel())
	cmd.AddCommand(CmdActivateChannel())
	cmd.AddCommand(CmdFlipChannelStatus())
	cmd.AddCommand(CmdClear())
	cmd.AddCommand(CmdSubmitPath())
	cmd.AddCommand(CmdStoreLsa())
	cmd.AddCommand(CmdAcceptLsa())
// this line is used by starport scaffolding # 1

	return cmd
}
