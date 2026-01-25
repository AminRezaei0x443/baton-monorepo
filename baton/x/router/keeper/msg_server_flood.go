package keeper

import (
	"context"
	"errors"
	"fmt"

	"github.com/sdavidson1177/baton/x/router/types"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

func (k msgServer) GenerateFloodMsg(ctx sdk.Context) (*types.FloodMsg, error) {
	var flood_msg *types.FloodMsg
	var router_entry types.RouterEntry

	// Find all neighbours
	channel_list, err := k.Keeper.GetChannelList(ctx)
	if err != nil {
		return &types.FloodMsg{}, err
	}

	fmt.Printf("CROUTER: Channel list %v\n", channel_list)

	// HEIGHT
	router_entry.Height = &clienttypes.Height{
		RevisionHeight: uint64(ctx.BlockHeight()),
		RevisionNumber: clienttypes.ParseChainID(ctx.ChainID()),
	}

	fmt.Printf("CROUTER: Trying height %v\n", router_entry.Height)

	// CONSENSUS STATE
	cons_state, err := k.clientKeeper.GetSelfConsensusState(ctx, *router_entry.Height)
	if err != nil {
		fmt.Printf("CROUTER: Err 1\n")
		return &types.FloodMsg{}, err
	}

	fmt.Printf("CROUTER: after 1\n")

	tm_cons_state, ok := cons_state.(*tmclient.ConsensusState)
	if !ok {
		fmt.Printf("CROUTER: Err 2\n")
		return &types.FloodMsg{}, errors.New("not a tendermint consensus state")
	}

	fmt.Printf("CROUTER: after 2\n")

	cdc := codec.NewProtoCodec(k.Keeper.InterfaceRegistry())
	router_entry.ConsensusState, err = cdc.Marshal(tm_cons_state)
	if err != nil {
		fmt.Printf("CROUTER: Err 3\n")
		return &types.FloodMsg{}, err
	}

	fmt.Printf("CROUTER: after 3\n")

	// CHAIN ID
	router_entry.ChainId = ctx.ChainID()

	// POLICIES
	// TODO: add policies

	// Populate flood message
	flood_msg = &types.FloodMsg{
		RouterEntry:       &router_entry,
		NeighbourChainIds: make([]string, 0),
	}

	// Set neighbours
	for _, c := range channel_list.Channels {
		fmt.Printf("CROUTER: loop %v\n", c)
		if !c.Active {
			// Channel is inactive. Ignore
			continue
		}

		n_chan, found := k.channelKeeper.GetChannel(ctx, c.Port, c.ChannelId)
		if !found || len(n_chan.ConnectionHops) != 1 {
			// Neighbour not found
			continue
		}

		n_conn, found := k.connectionKeeper.GetConnection(ctx, n_chan.ConnectionHops[0])
		if !found {
			// Cannot find connection
			continue
		}

		n_client, found := k.clientKeeper.GetClientState(ctx, n_conn.ClientId)
		if !found {
			// Client not found
			continue
		}

		tm_client, ok := n_client.(*tmclient.ClientState)
		if !ok {
			continue
		}

		// Append chain ID if it is not already accounted for
		id_present := false
		for _, id := range flood_msg.NeighbourChainIds {
			if id == tm_client.ChainId {
				id_present = true
				break
			}
		}

		if !id_present {
			flood_msg.NeighbourChainIds = append(flood_msg.NeighbourChainIds, tm_client.ChainId)
		}
	}

	fmt.Printf("CROUTER: after loop\n")
	return flood_msg, nil
}

// Flood: Floods adverisement about this blockchain
func (k msgServer) Flood(goCtx context.Context, msg *types.MsgFlood) (*types.MsgFloodResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	flood_msg, err := k.GenerateFloodMsg(ctx)
	if err != nil {
		return &types.MsgFloodResponse{}, err
	}

	// Add to our routing table
	if err = k.Keeper.UpdateFloodTable(ctx, flood_msg); err != nil {
		fmt.Printf("CROUTER: Err 4\n")
		return &types.MsgFloodResponse{}, fmt.Errorf("cannot update routing table")
	}

	fmt.Printf("CROUTER: Sending message %v\n", flood_msg.String())

	// flood
	k.Keeper.FloodMsg(ctx, "", flood_msg)

	return &types.MsgFloodResponse{}, nil
}
