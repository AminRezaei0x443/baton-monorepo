package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChannelList(goCtx context.Context, req *types.QueryChannelListRequest) (*types.QueryChannelListResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	cl, err := k.GetChannelList(ctx)
	if err != nil {
		return &types.QueryChannelListResponse{}, err
	}

	return &types.QueryChannelListResponse{
		Channels: &cl,
	}, nil
}
