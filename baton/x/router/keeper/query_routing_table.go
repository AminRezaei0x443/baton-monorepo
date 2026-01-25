package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) RoutingTable(goCtx context.Context, req *types.QueryRoutingTableRequest) (*types.QueryRoutingTableResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	rt, err := k.GetRoutingTable(ctx)
	if err != nil {
		return &types.QueryRoutingTableResponse{}, nil
	}

	return &types.QueryRoutingTableResponse{
		RoutingTable: &rt,
	}, nil
}
