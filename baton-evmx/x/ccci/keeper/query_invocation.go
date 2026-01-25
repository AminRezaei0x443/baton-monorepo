package keeper

import (
	"context"

	"baton/x/ccci/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) InvocationAll(goCtx context.Context, req *types.QueryAllInvocationRequest) (*types.QueryAllInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var invocations []types.Invocation
	ctx := sdk.UnwrapSDKContext(goCtx)

	store := ctx.KVStore(k.storeKey)
	invocationStore := prefix.NewStore(store, types.KeyPrefix(types.InvocationKey))

	pageRes, err := query.Paginate(invocationStore, req.Pagination, func(key []byte, value []byte) error {
		var invocation types.Invocation
		if err := k.cdc.Unmarshal(value, &invocation); err != nil {
			return err
		}

		invocations = append(invocations, invocation)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllInvocationResponse{Invocation: invocations, Pagination: pageRes}, nil
}

func (k Keeper) Invocation(goCtx context.Context, req *types.QueryGetInvocationRequest) (*types.QueryGetInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	invocation, found := k.GetInvocation(ctx, req.Id)
	if !found {
		return nil, sdkerrors.ErrKeyNotFound
	}

	return &types.QueryGetInvocationResponse{Invocation: invocation}, nil
}
