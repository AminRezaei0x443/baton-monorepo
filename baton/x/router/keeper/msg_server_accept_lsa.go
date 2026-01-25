package keeper

import (
	"context"
	"errors"

	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	mh "github.com/cosmos/ibc-go/v7/modules/core/multihop"
)

func (k msgServer) AcceptLsa(goCtx context.Context, msg *types.MsgAcceptLsa) (*types.MsgAcceptLsaResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get LSA value
	lsa_bytes, err := k.cdc.Marshal(msg.Lsa)
	if err != nil {
		return &types.MsgAcceptLsaResponse{}, err
	}

	// Validate lsa proof
	var mProof channeltypes.MsgMultihopProofs
	if err = k.cdc.Unmarshal(msg.ProofCommitment, &mProof); err != nil {
		return &types.MsgAcceptLsaResponse{}, err
	}

	connection, ok := k.connectionKeeper.GetConnection(ctx, msg.DstConnection)
	if !ok {
		return &types.MsgAcceptLsaResponse{}, errors.New("connection not found")
	}

	// When there is a channel, this chain will check the connection hops in the proof
	// against the connection hops for it's channel to the other chain. However, there
	// is no channel at this point. Therefore, all we can do is assume the connection hops
	// given in the proof are correct.
	connectionHops := msg.ConnectionHops

	client, ok := k.clientKeeper.GetClientState(ctx, connection.GetClientID())
	if !ok {
		return &types.MsgAcceptLsaResponse{}, errors.New("client not found")
	}
	consensusState, ok := k.clientKeeper.GetClientConsensusState(ctx, connection.GetClientID(), client.GetLatestHeight())
	if !ok {
		return &types.MsgAcceptLsaResponse{}, errors.New("consensus state not found")
	}

	key := types.FloodEntryKey(msg.Lsa.RouterEntry.GetChainId())

	err = mh.VerifyMultihopMembership(k.cdc, consensusState, connectionHops, &mProof, commitmenttypes.NewMerklePrefix([]byte(types.ModuleName)), string(key), lsa_bytes)
	if err != nil {
		return &types.MsgAcceptLsaResponse{}, err
	}

	// Commit to storage
	if err = k.SetFloodTableEntry(ctx, msg.Lsa); err != nil {
		return &types.MsgAcceptLsaResponse{}, err
	}

	return &types.MsgAcceptLsaResponse{}, nil
}
