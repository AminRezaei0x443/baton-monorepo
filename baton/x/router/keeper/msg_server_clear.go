package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Clear(goCtx context.Context, msg *types.MsgClear) (*types.MsgClearResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	k.Keeper.SetFloodTable(ctx, &types.FloodTable{})

	return &types.MsgClearResponse{}, nil
}
