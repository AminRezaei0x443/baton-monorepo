package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Configure(goCtx context.Context, msg *types.MsgConfigure) (*types.MsgConfigureResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// For now, send a dummy message
	err := k.Keeper.Configure(ctx, &types.ConfigureMsg{
		Status:   0,
		FloodMsg: nil,
	})

	return &types.MsgConfigureResponse{}, err
}
