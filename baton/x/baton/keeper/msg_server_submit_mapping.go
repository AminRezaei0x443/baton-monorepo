package keeper

import (
	"context"
	"errors"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) SubmitMapping(goCtx context.Context, msg *types.MsgSubmitMapping) (*types.MsgSubmitMappingResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	if msg.GetChainIds() == nil || len(msg.GetChainIds()) == 0 {
		return &types.MsgSubmitMappingResponse{}, errors.New("no given chain ids")
	}
	num_chains := len(msg.GetChainIds())

	version, err := k.Keeper.getVersionOfChannel(ctx, msg.GetChannel(), msg.GetPort())
	if err != nil {
		return nil, err
	}

	mapping := types.ChainMapping{
		Policy:   version,
		ChainIDs: msg.GetChainIds(),
		ID:       msg.Channel,
	}

	// Find the index to insert at
	k.SetChannelMapping(ctx, msg.GetChannel(), msg.GetPort(), &mapping)

	// Keep track of all available chains
	available_chains, err := k.GetAvailableChains(ctx)
	if err != nil {
		available_chains = types.ChainList{
			ChainIDs: make([]string, 0),
		}
	}

	contains := false
	for _, c := range available_chains.ChainIDs {
		if c == msg.GetChainIds()[num_chains-1] {
			contains = true
			break
		}
	}

	if !contains {
		available_chains.ChainIDs = append(available_chains.ChainIDs, msg.GetChainIds()[num_chains-1])
		k.SetAvailableChains(ctx, &available_chains)
	}

	return &types.MsgSubmitMappingResponse{}, nil
}
