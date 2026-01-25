package keeper

import (
	"context"

	"baton/x/evme/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) RootHashAll(goCtx context.Context, req *types.QueryAllRootHashRequest) (*types.QueryAllRootHashResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var rootHashs []types.RootHash
	ctx := sdk.UnwrapSDKContext(goCtx)

	store := ctx.KVStore(k.storeKey)
	rootHashStore := prefix.NewStore(store, types.KeyPrefix(types.RootHashKey))

	pageRes, err := query.Paginate(rootHashStore, req.Pagination, func(key []byte, value []byte) error {
		var rootHash types.RootHash
		if err := k.cdc.Unmarshal(value, &rootHash); err != nil {
			return err
		}

		rootHashs = append(rootHashs, rootHash)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllRootHashResponse{RootHash: rootHashs, Pagination: pageRes}, nil
}

func (k Keeper) RootHash(goCtx context.Context, req *types.QueryGetRootHashRequest) (*types.QueryGetRootHashResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	rootHash, found := k.GetRootHash(ctx, req.Id)
	if !found {
		return nil, sdkerrors.ErrKeyNotFound
	}

	return &types.QueryGetRootHashResponse{RootHash: rootHash}, nil
}
