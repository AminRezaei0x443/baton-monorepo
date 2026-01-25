package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) DeactivateChannel(goCtx context.Context, msg *types.MsgDeactivateChannel) (*types.MsgDeactivateChannelResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	err := k.Keeper.SetChannelStatus(ctx, msg.ChannelId, false)

	return &types.MsgDeactivateChannelResponse{}, err
}
