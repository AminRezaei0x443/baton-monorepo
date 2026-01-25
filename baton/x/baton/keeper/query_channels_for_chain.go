package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChannelsForChain(goCtx context.Context, req *types.QueryChannelsForChainRequest) (*types.QueryChannelsForChainResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	channels, _ := k.GetAvailableChannels(ctx, req.GetChainId(), req.GetPort())

	return &types.QueryChannelsForChainResponse{
		Channels: channels,
	}, nil
}
