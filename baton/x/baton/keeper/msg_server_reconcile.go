package keeper

import (
	"context"
	"errors"
	"fmt"

	"baton/x/baton/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	mh "github.com/cosmos/ibc-go/v7/modules/core/multihop"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

// VerifyPartialProof verifies a multihop proof up to a particular hop. This will return an error only if
// the multihop hop proof could not be verified up to the expected connection hop. Upon success, will return
// the app root hash of the blockchain at the end of the last connection hop. Also returns the index of where
// this final blockchain appears in the channel hops. Ex. For channel across A-B-C-D, B has index 1.
func (k msgServer) VerifyPartialProof(ctx sdk.Context, consensusState exported.ConsensusState, connectionHops []string,
	proofs *channeltypes.MsgMultihopProofs, cmp_height int64) ([]byte, int, error) {
	// verify connection states and ordering
	if err := mh.PartialVerifyConnectionStates(k.cdc, proofs.ConnectionProofs, connectionHops); err != nil {
		return nil, -1, err
	}

	// verify
	if err := mh.VerifyIntermediateStateProofs(k.cdc, consensusState, proofs.ConsensusProofs, proofs.ConnectionProofs); err != nil {
		return nil, -1, err
	}

	if len(proofs.PolicyProofs) > 0 {
		fmt.Printf("Policy proof type %v\n", proofs.PolicyProofs[0].PolicyType)
	}

	// Check the consensus state of the chain being reconciled
	var cmp_consensus exported.ConsensusState

	if len(proofs.ConsensusProofs) == 0 {
		fmt.Printf("Reconcile: zero consensus proofs\n")

		// The immediate neighbour of the source chain
		connection_end, found := k.connectionKeeper.GetConnection(ctx, connectionHops[0])
		if !found {
			return nil, -1, errors.New("cannot find connection")
		}

		client, found := k.clientKeeper.GetClientState(ctx, connection_end.GetClientID())
		if !found {
			return nil, -1, errors.New("cannot find client state")
		}

		fmt.Printf("Searching for consensus height %v\n", clienttypes.NewHeight(
			client.GetLatestHeight().GetRevisionNumber(),
			uint64(cmp_height),
		))

		cmp_consensus, found = k.clientKeeper.GetClientConsensusState(ctx, connection_end.GetClientID(), clienttypes.NewHeight(
			client.GetLatestHeight().GetRevisionNumber(),
			uint64(cmp_height),
		))

		if !found {
			return nil, -1, errors.New("cannot find consensus state")
		}
	} else {
		fmt.Printf("Reconcile: multiple consensus proofs\n")

		if err := k.cdc.UnmarshalInterface(proofs.ConsensusProofs[len(proofs.ConsensusProofs)-1].Value, &cmp_consensus); err != nil {
			return nil, -1, errors.New("could not unmarshal consensus state")
		}
	}

	tmCs := cmp_consensus.(*tmclient.ConsensusState)
	return tmCs.GetRoot().GetHash(), len(proofs.ConsensusProofs) + 1, nil
}

func (k msgServer) Reconcile(goCtx context.Context, msg *types.MsgReconcile) (*types.MsgReconcileResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get proofs
	var mProof1 channeltypes.MsgMultihopProofs
	if err := k.cdc.Unmarshal(msg.ProofCommitment1, &mProof1); err != nil {
		return &types.MsgReconcileResponse{}, err
	}

	var mProof2 channeltypes.MsgMultihopProofs
	if err := k.cdc.Unmarshal(msg.ProofCommitment2, &mProof2); err != nil {
		return &types.MsgReconcileResponse{}, err
	}

	// We need to store and compare the root hash of both blockchains
	var root_hash_1, root_hash_2 []byte
	var index_1, index_2 int

	// Get base channel
	channel1, found := k.channelKeeper.GetChannel(ctx, msg.Port, msg.Channel1)
	if !found {
		return &types.MsgReconcileResponse{}, errors.New("channel not found")
	}
	_ = channel1

	connection1, found := k.connectionKeeper.GetConnection(ctx, channel1.ConnectionHops[0])
	if !found {
		return &types.MsgReconcileResponse{}, errors.New("connection not found")
	}

	client1, ok := k.clientKeeper.GetClientState(ctx, connection1.GetClientID())
	if !ok {
		return &types.MsgReconcileResponse{}, errors.New("client not found")
	}

	consensusState1, ok := k.clientKeeper.GetClientConsensusState(ctx, connection1.GetClientID(), client1.GetLatestHeight())
	if !ok {
		return &types.MsgReconcileResponse{}, errors.New("consensus state not found")
	}

	root_hash_1, index_1, err := k.VerifyPartialProof(ctx, consensusState1, channel1.GetConnectionHops(), &mProof1, msg.GetComparisonHeight())
	if err != nil {
		return &types.MsgReconcileResponse{}, err
	}

	// Get comparison channel
	channel2, found := k.channelKeeper.GetChannel(ctx, msg.Port, msg.Channel2)
	if !found {
		return &types.MsgReconcileResponse{}, errors.New("channel not found")
	}
	_ = channel1

	connection2, found := k.connectionKeeper.GetConnection(ctx, channel2.ConnectionHops[0])
	if !found {
		return &types.MsgReconcileResponse{}, errors.New("connection not found")
	}

	client2, ok := k.clientKeeper.GetClientState(ctx, connection2.GetClientID())
	if !ok {
		return &types.MsgReconcileResponse{}, errors.New("client not found")
	}

	consensusState2, ok := k.clientKeeper.GetClientConsensusState(ctx, connection1.GetClientID(), client2.GetLatestHeight())
	if !ok {
		return &types.MsgReconcileResponse{}, errors.New("consensus state not found")
	}

	root_hash_2, index_2, err = k.VerifyPartialProof(ctx, consensusState2, channel2.GetConnectionHops(), &mProof2, msg.GetComparisonHeight())
	if err != nil {
		return &types.MsgReconcileResponse{}, err
	}

	// Compare hashes
	hash_len := len(root_hash_1)
	if hash_len != len(root_hash_2) {
		fmt.Printf("Reconcile: hashes are not same length\n")
	} else {
		i := 0
		for ; i < hash_len; i++ {
			if root_hash_2[i] != root_hash_1[i] {
				fmt.Printf("Reconcile: hashes are not the same\n")
				break
			}
		}

		if i == hash_len {
			// Intermediate blockchains are the same. Update mapping
			fmt.Printf("Reconcile: hashes match %x - %x!\n", root_hash_1, root_hash_2)

			base_mapping, err := k.GetChannelMapping(ctx, msg.Channel1, msg.Port)
			if err != nil {
				// Cannot find base channel for comparison
				return &types.MsgReconcileResponse{}, errors.New("base channel not found for comparison")
			}

			var mapping types.ChainMapping
			mapping, err = k.GetChannelMapping(ctx, msg.Channel2, msg.Port)
			if err != nil {
				// Need to create the mapping
				mapping.ID = msg.Channel2
				mapping.ChainIDs = make([]string, len(channel2.ConnectionHops)+1)
				mapping.Policy = channel2.GetVersion()

				// Both channels necessarily have the same source chain
				mapping.ChainIDs[0] = base_mapping.GetChainIDs()[0]
			}

			mapping.ChainIDs[index_2] = base_mapping.GetChainIDs()[index_1]

			k.SetChannelMapping(ctx, msg.Channel2, msg.Port, &mapping)
		}
	}

	return &types.MsgReconcileResponse{}, err
}
