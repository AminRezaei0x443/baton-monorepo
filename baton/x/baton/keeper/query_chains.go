package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) Chains(goCtx context.Context, req *types.QueryChainsRequest) (*types.QueryChainsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	cl, err := k.GetAvailableChains(ctx)
	if err != nil {
		return &types.QueryChainsResponse{}, nil
	}

	return &types.QueryChainsResponse{ChainIds: cl.GetChainIDs()}, nil
}
