package keeper

import (
	"fmt"
	"math"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	ibcexported "github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

func (k Keeper) QueryChannelProof(ctx sdk.Context, port string, channel string, height int64) *channeltypes.MultihopProof {
	// Construct the request
	path := fmt.Sprintf("store/%s/key", ibcexported.StoreKey)

	/*
	 * The app hash for block N is stored in block N+1. Therefore if we want a proof
	 * for the app hash stored in block N, we need to query the proof at the previous
	 * height. For that reason, we query at height-1.
	 */
	req := abci.RequestQuery{
		Path:   path,
		Height: height - 1,
		Data:   host.ChannelKey(port, channel),
		Prove:  true,
	}

	// Make the query
	response := k.CallQuery(&req)

	// Extract the commitment
	merkleProof, err := commitmenttypes.ConvertProofs(response.ProofOps)
	if err != nil {
		fmt.Printf("SPLITTER: cannot convert proof ops\n")
		return nil
	}

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	proofBz, err := cdc.Marshal(&merkleProof)
	if err != nil {
		fmt.Printf("SPLITTER: cannot marshal merkle proof\n")
		return nil
	}

	this_channel, found := k.channelKeeper.GetChannel(ctx, port, channel)
	if !found {
		fmt.Printf("SPLITTER: cannot find channel\n")
		return nil
	}

	this_connection, found := k.connectionKeeper.GetConnection(ctx, this_channel.ConnectionHops[0])
	if !found {
		fmt.Printf("SPLITTER: cannot find connection\n")
		return nil
	}

	path = host.ChannelPath(port, channel)
	prefix := this_connection.Counterparty.GetPrefix()
	keyMerklePath, err := commitmenttypes.ApplyPrefix(prefix, commitmenttypes.NewMerklePath(path))
	if err != nil {
		fmt.Printf("SPLITTER: cannot create merkle path\n")
		return nil
	}

	fmt.Printf("SPLITTER: no error when generating proof!\n")

	fmt.Printf("SPLITTER: Proof value and length: %d - %x\n", len(response.GetValue()), response.GetValue())

	return &channeltypes.MultihopProof{
		Proof:       proofBz,
		Value:       response.GetValue(),
		PrefixedKey: &keyMerklePath,
	}
}

// VerifyChannelProof verifies that a given channel endpoint exists on the destination chain
func (k Keeper) VerifyChannelProof(ctx sdk.Context, this_port string, this_channel string,
	port string, channel string, proof *channeltypes.MultihopProof, proofHeight int64) error {
	var merkleProof commitmenttypes.MerkleProof

	err := merkleProof.Unmarshal(proof.Proof)
	if err != nil {
		fmt.Printf("SPLITTER: cannot unmarshal merkle proof\n")
		return err
	}

	// Get the consensus state that was stored to the channel's store
	fmt.Printf("SPLITTER: Getting consensus state from: %s - %s: Height %d\n", this_port, this_channel, uint64(proofHeight))
	store := ctx.KVStore(k.channelKeeper.GetStoreKey())
	cs_bytes := store.Get(host.ChannelEndConsensusKey(this_port, this_channel, uint64(proofHeight)))
	var cs tmclient.ConsensusState
	err = cs.Unmarshal(cs_bytes)
	if err != nil {
		fmt.Printf("SPLITTER: cannot unmarshal consensus state\n")
		return err
	}

	fmt.Printf("SPLITTER: Got consensus state %v\n", cs)

	c, found := k.channelKeeper.GetChannel(ctx, this_port, this_channel)
	if !found {
		fmt.Printf("SPLITTER: cannot find channel %s and port %s\n", this_channel, this_port)
		return fmt.Errorf("cannot find channel")
	}

	connection, found := k.connectionKeeper.GetConnection(ctx, c.ConnectionHops[0])
	if !found {
		fmt.Printf("SPLITTER: connection not found\n")
	}

	client_exp, found := k.connectionKeeper.GetClientState(ctx, connection.GetClientID())
	if !found {
		fmt.Printf("SPLITTER: client not found\n")
	}

	// var client tmclient.ClientState
	client, ok := client_exp.(*tmclient.ClientState)
	if !ok {
		fmt.Printf("SPLITTER: cannot unmarshal client state\n")
	}

	path := commitmenttypes.NewMerklePath(host.ChannelPath(port, channel))
	prefix := connection.Counterparty.GetPrefix()
	merklePath, err := commitmenttypes.ApplyPrefix(prefix, path)
	if err != nil {
		fmt.Printf("SPLITTER: cannot construct merkle path\n")
	}

	fmt.Printf("SPLITTER: Got merkle path: %s\n", merklePath.String())

	if err := merkleProof.VerifyMembership(client.ProofSpecs, cs.GetRoot(), merklePath, proof.Value); err != nil {
		fmt.Printf("SPLITTER: cannot verify membership: %s\n", err.Error())
		return err
	}

	fmt.Printf("SPLITTER: Proof verified!\n")

	return nil
}

// GetSplitterThreshold returns the amount of equivalent packets that must be received on multiple disjoint
// paths.
func (k Keeper) GetSplitterThreshold(num_channels int64) int64 {
	// cannot divide by zero
	if k.splitter_ratio_den == 0 {
		return 1
	}

	return int64(math.Ceil(float64(num_channels) * (float64(k.splitter_ratio_num) / float64(k.splitter_ratio_den))))
}
