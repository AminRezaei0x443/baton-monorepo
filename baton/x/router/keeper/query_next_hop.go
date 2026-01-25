package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	tmtypes "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NextHop: Returns the connection id that represents the next hop towards a destination chain
func (k Keeper) NextHop(goCtx context.Context, req *types.QueryNextHopRequest) (*types.QueryNextHopResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	if req.GetDstChain() == ctx.ChainID() {
		// Already at that chain
		return &types.QueryNextHopResponse{
			ConnectionId: "",
			ChainId:      ctx.ChainID(),
		}, nil
	}

	vm, err := k.GetRoutingEntry(ctx, req.GetDstChain())
	if err != nil {
		return &types.QueryNextHopResponse{}, err
	}

	// Find the right connection
	connections := k.connectionKeeper.GetAllConnections(ctx)
	for _, connection := range connections {
		client, found := k.clientKeeper.GetClientState(ctx, connection.ClientId)
		if !found {
			continue
		}

		tm_client, ok := client.(*tmtypes.ClientState)
		if !ok {
			continue
		}

		if tm_client.ChainId == vm.NextHop {
			return &types.QueryNextHopResponse{
				ConnectionId: connection.Id,
				ChainId:      tm_client.ChainId,
			}, nil
		}
	}

	return &types.QueryNextHopResponse{}, nil
}
