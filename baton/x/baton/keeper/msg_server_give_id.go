package keeper

import (
	"context"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
)

func (k msgServer) GiveId(goCtx context.Context, msg *types.MsgGiveId) (*types.MsgGiveIdResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	store := k.getStore(ctx)
	store.Set(host.KeyBatonChainID(), []byte(msg.Id))

	return &types.MsgGiveIdResponse{}, nil
}
