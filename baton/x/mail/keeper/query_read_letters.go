package keeper

import (
	"context"

	"baton/x/mail/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ReadLetters(goCtx context.Context, req *types.QueryReadLettersRequest) (*types.QueryReadLettersResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	ib := k.GetInbox(ctx)

	return &types.QueryReadLettersResponse{
		Inbox: &ib,
	}, nil
}
