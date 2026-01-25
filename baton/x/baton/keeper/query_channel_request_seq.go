package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ChannelRequestSeq(goCtx context.Context, req *types.QueryChannelRequestSeqRequest) (*types.QueryChannelRequestSeqResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	seq := k.GetChannelRequestSeq(ctx)

	return &types.QueryChannelRequestSeqResponse{
		Sequence: seq,
	}, nil
}
