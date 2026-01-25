package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) UpdateRoutingTable(goCtx context.Context, msg *types.MsgUpdateRoutingTable) (*types.MsgUpdateRoutingTableResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Compute and store shortest path/next hop
	k.Keeper.ShortestPaths(ctx)

	return &types.MsgUpdateRoutingTableResponse{Table: "test"}, nil
}
