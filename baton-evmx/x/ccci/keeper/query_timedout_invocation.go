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

func (k Keeper) TimedoutInvocationAll(goCtx context.Context, req *types.QueryAllTimedoutInvocationRequest) (*types.QueryAllTimedoutInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var timedoutInvocations []types.TimedoutInvocation
	ctx := sdk.UnwrapSDKContext(goCtx)

	store := ctx.KVStore(k.storeKey)
	timedoutInvocationStore := prefix.NewStore(store, types.KeyPrefix(types.TimedoutInvocationKey))

	pageRes, err := query.Paginate(timedoutInvocationStore, req.Pagination, func(key []byte, value []byte) error {
		var timedoutInvocation types.TimedoutInvocation
		if err := k.cdc.Unmarshal(value, &timedoutInvocation); err != nil {
			return err
		}

		timedoutInvocations = append(timedoutInvocations, timedoutInvocation)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllTimedoutInvocationResponse{TimedoutInvocation: timedoutInvocations, Pagination: pageRes}, nil
}

func (k Keeper) TimedoutInvocation(goCtx context.Context, req *types.QueryGetTimedoutInvocationRequest) (*types.QueryGetTimedoutInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	timedoutInvocation, found := k.GetTimedoutInvocation(ctx, req.Id)
	if !found {
		return nil, sdkerrors.ErrKeyNotFound
	}

	return &types.QueryGetTimedoutInvocationResponse{TimedoutInvocation: timedoutInvocation}, nil
}
