package cosmos

import (
	"context"
	"fmt"

	"github.com/avast/retry-go/v4"

	"go.uber.org/zap"

	"github.com/cosmos/cosmos-sdk/codec"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	"github.com/cosmos/ibc-go/v7/modules/core/03-connection/types"
	commitmenttypes "github.com/cosmos/ibc-go/v7/modules/core/23-commitment/types"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	"github.com/cosmos/ibc-go/v7/modules/core/multihop"
)

const (
	// Policies have a window of time during which they do not need
	// to be revalidated. It takes time for mulithop proofs to be constructed.
	// Even if the policy does not need to be revalidated, allow some buffer to
	// revalidate anyways (as you do not want validation to fail if the window closes).
	// This buffer is multiplied by the number of hops along the path.
	POLICY_VALIDATION_BUFFER = 5
)

var _ multihop.Endpoint = (*endpoint)(nil)

type endpoint struct {
	provider     *CosmosProvider
	clientID     string
	connectionID string
	counterparty *endpoint
}

func (e *endpoint) ChainID() string {
	return e.provider.ChainId()
}

func (e *endpoint) Codec() codec.BinaryCodec {
	return e.provider.Cdc.Marshaler
}

func (e *endpoint) ClientID() string {
	return e.clientID
}

func (e *endpoint) GetClientState() exported.ClientState {
	ctx := context.Background()
	height, err := e.provider.QueryLatestHeight(ctx)
	if err != nil {
		panic(err)
	}
	clientState, err := e.provider.QueryClientState(ctx, int64(height), e.clientID)
	if err != nil {
		panic(err)
	}
	return clientState
}

// Returns the latest consensus height of the client as well as
// the height at which it is queried.
func (e *endpoint) GetConsensusHeight() (exported.Height, int64) {
	ctx := context.Background()
	height, err := e.provider.QueryLatestHeight(ctx)
	if err != nil {
		panic(err)
	}
	clientState, err := e.provider.QueryClientState(ctx, int64(height), e.clientID)
	if err != nil {
		panic(err)
	}
	return clientState.GetLatestHeight(), height
}

func (e *endpoint) GetLatestHeight() int64 {
	h, _ := e.provider.QueryLatestHeight(context.Background())
	return h
}

func (e *endpoint) WaitForNBlocks(n int64) error {
	return e.provider.WaitForNBlocks(context.Background(), n)
}

func (e *endpoint) QueryValidators() ([]string, error) {
	return e.provider.QueryValidators(context.Background())
}

func (e *endpoint) QueryValidator(addr string) (stakingtypes.Validator, error) {
	return e.provider.QueryValidator(context.Background(), addr)
}

func (e *endpoint) QueryID() (string, error) {
	return e.provider.QueryID(context.Background())
}

func (e *endpoint) QueryNextPolicyValidation(policy_type string, connection_hops []string) (uint64, error) {
	return e.provider.QueryNextPolicyValidation(context.Background(), policy_type, connection_hops)
}

// TODO: this is redundant, should be removed
func (e *endpoint) GetKeyValueProofHeight() exported.Height {
	h, _ := e.GetConsensusHeight()
	return h
}

func (e *endpoint) GetConsensusState(height exported.Height) (exported.ConsensusState, error) {
	ctx := context.Background()
	chainHeight, err := e.provider.QueryLatestHeight(ctx)
	if err != nil {
		return nil, err
	}
	consensusStateResponse, err := e.provider.QueryClientConsensusState(ctx, chainHeight, e.clientID, height)
	if err != nil {
		e.provider.log.Error("Failed to query consensus state",
			zap.String("chain_id", e.ChainID()),
			zap.Int64("chain_height", chainHeight),
			zap.String("client_id", e.ClientID()),
			zap.String("client_height", height.String()),
			zap.Error(err))
		return nil, err
	}
	return clienttypes.UnpackConsensusState(consensusStateResponse.ConsensusState)
}

func (e *endpoint) ConnectionID() string {
	return e.connectionID
}

func (e *endpoint) GetConnection() (*types.ConnectionEnd, error) {
	ctx := context.Background()
	height, err := e.provider.QueryLatestHeight(ctx)
	if err != nil {
		return nil, err
	}
	connectionResponse, err := e.provider.QueryConnection(ctx, height, e.connectionID)
	if err != nil {
		return nil, err
	}
	return connectionResponse.Connection, nil
}

func (e *endpoint) QueryProofAtHeight(key []byte, chainHeight int64, module string) ([]byte, clienttypes.Height, error) {
	ctx := context.Background()
	_, proof, proofHeight, err := e.provider.QueryTendermintProof(ctx, chainHeight, key, module)
	return proof, proofHeight, err
}

func (e *endpoint) GetMerklePath(path string, prefix_str string) (commitmenttypes.MerklePath, error) {
	var prefix exported.Prefix
	if prefix_str == "" {
		ctx := context.Background()
		height, err := e.provider.QueryLatestHeight(ctx)
		if err != nil {
			return commitmenttypes.MerklePath{}, err
		}
		connection, err := e.provider.QueryConnection(ctx, height, e.connectionID)
		if err != nil {
			return commitmenttypes.MerklePath{}, err
		}
		prefix = connection.Connection.Counterparty.GetPrefix()
	} else {
		prefix = commitmenttypes.NewMerklePrefix([]byte(prefix_str))
	}
	return commitmenttypes.ApplyPrefix(prefix, commitmenttypes.NewMerklePath(path))
}

// Returns height of endpoint B at which the client
// was updated. Also returns the height being tracked
func (e *endpoint) UpdateClient(to_height int64) (int64, clienttypes.Height, error) {
	// COMMENT[AMIN]: We could prevent irrelevant updates here
	ctx := context.Background()
	srcEndpoint := e.counterparty
	srcProvider := srcEndpoint.provider
	dstEndpoint := e
	dstProvider := e.provider

	srch := to_height
	if to_height < 1 {
		s, err := srcProvider.QueryLatestHeight(ctx)
		if err != nil {
			return 0, clienttypes.Height{}, err
		}
		srch = s
	}

	srcHeader, err := srcProvider.QueryIBCHeader(ctx, srch)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	dsth, err := dstProvider.QueryLatestHeight(ctx)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	dstClientState, err := dstProvider.QueryClientState(ctx, dsth, dstEndpoint.clientID)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	dstTrustedHeader, err := srcProvider.QueryIBCHeader(ctx,
		int64(dstClientState.GetLatestHeight().GetRevisionHeight())+1)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	updateHeader, err := srcProvider.MsgUpdateClientHeader(srcHeader,
		dstClientState.GetLatestHeight().(clienttypes.Height), dstTrustedHeader)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	msg, err := dstProvider.MsgUpdateClient(dstEndpoint.clientID, updateHeader)
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	response, success, err := dstProvider.SendMessage(ctx, msg, "")
	if err != nil {
		return 0, clienttypes.Height{}, err
	}
	if response.Code != 0 {
		return 0, clienttypes.Height{}, fmt.Errorf("client update failed with code %d", response.Code)
	}
	if !success {
		return 0, clienttypes.Height{}, fmt.Errorf("client update execution failed")
	}
	newConsensusHeight := clienttypes.NewHeight(dstClientState.GetLatestHeight().GetRevisionNumber(), uint64(srch))
	var qh int64
	if err := retry.Do(func() error {
		ch, q_height := e.GetConsensusHeight()
		qh = q_height
		if !newConsensusHeight.EQ(ch) {
			return fmt.Errorf("client %s on %s still at %s", e.clientID, e.ChainID(), ch)
		}
		return nil
	}, retry.Context(ctx), rtyAtt, rtyDel, rtyErr); err != nil {
		return 0, clienttypes.Height{}, fmt.Errorf("client %s on %s not updated to %s", e.clientID, e.ChainID(), newConsensusHeight)
	}
	fmt.Printf("Updated client on %s tracking %s's height %d-%d at self height %d\n", dstEndpoint.ChainID(), srcEndpoint.ChainID(), newConsensusHeight.RevisionNumber, newConsensusHeight.RevisionHeight, qh)
	return qh, newConsensusHeight, nil
}

func (e *endpoint) Counterparty() multihop.Endpoint {
	return e.counterparty
}

func (e *endpoint) UpdatedAt(client_id string, consensus_height uint64) (uint64, error) {
	return e.provider.QueryUpdatedAt(context.Background(), client_id, consensus_height)
}

func (cc *CosmosProvider) newEndpoint(clientID, connectionID string) multihop.Endpoint {
	return &endpoint{
		provider:     cc,
		clientID:     clientID,
		connectionID: connectionID,
	}
}
