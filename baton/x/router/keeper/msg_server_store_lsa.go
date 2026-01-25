package keeper

import (
	"context"
	"fmt"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) StoreLsa(goCtx context.Context, msg *types.MsgStoreLsa) (*types.MsgStoreLsaResponse, error) {
	// This does the exact same thing as flood except does not broadcast the LSA
	ctx := sdk.UnwrapSDKContext(goCtx)

	flood_msg, err := k.GenerateFloodMsg(ctx)
	if err != nil {
		return &types.MsgStoreLsaResponse{}, err
	}

	// Add to our routing table
	if err = k.Keeper.UpdateFloodTable(ctx, flood_msg); err != nil {
		return &types.MsgStoreLsaResponse{}, fmt.Errorf("cannot update routing table")
	}

	return &types.MsgStoreLsaResponse{}, nil
}
