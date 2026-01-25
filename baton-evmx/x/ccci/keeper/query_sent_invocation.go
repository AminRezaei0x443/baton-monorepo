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

func (k Keeper) SentInvocationAll(goCtx context.Context, req *types.QueryAllSentInvocationRequest) (*types.QueryAllSentInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	var sentInvocations []types.SentInvocation
	ctx := sdk.UnwrapSDKContext(goCtx)

	store := ctx.KVStore(k.storeKey)
	sentInvocationStore := prefix.NewStore(store, types.KeyPrefix(types.SentInvocationKey))

	pageRes, err := query.Paginate(sentInvocationStore, req.Pagination, func(key []byte, value []byte) error {
		var sentInvocation types.SentInvocation
		if err := k.cdc.Unmarshal(value, &sentInvocation); err != nil {
			return err
		}

		sentInvocations = append(sentInvocations, sentInvocation)
		return nil
	})

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllSentInvocationResponse{SentInvocation: sentInvocations, Pagination: pageRes}, nil
}

func (k Keeper) SentInvocation(goCtx context.Context, req *types.QueryGetSentInvocationRequest) (*types.QueryGetSentInvocationResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	sentInvocation, found := k.GetSentInvocation(ctx, req.Id)
	if !found {
		return nil, sdkerrors.ErrKeyNotFound
	}

	return &types.QueryGetSentInvocationResponse{SentInvocation: sentInvocation}, nil
}
