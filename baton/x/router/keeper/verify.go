/* VERIFICATION LOGIC FOR CHAIN OF CONSENSUS STATES */

package keeper

import (
	"github.com/sdavidson1177/baton/x/router/types"
	"errors"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	ibcexported "github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
	ics23 "github.com/cosmos/ics23/go"
)

// GenerateMerkleKey: Generates the Merkle key required for a proof
func (k Keeper) GenerateMerkleKey(ctx sdk.Context, clientID string, path string) commitmenttypes.MerklePath {
	// find the right connection for the merkle path
	connections := k.connectionKeeper.GetAllConnections(ctx)
	var prefix ibcexported.Prefix
	for _, c := range connections {
		if c.ClientId == clientID {
			prefix = c.Counterparty.GetPrefix()
			break
		}
	}

	var err error

	keyMerklePath := commitmenttypes.NewMerklePath(path)
	keyMerklePath, err = commitmenttypes.ApplyPrefix(prefix, keyMerklePath)
	if err != nil {
		return commitmenttypes.MerklePath{}
	}

	return keyMerklePath
}

func (k Keeper) QueryConsensusProof(ctx sdk.Context, clientID string, height ibcexported.Height, proof_height ibcexported.Height) *channeltypes.MultihopProof {
	// Construct the request
	path := fmt.Sprintf("store/%s/key", ibcexported.StoreKey)

	/*
	 * The app hash for block N is stored in block N+1. Therefore if we want a proof
	 * for the app hash stored in block N, we need to query the proof at the previous
	 * height. For that reason, we query at height-1.
	 */
	req := abci.RequestQuery{
		Path:   path,
		Height: int64(proof_height.GetRevisionHeight()) - 1,
		Data:   host.FullConsensusStateKey(clientID, height),
		Prove:  true,
	}

	// Make the query
	response := k.CallQuery(&req)

	// Extract the commitment
	merkleProof, err := commitmenttypes.ConvertProofs(response.ProofOps)
	if err != nil {
		return nil
	}

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	proofBz, err := cdc.Marshal(&merkleProof)
	if err != nil {
		return nil
	}

	k.Logger(ctx).Info("VERIFY: no error when generating proof!\n")
	mp := k.GenerateMerkleKey(ctx, clientID, host.FullConsensusStatePath(clientID, height))

	return &channeltypes.MultihopProof{
		Proof:       proofBz,
		Value:       response.Value,
		PrefixedKey: &mp,
	}
}

// VerifyConsensusStateProof verifies that a given consensus state exists
func (k Keeper) VerifyConsensusStateProof(ctx sdk.Context, specs []*ics23.ProofSpec, cs *tmclient.ConsensusState, proof *channeltypes.MultihopProof) error {
	var merkleProof commitmenttypes.MerkleProof

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	err := cdc.Unmarshal(proof.Proof, &merkleProof)
	if err != nil {
		k.Logger(ctx).Info("VERIFY: cannot unmarshal proof!\n")
		return err
	}

	if err := merkleProof.VerifyMembership(specs, cs.GetRoot(), *proof.PrefixedKey, proof.Value); err != nil {
		k.Logger(ctx).Info("VERIFY: cannot verify membership! %s\n", err.Error())
		return err
	}

	k.Logger(ctx).Info("VERIFY: Proof verified!")

	return nil
}

// clientFromChainID: returns the client for given chain id
func (k Keeper) clientFromChainID(ctx sdk.Context, chain_id string) (*tmclient.ClientState, string, error) {
	connections := k.connectionKeeper.GetAllConnections(ctx)
	for _, c := range connections {
		client, found := k.clientKeeper.GetClientState(ctx, c.ClientId)
		if !found {
			continue
		}

		tm_client, ok := client.(*tmclient.ClientState)
		if !ok || tm_client.ChainId != chain_id {
			continue
		}

		return tm_client, c.ClientId, nil
	}

	return nil, "", errors.New("client not found")
}

// VerifyNeighbourConsensusState: Checks that the neighbouring consensus state is correct
func (k Keeper) VerifyNeighbourConsensusState(ctx sdk.Context, flood_msg *types.FloodMsg, port string, channel string,
	height ibcexported.Height, proof_height ibcexported.Height) (consensus_proof *channeltypes.MultihopProof, connection_proof *channeltypes.MultihopProof, e error) {
	// Get the client
	client, client_id, err := k.clientFromChainID(ctx, flood_msg.RouterEntry.ChainId)
	if err != nil {
		return nil, nil, err
	}

	mh_proof := k.QueryConsensusProof(ctx, client_id, height, proof_height)

	// Check that proof is not nil (nil indicates an error)
	if mh_proof == nil {
		return nil, nil, errors.New("could not generate proof")
	}

	// Append proof
	flood_msg.ProofSpecs = append(flood_msg.ProofSpecs, &types.ProofSpec{
		Spec: client.ProofSpecs,
	})

	flood_msg.Proofs.ConsensusProofs = append(flood_msg.Proofs.ConsensusProofs, mh_proof)
	flood_msg.Proofs.ConnectionProofs = append(flood_msg.Proofs.ConnectionProofs, &channeltypes.MultihopProof{}) // dummy

	consensus_height := &clienttypes.Height{
		RevisionNumber: proof_height.GetRevisionNumber(),
		RevisionHeight: proof_height.GetRevisionHeight(),
	}

	flood_msg.Heights = append(flood_msg.Heights, consensus_height)

	// Self consensus state at height N. Proof is for height N - 1. This is a sanity test, not required
	self_cs, err := k.clientKeeper.GetSelfConsensusState(ctx, *consensus_height)
	if err != nil {
		return nil, nil, err
	}

	cs, ok := self_cs.(*tmclient.ConsensusState)
	if !ok {
		return nil, nil, errors.New("not a tendermint client")
	}

	k.VerifyConsensusStateProof(ctx, client.ProofSpecs, cs, mh_proof)

	return nil, nil, nil
}

// VerifyIntermediateFloodProofs: Verifies the intermediate proofs for this flood message. Requires
// length of proof specs, connection proofs and consensus proofs to be the same.
func (k Keeper) VerifyIntermediateFloodProofs(ctx sdk.Context, flood_msg *types.FloodMsg, port string, channel string,
	orig_port string, orig_channel string, proof_height ibcexported.Height) error {
	proof_len := len(flood_msg.ProofSpecs)

	// Get consensus state from lightclient
	this_channel, found := k.channelKeeper.GetChannel(ctx, orig_port, orig_channel)
	if !found {
		return errors.New("channel not found")
	}

	this_connection, found := k.connectionKeeper.GetConnection(ctx, this_channel.ConnectionHops[0])
	if !found {
		return errors.New("connection not found")
	}

	fmt.Printf("VERIFY: Channels, connections and client height: %s, %s, %v-%v\n", orig_channel, this_channel.ConnectionHops[0],
		flood_msg.Heights[proof_len-1].GetRevisionNumber(), flood_msg.Heights[proof_len-1].GetRevisionHeight())

	exported_cs, found := k.clientKeeper.GetClientConsensusState(ctx, this_connection.ClientId, flood_msg.Heights[proof_len-1])
	if !found {
		return errors.New("client not found")
	}

	tm_cs, ok := exported_cs.(*tmclient.ConsensusState)
	if !ok {
		return errors.New("not a tendermint consensus state")
	}

	for i := proof_len - 1; i >= 0; i-- {
		err := k.VerifyConsensusStateProof(ctx, flood_msg.ProofSpecs[i].Spec, tm_cs, flood_msg.Proofs.ConsensusProofs[i])
		if err != nil {
			return err
		}

		cdc := codec.NewProtoCodec(k.InterfaceRegistry())

		ex_cs, err := clienttypes.UnmarshalConsensusState(cdc, flood_msg.Proofs.ConsensusProofs[i].Value)
		if err != nil {
			return err
		}

		tm_cs, ok = ex_cs.(*tmclient.ConsensusState)
		if !ok {
			return errors.New("not a tm consensus state")
		}
	}

	// Get the proof
	mh_proof := k.QueryConsensusProof(ctx, this_connection.ClientId, flood_msg.Heights[proof_len-1], proof_height)
	if mh_proof == nil {
		fmt.Printf("VERIFY: intermediate proof not completed\n")
	} else {
		fmt.Printf("VERIFY: intermediate proof completed!\n")
	}

	// Append proof
	// Short cut since proof specs are all the same
	flood_msg.ProofSpecs = append(flood_msg.ProofSpecs, flood_msg.ProofSpecs[0])

	flood_msg.Proofs.ConsensusProofs = append(flood_msg.Proofs.ConsensusProofs, mh_proof)
	flood_msg.Proofs.ConnectionProofs = append(flood_msg.Proofs.ConnectionProofs, &channeltypes.MultihopProof{}) // dummy

	consensus_height := &clienttypes.Height{
		RevisionNumber: proof_height.GetRevisionNumber(),
		RevisionHeight: proof_height.GetRevisionHeight(),
	}

	flood_msg.Heights = append(flood_msg.Heights, consensus_height)
	return nil
}

// VerifyFloodProof: Verifies the multihop proof for the given flood message
func (k Keeper) VerifyFloodProof(ctx sdk.Context, flood_msg *types.FloodMsg, port string, channel string,
	orig_port string, orig_channel string, height ibcexported.Height, proof_height ibcexported.Height) error {
	if flood_msg.Proofs == nil {
		flood_msg.Proofs = &channeltypes.MsgMultihopProofs{}
	}

	// First, check intermediate proofs. If the flood message was sent from A -> B -> C -> D, we need to verify
	// chain of multihop proofs from A to C. Since this chain is D, we must create the proof from C to D.

	if len(flood_msg.GetProofSpecs()) != len(flood_msg.Proofs.ConnectionProofs) ||
		len(flood_msg.Proofs.ConnectionProofs) != len(flood_msg.Proofs.ConsensusProofs) ||
		len(flood_msg.Proofs.ConsensusProofs) != len(flood_msg.Heights) {
		return errors.New("chain of consensus proofs, connection proofs and proof specs are not the same length")
	}

	if len(flood_msg.GetProofSpecs()) > 0 {
		k.Logger(ctx).Info(fmt.Sprintf("VERIFY: Trying intermediate proofs for chain %s!\n", flood_msg.RouterEntry.ChainId))
		fmt.Printf("VERIFY: heights %v\n", flood_msg.Heights)
		if err := k.VerifyIntermediateFloodProofs(ctx, flood_msg, port, channel, orig_port, orig_channel, proof_height); err != nil {
			k.Logger(ctx).Info(fmt.Sprintf("VERIFY: proof error: %s\n", err.Error()))
			return err
		} else {
			k.Logger(ctx).Info("VERIFY: Correctly chained proofs!\n")
		}
	} else {
		k.Logger(ctx).Info(fmt.Sprintf("VERIFY: Foregoing intermediate proofs for chain %s!\n", flood_msg.RouterEntry.ChainId))

		// If this flood message is for a neighbour of this chain, skip verifying intermediate
		// proofs. Only check that the consensus state is valid.
		for _, chain_id := range flood_msg.NeighbourChainIds {
			if ctx.ChainID() == chain_id {
				k.Logger(ctx).Info(fmt.Sprintf("VERIFY: Trying neighbour proofs for chain %s!\n", flood_msg.RouterEntry.ChainId))
				// Only do check if receiving on original link
				this_channel, found := k.channelKeeper.GetChannel(ctx, orig_port, orig_channel)
				if !found {
					k.Logger(ctx).Info(fmt.Sprintf("VERIFY: cannot found %s-%s\n", orig_port, orig_channel))
					continue
				}

				this_connection, found := k.connectionKeeper.GetConnection(ctx, this_channel.ConnectionHops[0])
				if !found {
					k.Logger(ctx).Info(fmt.Sprintf("VERIFY: cannot found %s\n", this_channel.ConnectionHops[0]))
					continue
				}

				this_client, found := k.clientKeeper.GetClientState(ctx, this_connection.ClientId)
				if !found {
					k.Logger(ctx).Info(fmt.Sprintf("VERIFY: cannot find %s\n", this_connection.ClientId))
					continue
				}

				tm_client, ok := this_client.(*tmclient.ClientState)
				if !ok || tm_client.ChainId != flood_msg.RouterEntry.ChainId {
					k.Logger(ctx).Info("VERIFY: problem getting the client ID!!\n")
					if ok {
						k.Logger(ctx).Info(fmt.Sprintf("VERIFY: chain id mismatch %v | %v\n", tm_client.ChainId, flood_msg.RouterEntry.ChainId))
					}
					continue
				}

				_, _, err := k.VerifyNeighbourConsensusState(ctx, flood_msg, port, channel, height, proof_height)
				return err
			}
		}
	}
	return nil
}
