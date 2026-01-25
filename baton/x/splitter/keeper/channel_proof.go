package keeper

import (
	"baton/x/splitter/types"
	"fmt"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
)

func (k Keeper) RequestChannelProof(ctx sdk.Context, channel_1 string, port_1 string, channel_2 string, port_2 string) error {
	ch_2, found := k.channelKeeper.GetChannel(ctx, port_2, channel_2)
	if !found {
		fmt.Printf("SPLITTER: channel 2 not found")
		return fmt.Errorf("channel 2 not found")
	}

	// TODO: Actually send this guy's consensus state as the packet data so that the
	// dst chain can validate that it completed the channel with the correct source
	channel_2_bytes, err := ch_2.Marshal()
	if err != nil {
		fmt.Printf("SPLITTER: cannot marshal base channel")
		return fmt.Errorf("cannot marshal base channel")
	}

	// Get the request height the endpoint consensus state
	channel_store := ctx.KVStore(k.channelKeeper.GetStoreKey())
	ep_bytes := channel_store.Get(host.ChannelEndHeightKey(port_1, channel_1))
	var ep_height channeltypes.CounterpartyConsensusHeight
	if err := ep_height.Unmarshal(ep_bytes); err != nil {
		fmt.Printf("SPLITTER: cannot get request height")
		return err
	}

	// Construct packet
	request := types.SplitterPacket{
		Type:          types.TYPE_PROOF_REQUEST,
		SourcePort:    ch_2.Counterparty.PortId,
		SourceChannel: ch_2.Counterparty.ChannelId,
		DstPort:       port_2,
		DstChannel:    channel_2,
		PacketData:    channel_2_bytes,
		Height:        ep_height.Value,
	}

	cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(port_1, channel_1))
	if !found {
		fmt.Printf("SPLITTER: cannot find capability")
		return fmt.Errorf("cannot find capability")
	}

	// TODO: Determine what the timeout should be
	now := uint64(time.Now().UnixNano())
	timeout_t := now + 6*uint64(time.Hour)

	req_bytes, err := request.Marshal()
	if err != nil {
		fmt.Printf("SPLITTER: Cannot marshal request")
		return err
	}

	k.SendPacketBypass(ctx, cap, port_1, channel_1, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, req_bytes)
	return nil
}
