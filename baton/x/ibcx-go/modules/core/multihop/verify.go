package multihop

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	connectiontypes "github.com/cosmos/ibc-go/v7/modules/core/03-connection/types"
	"github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

// helper function to parse a client or connection id from a key path
func parseID(keyPath []string) (string, error) {
	if len(keyPath) < 2 {
		return "", fmt.Errorf(
			"invalid consensus proof key path length: %d",
			len(keyPath),
		)
	}
	parts := strings.Split(keyPath[1], "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("invalid consensus proof key path: %s", keyPath)
	}
	return parts[1], nil
}

// helper function to parse the client id from a consensus state key path
func parseClientIDFromKey(keyPath []string) (string, error) {
	return parseID(keyPath)
}

// Parse the connectionID from the connection proof key and return it.
func parseConnectionIDFromKey(keyPath []string) (string, error) {
	return parseID(keyPath)
}

// VerifyDelayPeriodPassed will ensure that at least delayTimePeriod amount of time and delayBlockPeriod number of blocks have passed
// since consensus state was submitted before allowing verification to continue.
func VerifyDelayPeriodPassed(
	ctx sdk.Context,
	store sdk.KVStore,
	proofHeight exported.Height,
	timeDelay uint64,
	expectedTimePerBlock uint64,
) error {
	// get time and block delays
	blockDelay := getBlockDelay(ctx, timeDelay, expectedTimePerBlock)
	return tmclient.VerifyDelayPeriodPassed(ctx, store, proofHeight, timeDelay, blockDelay)
}

// getBlockDelay calculates the block delay period from the time delay of the connection
// and the maximum expected time per block.
func getBlockDelay(ctx sdk.Context, timeDelay uint64, expectedTimePerBlock uint64) uint64 {
	// expectedTimePerBlock should never be zero, however if it is then return a 0 block delay for safety
	// as the expectedTimePerBlock parameter was not set.
	if expectedTimePerBlock == 0 {
		return 0
	}
	return uint64(math.Ceil(float64(timeDelay) / float64(expectedTimePerBlock)))
}

// VerifyMultihopMembership verifies a multihop proof. A nil value indicates a non-inclusion proof (proof of absence).
func VerifyMultihopMembership(
	cdc codec.BinaryCodec,
	consensusState exported.ConsensusState,
	connectionHops []string,
	proofs *channeltypes.MsgMultihopProofs,
	prefix exported.Prefix,
	key string,
	value []byte,
) error {

	if len(proofs.ConsensusProofs) != len(proofs.ConnectionProofs) {
		return fmt.Errorf("the number of connection (%d) and consensus (%d) proofs must be equal",
			len(proofs.ConnectionProofs), len(proofs.ConsensusProofs))
	}

	// verify connection states and ordering
	if err := VerifyConnectionStates(cdc, proofs.ConnectionProofs, connectionHops); err != nil {
		return err
	}

	// verify intermediate consensus and connection states from destination --> source
	if err := VerifyIntermediateStateProofs(cdc, consensusState, proofs.ConsensusProofs, proofs.ConnectionProofs); err != nil {
		return fmt.Errorf("failed to verify consensus state proof: %w", err)
	}

	// verify the keyproof on source chain's consensus state.
	return verifyKeyValueMembership(cdc, consensusState, proofs, prefix, key, value)
}

// VerifyMultihopNonMembership verifies a multihop proof. A nil value indicates a non-inclusion proof (proof of absence).
func VerifyMultihopNonMembership(
	cdc codec.BinaryCodec,
	consensusState exported.ConsensusState,
	connectionHops []string,
	proofs *channeltypes.MsgMultihopProofs,
	prefix exported.Prefix,
	key string,
) error {

	if len(proofs.ConsensusProofs) != len(proofs.ConnectionProofs) {
		return fmt.Errorf("the number of connection (%d) and consensus (%d) proofs must be equal",
			len(proofs.ConnectionProofs), len(proofs.ConsensusProofs))
	}

	// verify connection states and ordering
	if err := VerifyConnectionStates(cdc, proofs.ConnectionProofs, connectionHops); err != nil {
		return err
	}

	// verify intermediate consensus and connection states from destination --> source
	if err := VerifyIntermediateStateProofs(cdc, consensusState, proofs.ConsensusProofs, proofs.ConnectionProofs); err != nil {
		return fmt.Errorf("failed to verify consensus state proof: %w", err)
	}

	// verify the keyproof on source chain's consensus state.
	return verifyKeyNonMembership(cdc, consensusState, proofs, prefix, key)
}

// verifyConnectionStates verifies that the provided connections match the connectionHops field of the channel and are in OPEN state
func VerifyConnectionStates(
	cdc codec.BinaryCodec,
	connectionProofData []*channeltypes.MultihopProof,
	connectionHops []string,
) error {
	if len(connectionProofData) != len(connectionHops)-1 {
		return sdkerrors.Wrapf(connectiontypes.ErrInvalidLengthConnection,
			"connectionHops length (%d) must match the connectionProofData length (%d)",
			len(connectionHops)-1, len(connectionProofData))
	}

	// check all connections are in OPEN state and that the connection IDs match and are in the right order
	for i, connData := range connectionProofData {
		var connectionEnd connectiontypes.ConnectionEnd
		if err := cdc.Unmarshal(connData.Value, &connectionEnd); err != nil {
			return err
		}

		// Verify the rest of the connectionHops (first hop already verified)
		// 1. check the connectionHop values match the proofs and are in the same order.
		connectionID, err := parseConnectionIDFromKey(connData.PrefixedKey.KeyPath)
		if err != nil {
			return err
		}

		// parts := strings.Split(connData.PrefixedKey.GetKeyPath()[len(connData.PrefixedKey.KeyPath)-1], "/")
		if connectionID != connectionHops[i+1] {
			return sdkerrors.Wrapf(
				connectiontypes.ErrConnectionPath,
				"connectionHops (%s) does not match connection proof hop (%s) for hop %d",
				connectionHops[i+1], connectionID, i)
		}

		// 2. check that the connectionEnd's are in the OPEN state.
		if connectionEnd.GetState() != int32(connectiontypes.OPEN) {
			return sdkerrors.Wrapf(
				connectiontypes.ErrInvalidConnectionState,
				"connection state is not OPEN for connectionID=%s (got %s)",
				connectionEnd.Counterparty.ConnectionId,
				connectiontypes.State(connectionEnd.GetState()).String(),
			)
		}
	}
	return nil
}

// PartialVerifyConnectionStates verifies that the provided connections match the connectionHops field of the channel and are in OPEN state
func PartialVerifyConnectionStates(
	cdc codec.BinaryCodec,
	connectionProofData []*channeltypes.MultihopProof,
	connectionHops []string,
) error {
	if len(connectionProofData) > len(connectionHops)-1 {
		return sdkerrors.Wrapf(connectiontypes.ErrInvalidLengthConnection,
			"connectionHops length (%d) must match the connectionProofData length (%d)",
			len(connectionHops)-1, len(connectionProofData))
	}

	// check all connections are in OPEN state and that the connection IDs match and are in the right order
	for i, connData := range connectionProofData {
		var connectionEnd connectiontypes.ConnectionEnd
		if err := cdc.Unmarshal(connData.Value, &connectionEnd); err != nil {
			return err
		}

		// Verify the rest of the connectionHops (first hop already verified)
		// 1. check the connectionHop values match the proofs and are in the same order.
		connectionID, err := parseConnectionIDFromKey(connData.PrefixedKey.KeyPath)
		if err != nil {
			return err
		}

		// parts := strings.Split(connData.PrefixedKey.GetKeyPath()[len(connData.PrefixedKey.KeyPath)-1], "/")
		if connectionID != connectionHops[i+1] {
			return sdkerrors.Wrapf(
				connectiontypes.ErrConnectionPath,
				"connectionHops (%s) does not match connection proof hop (%s) for hop %d",
				connectionHops[i+1], connectionID, i)
		}

		// 2. check that the connectionEnd's are in the OPEN state.
		if connectionEnd.GetState() != int32(connectiontypes.OPEN) {
			return sdkerrors.Wrapf(
				connectiontypes.ErrInvalidConnectionState,
				"connection state is not OPEN for connectionID=%s (got %s)",
				connectionEnd.Counterparty.ConnectionId,
				connectiontypes.State(connectionEnd.GetState()).String(),
			)
		}
	}
	return nil
}

// VerifyIntermediateStateProofs verifies the intermediate consensus, connection, client states in the multi-hop proof.
func VerifyIntermediateStateProofs(
	cdc codec.BinaryCodec,
	consensusState exported.ConsensusState,
	consensusProofs []*channeltypes.MultihopProof,
	connectionProofs []*channeltypes.MultihopProof,
) error {

	var connectionEnd connectiontypes.ConnectionEnd
	for i := 0; i < len(consensusProofs); i++ {
		consensusProof := consensusProofs[i]
		connectionProof := connectionProofs[i]

		cs, ok := consensusState.(*tmclient.ConsensusState)
		if !ok {
			return fmt.Errorf("expected consensus state to be tendermint consensus state, got: %T", consensusState)
		}

		// the client id in the consensusState key path should match the clientID for the next connectionEnd
		expectedClientID, err := parseClientIDFromKey(consensusProof.PrefixedKey.KeyPath)
		if err != nil {
			return err
		}

		// prove consensus state
		var proof commitmenttypes.MerkleProof
		if err := cdc.Unmarshal(consensusProof.Proof, &proof); err != nil {
			return fmt.Errorf("failed to unmarshal consensus state proof: %w", err)
		}
		if err := proof.VerifyMembership(
			commitmenttypes.GetSDKSpecs(),
			cs.GetRoot(),
			*consensusProof.PrefixedKey,
			consensusProof.Value,
		); err != nil {
			return fmt.Errorf("failed to verify consensus proof: %w", err)
		}

		// prove connection state
		proof.Reset()
		if err := cdc.Unmarshal(connectionProof.Proof, &proof); err != nil {
			return fmt.Errorf("failed to unmarshal connection state proof: %w", err)
		}
		if err := proof.VerifyMembership(
			commitmenttypes.GetSDKSpecs(),
			cs.GetRoot(),
			*connectionProof.PrefixedKey,
			connectionProof.Value,
		); err != nil {
			return fmt.Errorf("failed to verify connection proof: %w", err)
		}

		// determine the next expected client id
		if err := cdc.Unmarshal(connectionProof.Value, &connectionEnd); err != nil {
			return fmt.Errorf("failed to unmarshal connection end: %w", err)
		}

		// verify consensus state client id matches next connectionEnd  clientID
		if connectionEnd.ClientId != expectedClientID {
			return fmt.Errorf("consensus state client id (%s) does not match expected client id (%s)",
				connectionEnd.ClientId,
				expectedClientID,
			)
		}

		// set the next consensus state
		if err := cdc.UnmarshalInterface(consensusProof.Value, &consensusState); err != nil {
			return fmt.Errorf("failed to unpack consesnsus state: %w", err)
		}
	}
	return nil
}

// verifyKeyValueMembership verifies a multihop membership proof including all intermediate state proofs.
func verifyKeyValueMembership(
	cdc codec.BinaryCodec,
	consensusStateI exported.ConsensusState,
	proofs *channeltypes.MsgMultihopProofs,
	prefix exported.Prefix,
	key string,
	value []byte,
) error {

	// no keyproof provided, nothing to verify
	if proofs.KeyProof == nil {
		return nil
	}

	prefixedKey, err := commitmenttypes.ApplyPrefix(prefix, commitmenttypes.NewMerklePath(key))
	if err != nil {
		return err
	}

	var keyProof commitmenttypes.MerkleProof
	if err := cdc.Unmarshal(proofs.KeyProof.Proof, &keyProof); err != nil {
		return fmt.Errorf("failed to unmarshal key proof: %w", err)
	}

	if len(proofs.ConsensusProofs) > 0 {
		index := uint32(len(proofs.ConsensusProofs)) - 1
		if err := cdc.UnmarshalInterface(proofs.ConsensusProofs[index].Value, &consensusStateI); err != nil {
			return fmt.Errorf("failed to unpack consensus state: %w", err)
		}
	}
	consensusState, ok := consensusStateI.(*tmclient.ConsensusState)
	if !ok {
		return fmt.Errorf("expected consensus state to be tendermint consensus state, got: %T", consensusStateI)
	}

	return keyProof.VerifyMembership(
		commitmenttypes.GetSDKSpecs(),
		consensusState.GetRoot(),
		prefixedKey,
		value,
	)
}

// verifyKeyNonMembership verifies a multihop non-membership proof including all intermediate state proofs.
func verifyKeyNonMembership(
	cdc codec.BinaryCodec,
	consensusStateI exported.ConsensusState,
	proofs *channeltypes.MsgMultihopProofs,
	prefix exported.Prefix,
	key string,
) error {
	// no keyproof provided, nothing to verify
	if proofs.KeyProof == nil {
		return nil
	}

	prefixedKey, err := commitmenttypes.ApplyPrefix(prefix, commitmenttypes.NewMerklePath(key))
	if err != nil {
		return err
	}

	var keyProof commitmenttypes.MerkleProof
	if err := cdc.Unmarshal(proofs.KeyProof.Proof, &keyProof); err != nil {
		return fmt.Errorf("failed to unmarshal key proof: %w", err)
	}

	if len(proofs.ConsensusProofs) > 0 {
		index := uint32(len(proofs.ConsensusProofs)) - 1
		if err := cdc.UnmarshalInterface(proofs.ConsensusProofs[index].Value, &consensusStateI); err != nil {
			return fmt.Errorf("failed to unpack consensus state: %w", err)
		}
	}
	consensusState, ok := consensusStateI.(*tmclient.ConsensusState)
	if !ok {
		return fmt.Errorf("expected consensus state to be tendermint consensus state, got: %T", consensusStateI)
	}

	return keyProof.VerifyNonMembership(
		commitmenttypes.GetSDKSpecs(),
		consensusState.GetRoot(),
		prefixedKey,
	)
}

// ParseVersion returns policy as an array of 2d arrays
// Ex. validators:1/fees:2000 -> [["validators", "1"], ["fees", "2000"]]
func ParseVersion(version string) []Policy {
	retval := make([]Policy, 0)

	// Split versions
	versions_split := strings.Split(strings.Trim(version, " "), "/")
	for _, v := range versions_split {
		version_metrics := strings.Split(strings.Trim(v, " "), ":")
		if len(version_metrics) > 1 {
			retval = append(retval, Policy{
				PolicyType: version_metrics[0],
				Metric:     version_metrics[1],
			})
		}
	}

	return retval
}

// Returns string interpretation of policies
func StringifyPolicies(policies []Policy) string {
	result := ""
	num_policies := len(policies)
	if num_policies == 0 {
		return ""
	}

	for i := 0; i < num_policies-1; i++ {
		result = fmt.Sprintf("%s%s:%s/", result, policies[i].PolicyType, policies[i].Metric)
	}
	result = fmt.Sprintf("%s%s:%s", result, policies[num_policies-1].PolicyType, policies[num_policies-1].Metric)

	return result
}

// ValidatePolicy is called to check whether or not the chains used to
// validate the packet being received adhear to the policy requirement
// given by the channel.
func ValidatePolicy(
	cdc codec.BinaryCodec,
	consensusState exported.ConsensusState,
	version string,
	mProof *types.MsgMultihopProofs,
	setCallback func(data interface{}),
	getCallback func(data interface{}) uint64,
	blockHeight uint64,
) error {
	// Validate that there are at least min_amount validators
	validateNumValidators := func(min_amount int) error {
		for _, policy_proof := range mProof.PolicyProofs {
			if policy_proof.PolicyType == VALIDATORS_POLICY {
				for conn_i, conn_hop_proof := range policy_proof.RepeatedProofs {
					// Iterate over every connection hop
					if min_amount > len(conn_hop_proof.Proofs) {
						return errors.New("not enough validators for proof validation")
					}

					cs, ok := consensusState.(*tmclient.ConsensusState)
					if !ok {
						return fmt.Errorf("expected consensus state to be tendermint consensus state, got: %T", consensusState)
					}

					for _, val_proof := range conn_hop_proof.Proofs {
						var proof commitmenttypes.MerkleProof
						if err := cdc.Unmarshal(val_proof.Proof, &proof); err != nil {
							return fmt.Errorf("failed to unmarshal validator proof proof: %w", err)
						}

						if err := proof.VerifyMembership(
							commitmenttypes.GetSDKSpecs(),
							cs.GetRoot(),
							*val_proof.PrefixedKey,
							val_proof.Value,
						); err != nil {
							return fmt.Errorf("failed to verify validator proof: %w", err)
						} else {
							// TODO: This is for testing purposes
							fmt.Printf("Successfully validated validator proof with key %s\n", val_proof.PrefixedKey.Pretty())
						}
					}

					// Get the corresponding consensus state
					if err := cdc.UnmarshalInterface(mProof.ConsensusProofs[conn_i].Value, &consensusState); err != nil {
						return fmt.Errorf("failed to unpack consesnsus state: %w", err)
					}
				}

				// There was no error when validating this proof. Update the next time we need to validate this proof
				setCallback(ValidatorCallback{
					BlockDelta: VALIDATORS_POLICY_BLK_TIMEOUT,
				})

				return nil
			}
		}

		// No proof was provided. Check if we need to validate the proof
		if blockHeight < getCallback(ValidatorCallback{}) {
			return nil
		}

		return errors.New("validator policy not found")
	}

	all_versions := ParseVersion(version)

	for _, v := range all_versions {
		switch v.PolicyType {
		case VALIDATORS_POLICY:
			// Make sure there are enough validators
			n, err := strconv.Atoi(v.Metric)
			if err != nil {
				return err
			}

			if n == 0 {
				// validator policy is empty, no need to check proofs.
				return nil
			}
			if err := validateNumValidators(n); err != nil {
				return err
			}
		}
	}

	// [COMMENT:AMIN] TODO: Add the relayer network policy here
	return nil
}
