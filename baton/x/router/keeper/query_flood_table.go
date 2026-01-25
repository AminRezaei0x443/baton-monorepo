package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) FloodTable(goCtx context.Context, req *types.QueryFloodTableRequest) (*types.QueryFloodTableResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ft, err := k.GetFloodTable(ctx)
	if err != nil {
		return &types.QueryFloodTableResponse{}, nil
	}

	return &types.QueryFloodTableResponse{
		Size_:      uint32(len(ft.RouterEntries)),
		FloodTable: &ft,
	}, nil
}
