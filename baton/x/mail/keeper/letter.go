package keeper

import (
	"errors"
	"fmt"

	"baton/x/mail/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
)

// TransmitLetterPacket transmits the packet over IBC with the specified source port and source channel
func (k Keeper) TransmitLetterPacket(
	ctx sdk.Context,
	packetData types.LetterPacketData,
	sourcePort,
	sourceChannel string,
	timeoutHeight clienttypes.Height,
	timeoutTimestamp uint64,
) (uint64, error) {
	channelCap, ok := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(sourcePort, sourceChannel))
	if !ok {
		return 0, sdkerrors.Wrap(channeltypes.ErrChannelCapabilityNotFound, "module does not own channel capability")
	}

	packetBytes, err := packetData.GetBytes()
	if err != nil {
		return 0, sdkerrors.Wrapf(sdkerrors.ErrJSONMarshal, "cannot marshal the packet: %w", err)
	}

	return k.channelKeeper.SendPacket(ctx, channelCap, sourcePort, sourceChannel, timeoutHeight, timeoutTimestamp, packetBytes)
}

// OnRecvLetterPacket processes packet reception
func (k Keeper) OnRecvLetterPacket(ctx sdk.Context, packet channeltypes.Packet, data types.LetterPacketData) (packetAck types.LetterPacketAck, err error) {
	// validate packet data upon receiving
	if err := data.ValidateBasic(); err != nil {
		return packetAck, err
	}

	k.SendToInbox(ctx, &data)

	packetAck.Letter = &types.LetterPacketData{
		From:    fmt.Sprintf("%s/%s", data.From, ctx.ChainID()),
		Message: data.Message,
	}

	return packetAck, nil
}

// OnAcknowledgementLetterPacket responds to the the success or failure of a packet
// acknowledgement written on the receiving chain.
func (k Keeper) OnAcknowledgementLetterPacket(ctx sdk.Context, packet channeltypes.Packet, data types.LetterPacketData, ack channeltypes.Acknowledgement) error {
	switch dispatchedAck := ack.Response.(type) {
	case *channeltypes.Acknowledgement_Error:

		// TODO: failed acknowledgement logic
		_ = dispatchedAck.Error

		return nil
	case *channeltypes.Acknowledgement_Result:
		// Decode the packet acknowledgment
		var packetAck types.LetterPacketAck

		if err := types.ModuleCdc.UnmarshalJSON(dispatchedAck.Result, &packetAck); err != nil {
			// The counter-party module doesn't implement the correct acknowledgment format
			return errors.New("cannot unmarshal acknowledgment")
		}

		k.SendToInbox(ctx, packetAck.Letter)
		return nil
	default:
		// The counter-party module doesn't implement the correct acknowledgment format
		return errors.New("invalid acknowledgment format")
	}
}

// OnTimeoutLetterPacket responds to the case where a packet has not been transmitted because of a timeout
func (k Keeper) OnTimeoutLetterPacket(ctx sdk.Context, packet channeltypes.Packet, data types.LetterPacketData) error {

	// TODO: packet timeout logic

	return nil
}
