package keeper

import (
	"context"
	"time"

	"baton/x/mail/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) Send(goCtx context.Context, msg *types.MsgSend) (*types.MsgSendResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get last block
	last_block := k.GetBatchSendLastBlock(ctx)

	// Do not send batch yet
	if msg.Batch && (last_block == 0 || (uint64(ctx.BlockHeight())-last_block < types.BatchBlockInterval)) {
		k.SetBatchSend(ctx, msg)

		if last_block == 0 {
			k.SetBatchSendLastBlock(ctx, uint64(ctx.BlockHeight()))
		}
		return &types.MsgSendResponse{}, nil
	}

	timeout_t := uint64(ctx.BlockTime().UnixNano()) + 8*uint64(time.Hour)

	// Send most recent message
	k.SendLetter(ctx, &types.MsgSendLetter{
		From:             ctx.ChainID(),
		Message:          msg.Message,
		Creator:          msg.Creator,
		Port:             msg.Port,
		ChannelID:        msg.Channel,
		TimeoutTimestamp: timeout_t,
	})

	k.SetBatchSendLastBlock(ctx, uint64(ctx.BlockHeight()))
	if msg.Batch {
		batch_lst, err := k.GetBatchSend(ctx)
		if err != nil {
			return &types.MsgSendResponse{}, err
		}

		for _, m := range batch_lst.Msgs {
			k.SendLetter(ctx, &types.MsgSendLetter{
				From:             ctx.ChainID(),
				Message:          m.Message,
				Creator:          m.Creator,
				Port:             m.Port,
				ChannelID:        m.Channel,
				TimeoutTimestamp: timeout_t,
			})
		}

		// Clear
		k.ClearBatchSend(ctx)
	}

	return &types.MsgSendResponse{}, nil
}
