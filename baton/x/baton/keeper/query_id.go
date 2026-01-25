package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) Id(goCtx context.Context, req *types.QueryIdRequest) (*types.QueryIdResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	store := k.getStore(ctx)
	id := string(store.Get(host.KeyBatonChainID()))

	return &types.QueryIdResponse{
		Id: id,
	}, nil
}
