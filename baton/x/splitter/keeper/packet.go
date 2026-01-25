package keeper

import (
	"baton/x/splitter/types"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
)

func (k Keeper) SendPacket(
	ctx sdk.Context,
	channelCap *capabilitytypes.Capability,
	sourcePort string,
	sourceChannel string,
	timeoutHeight clienttypes.Height,
	timeoutTimestamp uint64,
	data []byte,
) (uint64, error) {
	channel, found := k.channelKeeper.GetChannel(ctx, sourcePort, sourceChannel)
	if !found {
		return 0, fmt.Errorf("cannot find channel with port and channel: %v/%v", sourcePort, sourceChannel)
	}

	num_channels_to_send := uint32(1)
	channels_to_send := make(map[string]bool)
	channels_to_send[sourceChannel] = true

	if ctx.Value(ChannelsSentKey) != nil {
		fmt.Printf("SPLITTER: channels to send on: %v\n", ctx.Value(ChannelsSentKey))

		split_channels, ok := ctx.Value(ChannelsSentKey).(ChannelsSent)
		if !ok {
			return 0, fmt.Errorf("cannot find channels to split on")
		}

		for _, sc := range split_channels.channel_ids {
			if _, found := k.channelKeeper.GetChannel(ctx, sourcePort, sc); !found {
				return 0, fmt.Errorf("cannot find channel %s with port %s", sc, sourcePort)
			}
			channels_to_send[sc] = true
		}

		num_channels_to_send = uint32(len(channels_to_send))
	}

	// Wrap the data
	wrapped_data := types.SplitterPacket{
		Type:          types.TYPE_WRAPPER,
		SourcePort:    sourcePort,
		SourceChannel: sourceChannel,
		DstPort:       channel.Counterparty.PortId,
		DstChannel:    channel.Counterparty.ChannelId,
		PacketData:    data,
		Height:        uint64(ctx.BlockHeader().Height),
		ChannelsSent:  num_channels_to_send,
	}

	wrapped_data_bytes, err := wrapped_data.Marshal()
	if err != nil {
		return 0, err
	}

	// Send on all channels. We will assume that the user checked that these channels are validated as Baton channels.
	// The user can query the appropriate state changes that were triggered by the "check-endpoints" transaction.
	// This saves gas, as we do not need to perform the checks on-chain.
	for c := range channels_to_send {
		fmt.Printf("SPLITTER: sending on %s\n", c)
		if cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(sourcePort, c)); found {
			k.channelKeeper.SendPacket(ctx, cap, sourcePort, c, timeoutHeight, timeoutTimestamp, wrapped_data_bytes)
		}
	}

	// default ack
	return 1, nil
}

func (k Keeper) SendPacketBypass(
	ctx sdk.Context,
	channelCap *capabilitytypes.Capability,
	sourcePort string,
	sourceChannel string,
	timeoutHeight clienttypes.Height,
	timeoutTimestamp uint64,
	data []byte,
) (uint64, error) {
	return k.channelKeeper.SendPacket(ctx, channelCap, sourcePort, sourceChannel, timeoutHeight, timeoutTimestamp, data)
}

func (k Keeper) WriteAcknowledgement(
	ctx sdk.Context,
	chanCap *capabilitytypes.Capability,
	packet exported.PacketI,
	acknowledgement exported.Acknowledgement,
) error {
	return k.channelKeeper.WriteAcknowledgement(ctx, chanCap, packet, acknowledgement)
}
