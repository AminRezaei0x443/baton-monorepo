package keeper

import (
	"context"

	"baton/x/splitter/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) CheckEndpoint(goCtx context.Context, msg *types.MsgCheckEndpoint) (*types.MsgCheckEndpointResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// This will send a request to the blockchain on the other end
	// of the "Base" channel. It will return true if and only if
	// that blockchain also has the channel "Compare".
	k.Keeper.RequestChannelProof(ctx, msg.Base, msg.BasePort, msg.Compare, msg.ComparePort)

	return &types.MsgCheckEndpointResponse{}, nil
}
