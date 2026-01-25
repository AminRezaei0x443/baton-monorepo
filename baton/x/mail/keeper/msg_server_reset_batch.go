package keeper

import (
	"context"

	"baton/x/mail/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) ResetBatch(goCtx context.Context, msg *types.MsgResetBatch) (*types.MsgResetBatchResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	k.SetBatchSendLastBlock(ctx, 0)

	return &types.MsgResetBatchResponse{}, nil
}
