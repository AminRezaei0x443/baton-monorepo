package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	ibctransfertypes "github.com/cosmos/ibc-go/v7/modules/apps/transfer/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
)

type SendResult struct {
	TxHash   string
	Sequence uint64
	Err      error
}

// sendIBCTransfer builds and broadcasts an ICS20 transfer using the provided
// sender account on chain A. The transaction is signed locally and submitted
// via Tendermint RPC.
func sendIBCTransfer(
	ctx context.Context,
	cfg BenchConfig,
	chain *ChainClient,
	sender *AccountSigner,
	amount sdk.Coin,
	fees sdk.Coins,
) SendResult {
	if chain == nil || sender == nil {
		return SendResult{Err: fmt.Errorf("chain or sender not initialized")}
	}
	portID := ibctransfertypes.PortID
	msg := ibctransfertypes.NewMsgTransfer(
		portID,
		cfg.ChainA.Channel,
		amount,
		sender.Address.String(),
		cfg.ChainC.RecvAddr,
		clienttypes.Height{},
		0,
		"",
	)

	logKV("SEND", "from", sender.Address.String(), "channel", cfg.ChainA.Channel, "to", cfg.ChainC.RecvAddr, "amount", amount.String())
	res, err := chain.BroadcastMsgs(ctx, sender, fees, chain.GasLimit, msg)
	if err != nil {
		return SendResult{Err: err}
	}
	if res.Code != 0 {
		return SendResult{TxHash: res.TxHash, Err: fmt.Errorf("tx failed with code %d: %s", res.Code, res.RawLog)}
	}
	seq := extractPacketSequenceFromLogs(res.Logs)
	if seq == 0 {
		return SendResult{TxHash: res.TxHash, Err: fmt.Errorf("packet sequence not found in tx logs")}
	}
	logKV("PACKET", "seq", seq, "txhash", res.TxHash)
	return SendResult{TxHash: res.TxHash, Sequence: seq}
}

func extractPacketSequenceFromLogs(logs sdk.ABCIMessageLogs) uint64 {
	for _, l := range logs {
		for _, e := range l.Events {
			if e.Type != "send_packet" {
				continue
			}
			for _, attr := range e.Attributes {
				if attr.Key == "packet_sequence" {
					if seq, err := strconv.ParseUint(attr.Value, 10, 64); err == nil {
						return seq
					}
				}
			}
		}
	}
	return 0
}

// waitAck polls chain C for the acknowledgement of the provided sequence.
func waitAck(ctx context.Context, cfg BenchConfig, chain *ChainClient, seq uint64, timeout time.Duration) error {
	if chain == nil {
		return fmt.Errorf("chain client missing for ack wait")
	}
	deadline := time.Now().Add(timeout)
	logKV("ACK-WAIT", "seq", seq, "timeout", timeout)
	for {
		if time.Now().After(deadline) {
			break
		}
		ok, err := chain.HasPacketAcknowledgement(ctx, ibctransfertypes.PortID, cfg.ChainA.Channel, seq)
		if err != nil {
			logKV("ACK-POLL-ERR", "seq", seq, "err", err)
		} else if ok {
			logKV("ACK-FOUND", "seq", seq)
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("ack timeout for seq=%d", seq)
}
