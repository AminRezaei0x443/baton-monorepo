package processor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/cosmos/relayer/v2/relayer/config"
	"sync"
	"time"

	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	chantypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	mh "github.com/cosmos/ibc-go/v7/modules/core/multihop"
	"github.com/cosmos/relayer/v2/relayer/provider"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// messageProcessor is used for concurrent IBC message assembly and sending
type messageProcessor struct {
	log     *zap.Logger
	metrics *PrometheusMetrics

	memo string

	msgUpdateClient           provider.RelayerMessage
	clientUpdateThresholdTime time.Duration

	pktMsgs       []packetMessageToTrack
	connMsgs      []connectionMessageToTrack
	chanMsgs      []channelMessageToTrack
	clientICQMsgs []clientICQMessageToTrack
}

// trackMessage stores the message tracker in the correct slice and index based on the type.
func (mp *messageProcessor) trackMessage(tracker messageToTrack, proof_height exported.Height, i int) {
	switch t := tracker.(type) {
	case packetMessageToTrack:
		t.proof_height = proof_height
		mp.pktMsgs[i] = t
	case channelMessageToTrack:
		mp.chanMsgs[i] = t
	case connectionMessageToTrack:
		mp.connMsgs[i] = t
	case clientICQMessageToTrack:
		mp.clientICQMsgs[i] = t
	}
}

// trackers returns all of the msg trackers for the current set of messages to be sent.
func (mp *messageProcessor) trackers() (trackers []messageToTrack) {
	for _, t := range mp.pktMsgs {
		trackers = append(trackers, t)
	}
	for _, t := range mp.chanMsgs {
		trackers = append(trackers, t)
	}
	for _, t := range mp.connMsgs {
		trackers = append(trackers, t)
	}
	for _, t := range mp.clientICQMsgs {
		trackers = append(trackers, t)
	}
	return trackers
}

func newMessageProcessor(
	log *zap.Logger,
	metrics *PrometheusMetrics,
	memo string,
	clientUpdateThresholdTime time.Duration,
) *messageProcessor {
	return &messageProcessor{
		log:                       log,
		metrics:                   metrics,
		memo:                      memo,
		clientUpdateThresholdTime: clientUpdateThresholdTime,
	}
}

// processMessages is the entrypoint for the message processor.
// it will assemble and send any pending messages.
func (mp *messageProcessor) processMessages(
	ctx context.Context,
	messages pathEndMessages,
	src, dst *pathEndRuntime,
	hops []*pathEndRuntime,
	b2b_hops []*pathEndRuntime,
) error {
	allHops := append([]*pathEndRuntime{src}, b2b_hops...)
	allHops = append(allHops, dst)
	num_b2b_hops := len(allHops)
	multihop := num_b2b_hops > 2

	// COMMENT[AMIN]: Here we'd just need to change the logic for multi-hop packets
	// We check if relayer is booted in cooperative mode, if yes, we only care about chain-of-interest
	coop, coi := config.CheckCooperative()
	if coop && multihop {
		mp.log.Info("Cooperative Mode", zap.String("chain-of-interest", coi))
		newMessageList := make([]packetIBCMessage, 0)
		for _, msg := range messages.packetMessages {
			simpleHops := make([]string, num_b2b_hops)
			for i, h := range allHops {
				simpleHops[i] = fmt.Sprintf("%s/%s/%s", h.info.ChainID, h.info.ConnectionID, h.info.ClientID)
			}
			if dst.info.ChainID == coi {
				// destination is of interest
				mp.log.Info("LETS SLEEP A LITTLE BIT")
				time.Sleep(time.Second * 15)
				newMessageList = append(newMessageList, msg)
				mp.log.Info("MULTI-HOP PACKET [RR<<]", zap.Object("packet", msg), zap.Strings(
					"Hops",
					simpleHops,
				))
			} else if src.info.ChainID == coi {
				// src is of interest
				// all we need to do is notify
				mp.log.Info("MULTI-HOP PACKET", zap.Object("packet", msg), zap.Strings(
					"Hops",
					simpleHops,
				))
			}
		}
		messages.packetMessages = newMessageList
	}

	var needsClientUpdate bool
	for i := 0; i < num_b2b_hops; i += 2 {
		if i == len(allHops)-1 {
			break
		}
		var err error
		needsClientUpdate, err = mp.shouldUpdateClientNow(ctx, allHops[i], allHops[i+1])
		if err != nil {
			return err
		}
		if needsClientUpdate {
			break
		}
	}

	// TODO: this is unnecessary: we only care about updates last hop -> dst
	for i := 0; i < num_b2b_hops; i += 2 {
		if i == len(allHops)-1 {
			break
		}

		if err := mp.assembleMsgUpdateClient(ctx, allHops[i], allHops[i+1]); err != nil {
			return err
		}
	}

	mp.assembleMessages(ctx, messages, src, dst, hops)

	if len(messages.packetMessages) > 0 {
		mp.log.Info("Assembled packet messages",
			zap.String("src_chain_id", src.info.ChainID),
			zap.String("dst_chain_id", dst.info.ChainID),
			zap.Bool("requires_update", needsClientUpdate),
		)
	}

	return mp.trackAndSendMessages(ctx, src, dst, needsClientUpdate, multihop)
}

// shouldUpdateClientNow determines if an update client message should be sent
// even if there are no messages to be sent now. It will not be attempted if
// there has not been enough blocks since the last client update attempt.
// Otherwise, it will be attempted if either 2/3 of the trusting period
// or the configured client update threshold duration has passed.
func (mp *messageProcessor) shouldUpdateClientNow(ctx context.Context, src, dst *pathEndRuntime) (bool, error) {
	var consensusHeightTime time.Time
	if dst.clientState.ConsensusTime.IsZero() {
		h, err := src.chainProvider.QueryIBCHeader(ctx, int64(dst.clientState.ConsensusHeight.RevisionHeight))
		if err != nil {
			return false, fmt.Errorf("failed to get header height: %w", err)
		}
		consensusHeightTime = time.Unix(0, int64(h.ConsensusState().GetTimestamp()))
	} else {
		consensusHeightTime = dst.clientState.ConsensusTime
	}

	clientUpdateThresholdMs := mp.clientUpdateThresholdTime.Milliseconds()

	dst.lastClientUpdateHeightMu.Lock()
	enoughBlocksPassed := (dst.latestBlock.Height - blocksToRetrySendAfter) > dst.lastClientUpdateHeight
	dst.lastClientUpdateHeightMu.Unlock()

	twoThirdsTrustingPeriodMs := float64(dst.clientState.TrustingPeriod.Milliseconds()) * 2 / 3
	timeSinceLastClientUpdateMs := float64(time.Since(consensusHeightTime).Milliseconds())

	pastTwoThirdsTrustingPeriod := dst.clientState.TrustingPeriod > 0 &&
		timeSinceLastClientUpdateMs > twoThirdsTrustingPeriodMs

	pastConfiguredClientUpdateThreshold := clientUpdateThresholdMs > 0 &&
		time.Since(consensusHeightTime).Milliseconds() > clientUpdateThresholdMs

	shouldUpdateClientNow := enoughBlocksPassed && (pastTwoThirdsTrustingPeriod || pastConfiguredClientUpdateThreshold)

	if shouldUpdateClientNow {
		mp.log.Info("Client update threshold condition met",
			zap.String("chain_id", dst.info.ChainID),
			zap.String("client_id", dst.info.ClientID),
			zap.Int64("trusting_period", dst.clientState.TrustingPeriod.Milliseconds()),
			zap.Int64("time_since_client_update", time.Since(consensusHeightTime).Milliseconds()),
			zap.Int64("client_threshold_time", mp.clientUpdateThresholdTime.Milliseconds()),
		)
	}

	return shouldUpdateClientNow, nil
}

func pathEndRuntimesToConnectionHops(src *pathEndRuntime, hops []*pathEndRuntime) []string {
	connectionHops := []string{src.info.ConnectionID}
	for _, hop := range hops {
		connectionHops = append(connectionHops, hop.info.ConnectionID)
	}
	return connectionHops
}

// assembleMessages will assemble all messages in parallel. This typically involves proof queries for each.
func (mp *messageProcessor) assembleMessages(ctx context.Context, messages pathEndMessages, src, dst *pathEndRuntime,
	hops []*pathEndRuntime,
) {
	var wg sync.WaitGroup

	mp.connMsgs = make([]connectionMessageToTrack, len(messages.connectionMessages))
	for i, msg := range messages.connectionMessages {
		wg.Add(1)
		go mp.assembleMessage(ctx, msg, src, dst, nil, i, &wg)
	}

	mp.chanMsgs = make([]channelMessageToTrack, len(messages.channelMessages))
	for i, msg := range messages.channelMessages {
		wg.Add(1)
		go mp.assembleMessage(ctx, msg, src, dst, pathEndRuntimesToConnectionHops(src, hops), i, &wg)
	}

	mp.clientICQMsgs = make([]clientICQMessageToTrack, len(messages.clientICQMessages))
	for i, msg := range messages.clientICQMessages {
		wg.Add(1)
		go mp.assembleMessage(ctx, msg, src, dst, nil, i, &wg)
	}

	mp.pktMsgs = make([]packetMessageToTrack, len(messages.packetMessages))
	for i, msg := range messages.packetMessages {
		wg.Add(1)
		go mp.assembleMessage(ctx, msg, src, dst, pathEndRuntimesToConnectionHops(src, hops), i, &wg)
	}

	wg.Wait()
}

// assembledCount will return the number of assembled messages.
// This must be called after assembleMessages has completed.
func (mp *messageProcessor) assembledCount() int {
	count := 0
	for _, m := range mp.trackers() {
		if m.assembledMsg() != nil {
			count++
		}
	}

	return count
}

// assembleMessage will assemble a specific message based on it's type.
func (mp *messageProcessor) assembleMessage(
	ctx context.Context,
	msg ibcMessage,
	src, dst *pathEndRuntime,
	connectionHops []string,
	i int,
	wg *sync.WaitGroup,
) {
	assembled, proof_height, err := msg.assemble(ctx, src, dst, connectionHops)
	mp.trackMessage(msg.tracker(assembled), proof_height, i)
	wg.Done()
	if err != nil {
		dst.log.Error(fmt.Sprintf("Error assembling %s message", msg.msgType()),
			zap.Object("msg", msg),
			zap.Error(err),
		)
		return
	}
	dst.log.Debug(fmt.Sprintf("Assembled %s message", msg.msgType()), zap.Object("msg", msg))
}

// assembleMsgUpdateClient uses the ChainProvider from both pathEnds to assemble the client update header
// from the source and then assemble the update client message in the correct format for the destination.
func (mp *messageProcessor) assembleMsgUpdateClient(ctx context.Context, src, dst *pathEndRuntime) error {
	clientID := dst.info.ClientID
	clientConsensusHeight := dst.clientState.ConsensusHeight
	trustedConsensusHeight := dst.clientTrustedState.ClientState.ConsensusHeight
	var trustedNextValidatorsHash []byte
	if dst.clientTrustedState.IBCHeader != nil {
		trustedNextValidatorsHash = dst.clientTrustedState.IBCHeader.NextValidatorsHash()
	}

	// If the client state height is not equal to the client trusted state height and the client state height is
	// the latest block, we cannot send a MsgUpdateClient until another block is observed on the counterparty.
	// If the client state height is in the past, beyond ibcHeadersToCache, then we need to query for it.
	if !trustedConsensusHeight.EQ(clientConsensusHeight) {
		// TODO: Figure out why this is necessary. It does not seem needed
		// deltaConsensusHeight := int64(clientConsensusHeight.RevisionHeight) - int64(trustedConsensusHeight.RevisionHeight)
		// if trustedConsensusHeight.RevisionHeight != 0 && deltaConsensusHeight <= clientConsensusHeightUpdateThresholdBlocks {
		// 	return fmt.Errorf("observed client trusted height: %d does not equal latest client state height: %d",
		// 		trustedConsensusHeight.RevisionHeight, clientConsensusHeight.RevisionHeight)
		// }
		header, err := src.chainProvider.QueryIBCHeader(ctx, int64(clientConsensusHeight.RevisionHeight+1))
		if err != nil {
			return fmt.Errorf("error getting IBC header at height: %d for chain_id: %s, %w",
				clientConsensusHeight.RevisionHeight+1, src.info.ChainID, err)
		}
		mp.log.Debug("Had to query for client trusted IBC header",
			zap.String("chain_id", src.info.ChainID),
			zap.String("counterparty_chain_id", dst.info.ChainID),
			zap.String("counterparty_client_id", clientID),
			zap.Uint64("height", clientConsensusHeight.RevisionHeight+1),
			zap.Uint64("latest_height", src.latestBlock.Height),
		)
		dst.clientTrustedState = provider.ClientTrustedState{
			ClientState: dst.clientState,
			IBCHeader:   header,
		}
		trustedConsensusHeight = clientConsensusHeight
		trustedNextValidatorsHash = header.NextValidatorsHash()
	}

	if src.latestHeader.Height() == trustedConsensusHeight.RevisionHeight &&
		!bytes.Equal(src.latestHeader.NextValidatorsHash(), trustedNextValidatorsHash) {
		return fmt.Errorf("latest header height is equal to the client trusted height: %d, "+
			"need to wait for next block's header before we can assemble and send a new MsgUpdateClient",
			trustedConsensusHeight.RevisionHeight)
	}

	msgUpdateClientHeader, err := src.chainProvider.MsgUpdateClientHeader(
		src.latestHeader,
		trustedConsensusHeight,
		dst.clientTrustedState.IBCHeader,
	)
	if err != nil {
		return fmt.Errorf("error assembling new client header: %w", err)
	}

	msgUpdateClient, err := dst.chainProvider.MsgUpdateClient(clientID, msgUpdateClientHeader)
	if err != nil {
		return fmt.Errorf("error assembling MsgUpdateClient: %w", err)
	}

	mp.msgUpdateClient = msgUpdateClient

	return nil
}

// trackAndSendMessages will increment attempt counters for each message and send each message.
// Messages will be batched if the broadcast mode is configured to 'batch' and there was not an error
// in a previous batch.
func (mp *messageProcessor) trackAndSendMessages(
	ctx context.Context,
	src, dst *pathEndRuntime,
	needsClientUpdate bool,
	multihop bool,
) error {
	broadcastBatch := dst.chainProvider.ProviderConfig().BroadcastMode() == provider.BroadcastModeBatch
	var batch []messageToTrack

    for _, t := range mp.trackers() {
        // Only peek retry count here; do not mark in-progress until we actually broadcast.
        retries := dst.peekRetryCount(t)
        if t.assembledMsg() == nil {
            continue
        }
        if broadcastBatch && retries == 0 {
            batch = append(batch, t)
            continue
        }
        go func(t messageToTrack) {
            // mark as in-progress only for messages we actually attempt to send
            dst.trackProcessingMessage(t)
            mp.sendSingleMessage(ctx, src, dst, t, multihop)
        }(t)
    }

    if len(batch) > 0 {
        // Mark all batch messages in-progress now, since we will attempt to broadcast them.
        for _, t := range batch {
            dst.trackProcessingMessage(t)
        }
        go mp.sendBatchMessages(ctx, src, dst, batch, multihop)
    }

	if mp.assembledCount() > 0 {
		return nil
	}

	if needsClientUpdate {
		go mp.sendClientUpdate(ctx, src, dst)
		return nil
	}

	// only msgUpdateClient, don't need to send
	return errors.New("all messages failed to assemble")
}

// sendClientUpdate will send an isolated client update message.
func (mp *messageProcessor) sendClientUpdate(
	ctx context.Context, src, dst *pathEndRuntime,
) {
	broadcastCtx, cancel := context.WithTimeout(ctx, messageSendTimeout)
	defer cancel()

	dst.log.Debug("Will relay client update")

	dst.lastClientUpdateHeightMu.Lock()
	dst.lastClientUpdateHeight = dst.latestBlock.Height
	dst.lastClientUpdateHeightMu.Unlock()

	mp.log.Info("Sending client update message",
		zap.String("src_chain_id", src.info.ChainID),
		zap.String("src_client_id", src.info.ClientID),
		zap.String("dst_chain_id", dst.info.ChainID),
		zap.String("dst_client_id", dst.info.ClientID),
	)

	msgs := []provider.RelayerMessage{mp.msgUpdateClient}
	if err := dst.chainProvider.SendMessagesToMempool(broadcastCtx, msgs, mp.memo, ctx, nil); err != nil {
		mp.log.Error("Error sending client update message",
			zap.String("dst_chain_id", dst.info.ChainID),
			zap.String("dst_client_id", dst.info.ClientID),
			zap.Error(err),
		)
		return
	}
	dst.log.Debug("Client update broadcast completed")
}

// sendBatchMessages will send a batch of messages,
// then increment metrics counters for successful packet messages.
func (mp *messageProcessor) sendBatchMessages(
	ctx context.Context,
	src, dst *pathEndRuntime,
	batch []messageToTrack,
	multihop bool,
) {
	broadcastCtx, cancel := context.WithTimeout(ctx, messageSendTimeout)
	defer cancel()

	// messages are batch with appended MsgUpdateClient
	msgs := make([]provider.RelayerMessage, len(batch))
	fields := []zapcore.Field{}
	for i, t := range batch {
		msgs[i] = t.assembledMsg()
		fields = append(fields, zap.Object(fmt.Sprintf("msg_%d", i), t))
	}

	// Get the max height of all the messages and max proof height. The message processor is designed
	// to submit at most one update client messate per batch. This update message may or may not be necessary.
	// In order to determine whether or not it is necessary, we find the max proof height of all the messages,
	// and check whether or not the destination chain's client is tracking that height. Only do this for single
	// hop paths, as multihop paths will send updates in separate batches.
	max_proof_height := clienttypes.Height{
		RevisionHeight: 0,
		RevisionNumber: 0,
	}
	requires_update := false

	if !multihop {
		for _, bm := range batch {
			if bm.GetProofHeight() != nil {
				if max_proof_height.GetRevisionHeight() == 0 || max_proof_height.GetRevisionHeight() < bm.GetProofHeight().GetRevisionHeight() {
					max_proof_height.RevisionHeight = bm.GetProofHeight().GetRevisionHeight()
					max_proof_height.RevisionNumber = bm.GetProofHeight().GetRevisionNumber()
				}
			}
		}

            // Single hop message will either be proven using a height that already exists, or with the latest block height.
            // If it is proven with the latest block height, we may need to send the update client message.
            // Avoid holding the hop lock during remote queries/broadcast; compute requirement optimistically.
            if _, err := dst.chainProvider.QueryClientConsensusState(ctx, 0, dst.info.ClientID, max_proof_height); err != nil {
                requires_update = true
                msgs = append([]provider.RelayerMessage{mp.msgUpdateClient}, msgs...)
            }
        }

	dst.log.Debug("Will relay messages", fields...)

        callback := func(rtr *provider.RelayerTxResponse, err error) {
            if !multihop {
                if rtr != nil && requires_update && !config.HopCoordDisabled() {
                    // The proof can be generated at the next height, so add one.
                    key := mh.HopLockKeyFromChainIDs(src.chainProvider.ChainId(), dst.chainProvider.ChainId())
                    chainKey := mh.HopLockChainKeyFromChainIDs(src.chainProvider.ChainId(), dst.chainProvider.ChainId(), dst.chainProvider.ChainId())
                    HopLock[key].Mu.Lock()
                    HopLock[key].QueryHeight[chainKey] = uint64(rtr.Height + 1)
                    HopLock[key].ProofHeight[chainKey] = max_proof_height.RevisionHeight
                    HopLock[key].Mu.Unlock()
                }
            }

		// only increment metrics counts for successful packets
		if err != nil || mp.metrics == nil {
			return
		}
		for _, tracker := range batch {
			t, ok := tracker.(packetMessageToTrack)
			if !ok {
				continue
			}
			var channel, port string
			if t.msg.eventType == chantypes.EventTypeRecvPacket {
				channel = t.msg.info.DestChannel
				port = t.msg.info.DestPort
			} else {
				channel = t.msg.info.SourceChannel
				port = t.msg.info.SourcePort
			}
			mp.metrics.IncPacketsRelayed(dst.info.PathName, dst.info.ChainID, channel, port, t.msg.eventType)
		}
	}

        if err := dst.chainProvider.SendMessagesToMempool(broadcastCtx, msgs, mp.memo, ctx, callback); err != nil {
            
            errFields := []zapcore.Field{
                zap.String("path_name", src.info.PathName),
                zap.String("src_chain_id", src.info.ChainID),
                zap.String("dst_chain_id", dst.info.ChainID),
			zap.String("src_client_id", src.info.ClientID),
			zap.String("dst_client_id", dst.info.ClientID),
			zap.Error(err),
		}
		if errors.Is(err, chantypes.ErrRedundantTx) {
			mp.log.Debug("Redundant message(s)", errFields...)
			return
		}
		mp.log.Error("Error sending messages", errFields...)
		return
	}
	dst.log.Debug("Message broadcast completed", fields...)
}

// sendSingleMessage will send an isolated message.
func (mp *messageProcessor) sendSingleMessage(
	ctx context.Context,
	src, dst *pathEndRuntime,
	tracker messageToTrack,
	multihop bool,
) {
	msgs := []provider.RelayerMessage{tracker.assembledMsg()}

	// Get the max height of all the messages and max proof height. The message processor is designed
	// to submit at most one update client messate per batch. This update message may or may not be necessary.
	// In order to determine whether or not it is necessary, we find the max proof height of all the messages,
	// and check whether or not the destination chain's client is tracking that height. Only do this for single
	// hop paths, as multihop paths will send updates in separate batches.
	max_proof_height := clienttypes.Height{
		RevisionHeight: 0,
		RevisionNumber: 0,
	}
	requires_update := false

        if !multihop {
            if tracker.GetProofHeight() != nil {
                if max_proof_height.GetRevisionHeight() == 0 || max_proof_height.GetRevisionHeight() < tracker.GetProofHeight().GetRevisionHeight() {
                    max_proof_height.RevisionHeight = tracker.GetProofHeight().GetRevisionHeight()
                    max_proof_height.RevisionNumber = tracker.GetProofHeight().GetRevisionNumber()
                }
            }

            // Avoid holding hop lock across remote query and broadcast
            if _, err := dst.chainProvider.QueryClientConsensusState(ctx, 0, dst.info.ClientID, max_proof_height); err != nil {
                requires_update = true
                msgs = append([]provider.RelayerMessage{mp.msgUpdateClient}, msgs...)
            }
        }

	broadcastCtx, cancel := context.WithTimeout(ctx, messageSendTimeout)
	defer cancel()

	msgType := tracker.msgType()

	dst.log.Debug(fmt.Sprintf("Will broadcast %s message", msgType), zap.Object("msg", tracker))

	// Set callback for packet messages so that we increment prometheus metrics on successful relays.
	var callback func(rtr *provider.RelayerTxResponse, err error)
	if t, ok := tracker.(packetMessageToTrack); ok {
		callback = func(rtr *provider.RelayerTxResponse, err error) {
            if !multihop {
                if rtr != nil && requires_update && !config.HopCoordDisabled() {
                    // The proof can be generated at the next height, so add one.
                    key := mh.HopLockKeyFromChainIDs(src.chainProvider.ChainId(), dst.chainProvider.ChainId())
                    chainKey := mh.HopLockChainKeyFromChainIDs(src.chainProvider.ChainId(), dst.chainProvider.ChainId(), dst.chainProvider.ChainId())
                    HopLock[key].Mu.Lock()
                    HopLock[key].QueryHeight[chainKey] = uint64(rtr.Height + 1)
                    HopLock[key].ProofHeight[chainKey] = max_proof_height.RevisionHeight
                    HopLock[key].Mu.Unlock()
                }
            }

			// only increment metrics counts for successful packets
			if err != nil || mp.metrics == nil {
				return
			}
			var channel, port string
			if t.msg.eventType == chantypes.EventTypeRecvPacket {
				channel = t.msg.info.DestChannel
				port = t.msg.info.DestPort
			} else {
				channel = t.msg.info.SourceChannel
				port = t.msg.info.SourcePort
			}
			mp.metrics.IncPacketsRelayed(dst.info.PathName, dst.info.ChainID, channel, port, t.msg.eventType)
		}
	}

        err := dst.chainProvider.SendMessagesToMempool(broadcastCtx, msgs, mp.memo, ctx, callback)
        if err != nil {
            
            errFields := []zapcore.Field{
                zap.String("path_name", src.info.PathName),
                zap.String("src_chain_id", src.info.ChainID),
                zap.String("dst_chain_id", dst.info.ChainID),
			zap.String("src_client_id", src.info.ClientID),
			zap.String("dst_client_id", dst.info.ClientID),
		}
		errFields = append(errFields, zap.Object("msg", tracker))
		errFields = append(errFields, zap.Error(err))
		if errors.Is(err, chantypes.ErrRedundantTx) {
			mp.log.Debug(fmt.Sprintf("Redundant %s message", msgType), errFields...)
			return
		}
		mp.log.Error(fmt.Sprintf("Error broadcasting %s message", msgType), errFields...)
		return
	}

	dst.log.Debug(fmt.Sprintf("Successfully broadcasted %s message", msgType), zap.Object("msg", tracker))
}
