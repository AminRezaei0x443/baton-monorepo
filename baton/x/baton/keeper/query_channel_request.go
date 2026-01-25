package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChannelRequest(goCtx context.Context, req *types.QueryChannelRequestRequest) (*types.QueryChannelRequestResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	cr, err := k.GetChannelRequest(ctx, req.Sequence)
	if err != nil {
		return &types.QueryChannelRequestResponse{}, err
	}

	return &types.QueryChannelRequestResponse{
		Request: &cr,
	}, nil
}
