package keeper

import (
	"context"
	"fmt"

	"baton/x/evme/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateRootHash(goCtx context.Context, msg *types.MsgCreateRootHash) (*types.MsgCreateRootHashResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	var rootHash = types.RootHash{
		Creator:    msg.Creator,
		HashDigest: msg.HashDigest,
	}

	id := k.AppendRootHash(
		ctx,
		rootHash,
	)

	return &types.MsgCreateRootHashResponse{
		Id: id,
	}, nil
}

func (k msgServer) UpdateRootHash(goCtx context.Context, msg *types.MsgUpdateRootHash) (*types.MsgUpdateRootHashResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	var rootHash = types.RootHash{
		Creator:    msg.Creator,
		Id:         msg.Id,
		HashDigest: msg.HashDigest,
	}

	// Checks that the element exists
	val, found := k.GetRootHash(ctx, msg.Id)
	if !found {
		return nil, sdkerrors.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.Id))
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, sdkerrors.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	k.SetRootHash(ctx, rootHash)

	return &types.MsgUpdateRootHashResponse{}, nil
}

func (k msgServer) DeleteRootHash(goCtx context.Context, msg *types.MsgDeleteRootHash) (*types.MsgDeleteRootHashResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Checks that the element exists
	val, found := k.GetRootHash(ctx, msg.Id)
	if !found {
		return nil, sdkerrors.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.Id))
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, sdkerrors.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	k.RemoveRootHash(ctx, msg.Id)

	return &types.MsgDeleteRootHashResponse{}, nil
}
