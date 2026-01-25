package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) ChannelRequest(goCtx context.Context, msg *types.MsgChannelRequest) (*types.MsgChannelRequestResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	msg.Timestamp = uint64(ctx.BlockTime().Unix())
	seq := k.Keeper.GetChannelRequestSeq(ctx) + 1

	k.Keeper.SetChannelRequest(ctx, seq, msg)
	k.Keeper.SetChannelRequestSeq(ctx, seq)

	return &types.MsgChannelRequestResponse{
		Sequence: seq,
	}, nil
}
