package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) FlipChannelStatus(goCtx context.Context, msg *types.MsgFlipChannelStatus) (*types.MsgFlipChannelStatusResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	err := k.Keeper.FlipChannelStatus(ctx, msg.ChannelId)
	if err != nil {
		return &types.MsgFlipChannelStatusResponse{}, err
	}

	// For our purposes, we will make this also trigger a flood.
	// _, err = k.Flood(ctx, types.NewMsgFlood(msg.Creator))

	return &types.MsgFlipChannelStatusResponse{}, err
}
