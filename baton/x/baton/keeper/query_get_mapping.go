package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) GetMapping(goCtx context.Context, req *types.QueryGetMappingRequest) (*types.QueryGetMappingResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	// TODO: Process the query
	_ = ctx

	cm, err := k.GetChannelMapping(ctx, req.Channel, req.Port)
	if err != nil {
		return &types.QueryGetMappingResponse{}, err
	}

	return &types.QueryGetMappingResponse{
		ChainIds: cm.GetChainIDs(),
		Policy:   cm.GetPolicy(),
		Id:       cm.GetID(),
	}, nil
}
