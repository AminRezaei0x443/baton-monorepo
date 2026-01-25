package multihop

import (
	"fmt"

	sdkerrors "cosmossdk.io/errors"
	sdktypes "github.com/cosmos/cosmos-sdk/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"github.com/cosmos/cosmos-sdk/codec"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	connectiontypes "github.com/cosmos/ibc-go/v7/modules/core/03-connection/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

// Endpoint represents a Cosmos chain endpoint for queries.
// Endpoint is stateless from caller's perspective.
type Endpoint interface {
	ChainID() string
	Codec() codec.BinaryCodec
	ClientID() string
	// Get counterparty chain's height for its key/value proof query.
	GetKeyValueProofHeight() exported.Height
	// Get counterparty chain's consensus state height stored on this chain.
	GetConsensusHeight() (exported.Height, int64)
	GetConsensusState(height exported.Height) (exported.ConsensusState, error)
	ConnectionID() string
	GetConnection() (*connectiontypes.ConnectionEnd, error)
	// Returns the proof of the `key`` at `height` within the ibc module store.
	QueryProofAtHeight(key []byte, height int64, module string) ([]byte, clienttypes.Height, error)
	GetMerklePath(path string, prefix_str string) (commitmenttypes.MerklePath, error)
	// UpdateClient updates the clientState of counterparty chain's header
	UpdateClient(to_height int64) (int64, clienttypes.Height, error)
	Counterparty() Endpoint
	GetLatestHeight() int64
	WaitForNBlocks(int64) error
	UpdatedAt(client_id string, consensus_height uint64) (uint64, error)

	// For Policies
	QueryValidators() ([]string, error)
	QueryID() (string, error)
	QueryValidator(addr string) (stakingtypes.Validator, error)
	QueryNextPolicyValidation(policy_type string, connection_hops []string) (uint64, error)
}

func EndpointToString(endpoint Endpoint) string {
	kvHeight := endpoint.GetKeyValueProofHeight()
	consHeight, _ := endpoint.GetConsensusHeight()
	return fmt.Sprintf("{\"chain_id\": %q, \"client_id\": %q, \"connection_id\": %q, \"kv_proof_height\": %q, \"consensus_height\": %q}",
		endpoint.ChainID(), endpoint.ClientID(), endpoint.ConnectionID(), kvHeight, consHeight)
}

// Path contains two endpoints of chains that have a direct IBC connection, ie. a single-hop IBC path.
type Path struct {
	EndpointA Endpoint
	EndpointB Endpoint
}

func (p Path) String() string {
	return fmt.Sprintf("[%s, %s]", EndpointToString(p.EndpointA), EndpointToString(p.EndpointB))
}

// ChanPath represents a multihop channel path that spans 2 or more single-hop `Path`s.
type ChanPath struct {
	Paths        []*Path
	counterparty *ChanPath
}

// NewChanPath creates a new multi-hop ChanPath from a list of single-hop Paths.
func NewChanPath(paths []*Path) ChanPath {
	if len(paths) < 2 {
		panic(fmt.Sprintf("multihop channel path expects at least 2 single-hop paths, but got %d", len(paths)))
	}
	return ChanPath{
		Paths: paths,
	}
}

func (p ChanPath) Counterparty() *ChanPath {
	if p.counterparty != nil {
		return p.counterparty
	}
	p.counterparty = &ChanPath{
		counterparty: &p,
	}
	p.counterparty.Paths = make([]*Path, len(p.Paths))
	for i, hop := range p.Paths {
		reversedSinglePath := Path{EndpointA: hop.EndpointB, EndpointB: hop.EndpointA}
		p.counterparty.Paths[len(p.Paths)-i-1] = &reversedSinglePath
	}

	return p.counterparty
}

// UpdateClient updates the clientState{AB, BC, .. YZ} so chainA's consensusState is propogated to chainZ.
func (p ChanPath) UpdateClient() error {
	for _, path := range p.Paths {

		if _, _, err := path.EndpointB.UpdateClient(0); err != nil {
			return err
		}
	}
	return nil
}

// GetConnectionHops returns the connection hops for the multihop channel.
func (p ChanPath) GetConnectionHops() []string {
	hops := make([]string, len(p.Paths))
	for i, path := range p.Paths {
		hops[i] = path.EndpointA.ConnectionID()
	}
	return hops
}

// GenerateProof generates a proof for the given key on the the source chain, which is to be verified on the dest
// chain. If trunc_multi_at is > 0, will start the multi-hop proof "trunc_multi_at" hops in. Will not be able to complete
// the key/value proof if this is anything other than zero.
func (p ChanPath) GenerateProof(
	key []byte,
	val []byte,
	doVerify bool,
	module string,
	channel_version string,
	update_heights []uint64,
	trunc_multi_at int,
	include_key_proof bool,
) (result *channeltypes.MsgMultihopProofs, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = nil
			err = sdkerrors.Wrapf(channeltypes.ErrMultihopProofGeneration, "%v", r)
		}
	}()

	result = &channeltypes.MsgMultihopProofs{}
	result.PolicyProofs = make([]*channeltypes.PolicyProof, 0)

	// generate proof for key on source chain
	chainB := p.Source().Counterparty()
	keyProofHeight := chainB.GetKeyValueProofHeight()
	ch, _ := chainB.GetConsensusHeight()
	consStateAB := getTmConsensusState(chainB, ch)

	if include_key_proof {
		// Single hop will not have any update heights
		if len(update_heights) != 0 {
			keyProofHeight = clienttypes.Height{
				RevisionNumber: keyProofHeight.GetRevisionNumber(),
				RevisionHeight: update_heights[0],
			}
		}

		result.KeyProof = queryProof(p.Source(), key, val, keyProofHeight, consStateAB.GetRoot(), doVerify, module)
	}

	proofGenFuncs := []proofGenFunc{
		genConsensusStateProof,
		genConnProof,
	}

	proofGenAuxData := []interface{}{
		nil,
		nil,
	}

	// Based on the channel version, we may need to generate additional policy proofs
	fmt.Printf("Channel Version: %s\n", channel_version)
	if found, _ := isRequestingPolicyType(channel_version, VALIDATORS_POLICY); found {
		proofGenFuncs = append(proofGenFuncs, genValProof)
		proofGenAuxData = append(proofGenAuxData, VALIDATORS_POLICY)
	}

	if found, _ := isRequestingPolicyType(channel_version, BATON_ID_POLICY); found {
		proofGenFuncs = append(proofGenFuncs, genBatonIDProof)
		proofGenAuxData = append(proofGenAuxData, BATON_ID_POLICY)
	}

	linkedPathProofs, err := p.GenerateIntermediateStateProofs(proofGenFuncs, proofGenAuxData, update_heights, trunc_multi_at)
	if err != nil {
		return nil, err
	}
	if len(linkedPathProofs) < len(proofGenFuncs) {
		return nil, sdkerrors.Wrapf(
			channeltypes.ErrMultihopProofGeneration,
			"expected >= %d linked path proofs for consensus, connections, and client states but got %d",
			len(proofGenFuncs), len(linkedPathProofs),
		)
	}

	lpMap := func(proofs [][]*channeltypes.MultihopProof, index int) (res []*channeltypes.MultihopProof) {
		for _, p := range proofs {
			res = append(res, p[index])
		}
		return res
	}

	result.ConsensusProofs = lpMap(linkedPathProofs[0], 0)
	result.ConnectionProofs = lpMap(linkedPathProofs[1], 0)
	if len(linkedPathProofs) > 2 {
		for i, linked_proof := range linkedPathProofs[2:] {
			result.PolicyProofs = append(result.PolicyProofs, &channeltypes.PolicyProof{
				PolicyType:     proofGenAuxData[i+2].(string),
				RepeatedProofs: make([]*channeltypes.RepeatedMultihopProofs, len(linked_proof)),
			})
			ppi := len(result.PolicyProofs) - 1
			_ = ppi

			for j, hop_proofs := range linked_proof {
				result.PolicyProofs[ppi].RepeatedProofs[j] = new(channeltypes.RepeatedMultihopProofs)
				result.PolicyProofs[ppi].RepeatedProofs[j].Proofs = hop_proofs
			}
		}
	}

	return result, nil
}

// The Source chain
func (p ChanPath) Source() Endpoint {
	return p.Paths[0].EndpointA
}

// GenerateIntermediateStateProofs generates lists of connection, consensus, and client state proofs from the source to dest chains.
func (p ChanPath) GenerateIntermediateStateProofs(
	proofGenFuncs []proofGenFunc,
	proofGenAuxData []interface{},
	update_heights []uint64,
	trunc_multi_at int,
) (result [][][]*channeltypes.MultihopProof, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = nil
			err = sdkerrors.Wrapf(channeltypes.ErrMultihopProofGeneration, "%v", r)
		}
	}()
	if len(proofGenFuncs) < len(proofGenAuxData) {
		panic("not enough auxiliary data provided for proof gen functions")
	}

	// initialize a 2-d slice of proofs, where 1st dim is the proof gen funcs, and 2nd dim is the path iter count
	//result [proof func type] [Proof hop] [Proofs for that hop]
	result = make([][][]*channeltypes.MultihopProof, len(proofGenFuncs))

	// iterate over all but last single-hop path
	iterCount := len(p.Paths) - 1
	for i := 0; i < iterCount; i++ {
		// Given 3 chains connected by 2 paths:
		// A -(path)-> B -(nextPath)-> C
		// , We need to generate proofs for chain A's key paths. The proof is verified with B's consensus state on C.
		// ie. proof to verify A's state on C.
		// The loop starts with the source chain as A, and ends with the dest chain as chain C.
		// NOTE: chain {A,B,C} are relatively referenced to the current iteration, not to be confused with the chainID
		// or endpointA/B.
		if update_heights[i] == 0 {
			// We are done with creating the intermediate state proofs.
			continue
		}

		chainB, chainC := p.Paths[i].EndpointB, p.Paths[i+1].EndpointB
		heightAB, _ := chainB.GetConsensusHeight()
		heightBC, _ := chainC.GetConsensusHeight()
		cachedHeightAB := clienttypes.Height{RevisionNumber: heightAB.GetRevisionNumber(), RevisionHeight: update_heights[i]}
		cachedHeightBC := clienttypes.Height{RevisionNumber: heightBC.GetRevisionNumber(), RevisionHeight: update_heights[i+1]}
		consStateBC := getTmConsensusState(chainC, cachedHeightBC)

		for j, proofGenFunc := range proofGenFuncs {
			// Validators policy
			v, ok := proofGenAuxData[j].(string)
			if ok && v == VALIDATORS_POLICY {
				validators, err := chainB.QueryValidators()
				if err != nil {
					panic(err.Error())
				}

				val_proofs := make([]*channeltypes.MultihopProof, len(validators))

				for k, val := range validators {
					proof := proofGenFunc(chainB, cachedHeightAB, cachedHeightBC, consStateBC.GetRoot(), val)
					val_proofs[k] = proof
				}
				result[j] = append([][]*channeltypes.MultihopProof{val_proofs}, result[j]...)
				continue
			} else if ok && v == BATON_ID_POLICY {
				// Add proof for self proclaimed chain ID

				// This is an empty branch. We may need to add policy specific code here in the future.
				// For now, use the default proof generations
			}

			proof := proofGenFunc(chainB, cachedHeightAB, cachedHeightBC, consStateBC.GetRoot(), nil)
			result[j] = append([][]*channeltypes.MultihopProof{{proof}}, result[j]...)
		}

		fmt.Printf("Proof generated!\n")
	}

	return result, nil
}

func HopLockKeyFromChainIDs(chain_a string, chain_b string) string {
	first, second := chain_a, chain_b
	if second < first {
		first, second = chain_b, chain_a
	}
	return fmt.Sprintf("%s/%s", first, second)
}

func HopLockChainKeyFromChainIDs(chain_a string, chain_b string, dst_chain string) string {
	return fmt.Sprintf("%s/%s", HopLockKeyFromChainIDs(chain_a, chain_b), dst_chain)
}

func (pth *Path) HopLockKey() string {
	first, second := pth.EndpointA.ChainID(), pth.EndpointB.ChainID()
	if second < first {
		first, second = pth.EndpointB.ChainID(), pth.EndpointA.ChainID()
	}
	return fmt.Sprintf("%s/%s", first, second)
}

func (pth *Path) HopLockChainKey() string {
	return fmt.Sprintf("%s/%s", pth.HopLockKey(), pth.EndpointB.ChainID())
}

func (p ChanPath) String() string {
	output := "["
	for i, path := range p.Paths {
		if i > 0 {
			output += ", "
		}
		output += path.String()
	}
	return output + "]"
}

type proofGenFunc func(Endpoint, exported.Height, exported.Height, exported.Root, interface{}) *channeltypes.MultihopProof

// Generate a proof for A's consensusState stored on B using B's consensusState root stored on C.
func genConsensusStateProof(
	chainB Endpoint,
	heightAB, heightBC exported.Height,
	consStateBCRoot exported.Root,
	aux_data interface{},
) *channeltypes.MultihopProof {
	chainAID := chainB.Counterparty().ChainID()
	consStateAB, err := chainB.GetConsensusState(heightAB)
	panicIfErr(err, "chain [%s]'s consensus state on chain '%s' at height %s not found due to: %v",
		chainAID, chainB.ChainID(), heightAB, err,
	)
	bzConsStateAB, err := chainB.Codec().MarshalInterface(consStateAB)
	panicIfErr(err, "fail to marshal consensus state of chain '%s' on chain '%s' at height %s due to: %v",
		chainAID, chainB.ChainID(), heightAB, err,
	)
	return queryProof(
		chainB,
		host.FullConsensusStateKey(chainB.ClientID(), heightAB),
		bzConsStateAB,
		heightBC,
		consStateBCRoot,
		true,
		"ibc",
	)
}

// Generate a proof for the connEnd denoting A stored on B using B's consensusState root stored on C.
func genConnProof(
	chainB Endpoint,
	heightAB, heightBC exported.Height,
	consStateBCRoot exported.Root,
	aux_data interface{},
) *channeltypes.MultihopProof {
	connAB, err := chainB.GetConnection()
	panicIfErr(err, "fail to get connection '%s' on chain '%s' due to: %v",
		chainB.ConnectionID(), chainB.ChainID(), err,
	)
	bzConnAB, err := chainB.Codec().Marshal(connAB)
	panicIfErr(err, "fail to marshal connection '%s' on chain '%s' due to: %v",
		chainB.ConnectionID(), chainB.ChainID(), err,
	)

	return queryProof(chainB, host.ConnectionKey(chainB.ConnectionID()), bzConnAB, heightBC, consStateBCRoot, true, "ibc")
}

// Generate a proof for a validator on chain B.
func genValProof(
	chainB Endpoint,
	heightAB, heightBC exported.Height,
	consStateBCRoot exported.Root,
	aux_data interface{},
) *channeltypes.MultihopProof {
	addr, ok := aux_data.(string)
	if !ok {
		panic("not given a validator address for validator proof")
	}

	val, err := chainB.QueryValidator(addr)
	panicIfErr(err, "fail to get validator '%s' on chain '%s' due to: %v",
		addr, chainB.ChainID(), err,
	)
	bzConnAB, err := chainB.Codec().Marshal(&val)
	panicIfErr(err, "fail to marshal validator '%s' on chain '%s' due to: %v",
		addr, chainB.ChainID(), err,
	)

	val_addr, _ := sdktypes.ValAddressFromBech32(addr)
	return queryProof(chainB, stakingtypes.GetValidatorKey(val_addr), bzConnAB, heightBC, consStateBCRoot, true, "staking")
}

// Generate a proof for a validator on chain B.
func genBatonIDProof(
	chainB Endpoint,
	heightAB, heightBC exported.Height,
	consStateBCRoot exported.Root,
	aux_data interface{},
) *channeltypes.MultihopProof {
	val, err := chainB.QueryID()
	panicIfErr(err, "fail to get baton id")

	return queryProof(chainB, host.KeyBatonChainID(), []byte(val), heightBC, consStateBCRoot, true, "baton")
}

// queryProof queries the key-value pair or absence proof stored on A and optionally ensures the proof
// can be verified by A's consensus state root stored on B at heightAB. where A--B is connected by a
// single ibc connection.
//
// if doVerify is false, skip verification.
// If value is nil, do non-membership verification.
// If heightAB is nil, use the latest height of B's client state.
// consStateABRoot must be non-empty. It should be the root of the consensus state of clientAB at heightAB.
//
// Panic if proof generation or verification fails.
func queryProof(
	chainA Endpoint,
	key, value []byte,
	heightAB exported.Height,
	consStateABRoot exported.Root,
	doVerify bool,
	module string,
) *channeltypes.MultihopProof {
	// provide context for error thrown
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprintf("fail to generate proof on chain '%s' for key [%s] at height %s: %v",
				chainA.ChainID(), key, heightAB, r,
			))
		}
	}()

	if len(key) == 0 {
		panic("key must be non-empty")
	}

	chainB := chainA.Counterparty()
	// set optional params if not passed in
	if heightAB == nil {
		heightAB, _ = chainB.GetConsensusHeight()
	}
	if consStateABRoot == nil || consStateABRoot.Empty() {
		panic("consensus state root must be non-empty")
	}

	keyMerklePath, err := chainB.GetMerklePath(string(key), module)
	panicIfErr(err, "fail to create merkle path [%s]: %v", key, err)

	bzProof, _, err := chainA.QueryProofAtHeight(key, int64(heightAB.GetRevisionHeight()), module)
	panicIfErr(err, "proof query error: %v", err)

	// only verify ke/value if value is not nil
	if doVerify {
		var proof commitmenttypes.MerkleProof
		err = chainA.Codec().Unmarshal(bzProof, &proof)
		panicIfErr(err, "fail to unmarshal chain [%s]'s proof on chain [%s] due to: %v",
			chainA.ChainID(), chainB.ChainID(), err,
		)

		if len(value) > 0 {
			// ensure key-value pair can be verified by consStateBC
			// fmt.Printf("Testing Value %v\nMerkle Path %v\n", hex.EncodeToString(value), keyMerklePath.KeyPath)
			// fmt.Printf("Proof Length: %v\n", proof)
			// fmt.Printf("Verify consensus root: %X\n", consStateABRoot.GetHash())
			err = proof.VerifyMembership(
				commitmenttypes.GetSDKSpecs(), consStateABRoot,
				keyMerklePath, value,
			)
			panicIfErr(err, "verify membership failed: %v", err)
		} else {
			err = proof.VerifyNonMembership(
				commitmenttypes.GetSDKSpecs(), consStateABRoot,
				keyMerklePath,
			)
			panicIfErr(err, "verify non-membership failed: %v", err)
		}
	}

	return &channeltypes.MultihopProof{
		Proof:       bzProof,
		Value:       value,
		PrefixedKey: &keyMerklePath,
	}
}

func getTmConsensusState(end Endpoint, height exported.Height) *tmclient.ConsensusState {
	consState, err := end.GetConsensusState(height)
	panicIfErr(err, "fail to get consensus state of chain '%s' at height %s due to: %v",
		end.ChainID(), height, err,
	)
	tmConsState, ok := consState.(*tmclient.ConsensusState)
	if !ok {
		panic(fmt.Sprintf("expected consensus state to be tendermint consensus state, got: %T", consState))
	}
	return tmConsState
}

func panicIfErr(err error, format string, args ...interface{}) {
	if err != nil {
		panic(fmt.Sprintf(format, args...))
	}
}
