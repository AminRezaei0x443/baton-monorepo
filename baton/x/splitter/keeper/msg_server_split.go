package keeper

import (
	"context"
	"encoding/json"
	"fmt"

	"baton/x/splitter/types"

	transfertypes "github.com/cosmos/ibc-go/v7/modules/apps/transfer/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Split(goCtx context.Context, msg *types.MsgSplit) (*types.MsgSplitResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Add user information to this context
	ctx = ctx.WithValue(UserContextKey, UserContext{address: msg.Creator})

	// Add the channels this message should be split along to this context
	ctx = ctx.WithValue(ChannelsSentKey, ChannelsSent{channel_ids: msg.GetChannels()})

	// Send the data to the correct module.
	var transfer_msg transfertypes.MsgTransfer
	if err := json.Unmarshal([]byte(msg.Data), &transfer_msg); err == nil {
		if a, found := k.app[transfertypes.ModuleName]; found {
			// We have registered the transfer module
			return &types.MsgSplitResponse{}, a.Process(ctx, &transfer_msg)
		}
	} else {
		fmt.Printf("An error has occurred: %s\n", err.Error())
	}

	return &types.MsgSplitResponse{}, nil
}
