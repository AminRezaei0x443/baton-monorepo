package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) ActivateChannel(goCtx context.Context, msg *types.MsgActivateChannel) (*types.MsgActivateChannelResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	err := k.Keeper.SetChannelStatus(ctx, msg.ChannelId, true)

	return &types.MsgActivateChannelResponse{}, err
}
