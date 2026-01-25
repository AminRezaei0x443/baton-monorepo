package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChannelStatus(goCtx context.Context, req *types.QueryChannelStatusRequest) (*types.QueryChannelStatusResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	cl, err := k.GetChannelList(ctx)
	if err != nil {
		return &types.QueryChannelStatusResponse{}, nil
	}

	for _, c := range cl.Channels {
		if c.ChannelId == req.ChannelId {
			return &types.QueryChannelStatusResponse{
				Channel: c,
			}, nil
		}
	}

	return &types.QueryChannelStatusResponse{}, nil
}
