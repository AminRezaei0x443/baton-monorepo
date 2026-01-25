package keeper

import (
	"context"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) SubmitPath(goCtx context.Context, msg *types.MsgSubmitPath) (*types.MsgSubmitPathResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get the current shortest distance to the destination chain
	dist, err := k.GetPathDistanceTable(ctx, msg.GetDestination())
	if err != nil {
		return &types.MsgSubmitPathResponse{Created: false}, err
	}

	// Check distance of given path is less than best one so far
	if dist.Value != "" && len(msg.GetHops()) >= int(dist.GetHops()) {
		return &types.MsgSubmitPathResponse{
			Created: false,
		}, nil
	}
	dist.Value = msg.GetDestination()

	hops_dest := append(msg.GetHops(), msg.GetDestination())
	_ = hops_dest

	in := func(a string, b []string) bool {
		for _, c := range b {
			if a == c {
				return true
			}
		}

		return false
	}
	_ = in

	// Check the chains
	actual_hops := make([]types.FloodMsg, 0)
	for _, hop := range msg.GetHops() {
		v, err := k.GetFloodTableEntry(ctx, hop)
		if err != nil {
			return nil, err
		}
		actual_hops = append(actual_hops, v)
	}

	for i, actual_hop := range actual_hops {
		if !in(hops_dest[i+1], actual_hop.GetNeighbourChainIds()) {
			// invalid path
			return &types.MsgSubmitPathResponse{
				Created: false,
			}, nil
		}
	}

	// Found a new shortest path
	dist.Hops = int32(len(msg.GetHops()))
	if err = k.SetPathDistanceEntry(ctx, &dist); err != nil {
		return &types.MsgSubmitPathResponse{
			Created: false,
		}, nil
	}

	if err = k.SetRoutingEntry(ctx, &types.VertexMin{
		Value:   msg.GetDestination(),
		NextHop: hops_dest[0],
	}); err != nil {
		return &types.MsgSubmitPathResponse{
			Created: false,
		}, nil
	}

	return &types.MsgSubmitPathResponse{Created: true}, nil
}
