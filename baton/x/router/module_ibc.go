package router

import (
	"fmt"

	"github.com/sdavidson1177/baton/x/router/keeper"
	"github.com/sdavidson1177/baton/x/router/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	porttypes "github.com/cosmos/ibc-go/v7/modules/core/05-port/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	ibcexported "github.com/cosmos/ibc-go/v7/modules/core/exported"
)

type IBCModule struct {
	keeper keeper.Keeper
}

func NewIBCModule(k keeper.Keeper) IBCModule {
	return IBCModule{
		keeper: k,
	}
}

// OnChanOpenInit implements the IBCModule interface
func (im IBCModule) OnChanOpenInit(
	ctx sdk.Context,
	order channeltypes.Order,
	connectionHops []string,
	portID string,
	channelID string,
	chanCap *capabilitytypes.Capability,
	counterparty channeltypes.Counterparty,
	version string,
) (string, error) {

	// Require portID is the portID module is bound to
	boundPort := im.keeper.GetPort(ctx)
	if boundPort != portID {
		return "", sdkerrors.Wrapf(porttypes.ErrInvalidPort, "invalid port: %s, expected %s", portID, boundPort)
	}

	if version != types.Version {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "got %s, expected %s", version, types.Version)
	}

	// Claim channel capability passed back by IBC module
	if err := im.keeper.ClaimCapability(ctx, chanCap, host.ChannelCapabilityPath(portID, channelID)); err != nil {
		return "", err
	}

	return version, nil
}

// OnChanOpenTry implements the IBCModule interface
func (im IBCModule) OnChanOpenTry(
	ctx sdk.Context,
	order channeltypes.Order,
	connectionHops []string,
	portID,
	channelID string,
	chanCap *capabilitytypes.Capability,
	counterparty channeltypes.Counterparty,
	counterpartyVersion string,
) (string, error) {

	// Require portID is the portID module is bound to
	boundPort := im.keeper.GetPort(ctx)
	if boundPort != portID {
		return "", sdkerrors.Wrapf(porttypes.ErrInvalidPort, "invalid port: %s, expected %s", portID, boundPort)
	}

	if counterpartyVersion != types.Version {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "invalid counterparty version: got: %s, expected %s", counterpartyVersion, types.Version)
	}

	// Module may have already claimed capability in OnChanOpenInit in the case of crossing hellos
	// (ie chainA and chainB both call ChanOpenInit before one of them calls ChanOpenTry)
	// If module can already authenticate the capability then module already owns it so we don't need to claim
	// Otherwise, module does not have channel capability and we must claim it from IBC
	if !im.keeper.AuthenticateCapability(ctx, chanCap, host.ChannelCapabilityPath(portID, channelID)) {
		// Only claim channel capability passed back by IBC module if we do not already own it
		if err := im.keeper.ClaimCapability(ctx, chanCap, host.ChannelCapabilityPath(portID, channelID)); err != nil {
			return "", err
		}
	}

	return types.Version, nil
}

// OnChanOpenAck implements the IBCModule interface
func (im IBCModule) OnChanOpenAck(
	ctx sdk.Context,
	portID,
	channelID string,
	_,
	counterpartyVersion string,
) error {
	if counterpartyVersion != types.Version {
		return sdkerrors.Wrapf(types.ErrInvalidVersion, "invalid counterparty version: %s, expected %s", counterpartyVersion, types.Version)
	}

	channel_list, err := im.keeper.GetChannelList(ctx)
	if err != nil {
		return err
	}

	// Append the new entry
	channel_list.Channels = append(channel_list.Channels, &types.ChannelEntry{
		Port:      portID,
		ChannelId: channelID,
		Active:    true,
	})

	return im.keeper.SetChannelList(ctx, &channel_list)
}

// OnChanOpenConfirm implements the IBCModule interface
func (im IBCModule) OnChanOpenConfirm(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	// We need to keep track of every channel that has been created so we can flood
	// routing information on them later.
	channel_list, err := im.keeper.GetChannelList(ctx)
	if err != nil {
		return err
	}

	// Append the new entry
	channel_list.Channels = append(channel_list.Channels, &types.ChannelEntry{
		Port:      portID,
		ChannelId: channelID,
		Active:    true,
	})

	return im.keeper.SetChannelList(ctx, &channel_list)
}

// OnChanCloseInit implements the IBCModule interface
func (im IBCModule) OnChanCloseInit(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	// Disallow user-initiated channel closing for channels
	return sdkerrors.Wrap(sdkerrors.ErrInvalidRequest, "user cannot close channel")
}

// OnChanCloseConfirm implements the IBCModule interface
func (im IBCModule) OnChanCloseConfirm(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	return nil
}

// OnRecvPacket implements the IBCModule interface
func (im IBCModule) OnRecvPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	relayer sdk.AccAddress,
) ibcexported.Acknowledgement {
	// Set a default so that state is saved and ack is processed
	ack := channeltypes.NewResultAcknowledgement([]byte{byte(1)})
	var app_ack types.RouterAck

	// this line is used by starport scaffolding # oracle/packet/module/recv

	var modulePacketData types.RouterPacketData
	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
		return channeltypes.NewErrorAcknowledgement(sdkerrors.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error()))
	}

	// Dispatch packet
	switch packet := modulePacketData.Packet.(type) {
	// this line is used by starport scaffolding # ibc/packet/module/recv
	case *types.RouterPacketData_FloodPacket:
		flood_msg := modulePacketData.Packet.(*types.RouterPacketData_FloodPacket)

		// Check if we have seen this packet before
		received := false

		for i := 0; i < 1; i++ {
			flood_entry, err := im.keeper.GetFloodTableEntry(ctx, flood_msg.FloodPacket.RouterEntry.GetChainId())
			if err != nil {
				fmt.Printf("CROUTER: could not check if received\n")
				break
			}

			if flood_entry.RouterEntry == nil ||
				(flood_entry.RouterEntry.ChainId != flood_msg.FloodPacket.RouterEntry.GetChainId()) {
				// Message not received
				break
			}

			// Check if we need to update
			if im.keeper.NewerHeight(flood_msg.FloodPacket.RouterEntry.Height, flood_entry.RouterEntry.Height) <= 0 {
				// We need to update the entry
				received = true
				fmt.Printf("CROUTER: message received received: %s\n", flood_msg.FloodPacket.RouterEntry.String())
				break
			}
		}

		// Send messages to neighbours so that they can update their light clients
		if !received {
			im.keeper.Configure(ctx, &types.ConfigureMsg{
				Status:    1,
				FloodMsg:  flood_msg.FloodPacket,
				Port:      modulePacket.DestinationPort,
				ChannelId: modulePacket.DestinationChannel,
			})
		}

		// Store the client height
		h, err := im.keeper.SetClientHeight(ctx, modulePacket.DestinationPort, modulePacket.DestinationChannel)
		if err == nil {
			// update ack to store height
			app_ack.Packet = &types.RouterAck_FloodAck{
				FloodAck: &types.FloodMsgAck{
					RevisionNumber: h.GetRevisionNumber(),
					RevisionHeight: h.GetRevisionHeight(),
				},
			}
		}
	case *types.RouterPacketData_ConfigureMsg:
		conf_msg := modulePacketData.Packet.(*types.RouterPacketData_ConfigureMsg)

		// For now, do nothing.
		_ = conf_msg

		// Store the client height
		h, err := im.keeper.SetClientHeight(ctx, modulePacket.DestinationPort, modulePacket.DestinationChannel)
		if err == nil {
			// update ack to store height
			app_ack.Packet = &types.RouterAck_ConfigureAck{
				ConfigureAck: &types.ConfigureMsgAck{
					RevisionNumber: h.GetRevisionNumber(),
					RevisionHeight: h.GetRevisionHeight(),
				},
			}
		}
	case *types.RouterPacketData_UpdateChannelMsg:
		// Update this channel
		update_msg := modulePacketData.Packet.(*types.RouterPacketData_UpdateChannelMsg)

		is_channel_up := true
		if update_msg.UpdateChannelMsg.Status == types.STATUS_DOWN {
			is_channel_up = false
		}

		im.keeper.SetChannelStatus(ctx, modulePacket.DestinationChannel, is_channel_up)

		// Write ack
		app_ack.Packet = &types.RouterAck_UpdateChannelAck{
			UpdateChannelAck: &types.UpdateChannelStatusAck{},
		}
	default:
		err := fmt.Errorf("unrecognized %s packet type: %T", types.ModuleName, packet)
		return channeltypes.NewErrorAcknowledgement(err)
	}

	// NOTE: acknowledgement will be written synchronously during IBC handler execution.
	ack_bytes, err := app_ack.Marshal()
	if err == nil {
		ack = channeltypes.NewResultAcknowledgement(ack_bytes)
	}
	return ack
}

// OnAcknowledgementPacket implements the IBCModule interface
func (im IBCModule) OnAcknowledgementPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	acknowledgement []byte,
	relayer sdk.AccAddress,
) error {
	var ack channeltypes.Acknowledgement
	if err := types.ModuleCdc.UnmarshalJSON(acknowledgement, &ack); err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet acknowledgement: %v", err)
	}

	// this line is used by starport scaffolding # oracle/packet/module/ack

	var modulePacketData types.RouterPacketData
	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error())
	}

	var eventType string

	// Dispatch packet
	switch packet := modulePacketData.Packet.(type) {
	// this line is used by starport scaffolding # ibc/packet/module/ack
	case *types.RouterPacketData_FloodPacket:
		// Do nothing for now
	case *types.RouterPacketData_ConfigureMsg:
		// We now need to generate the proof for the given message and flood it
		var ack_packet types.RouterAck
		err := ack_packet.Unmarshal(ack.GetResult())
		if err == nil && packet.ConfigureMsg.FloodMsg != nil {
			// config ack
			conf_ack := ack_packet.Packet.(*types.RouterAck_ConfigureAck)
			_ = conf_ack

			// Verify proofs of consensus state(s)
			err = im.keeper.VerifyFloodProof(ctx, packet.ConfigureMsg.FloodMsg, modulePacket.DestinationPort, modulePacket.DestinationChannel,
				packet.ConfigureMsg.Port, packet.ConfigureMsg.ChannelId,
				&clienttypes.Height{
					RevisionHeight: packet.ConfigureMsg.RevisionHeight,
					RevisionNumber: packet.ConfigureMsg.RevisionNumber},
				&clienttypes.Height{
					RevisionHeight: conf_ack.ConfigureAck.RevisionHeight,
					RevisionNumber: conf_ack.ConfigureAck.RevisionNumber,
				})

			if err == nil {
				// Update the routing table
				err := im.keeper.UpdateFloodTable(ctx, packet.ConfigureMsg.FloodMsg)
				if err == nil {
					// Run shortest paths algorithm
					// im.keeper.ShortestPaths(ctx)

					// We updated the table, so flood
					im.keeper.FloodMsgOnlyOnChannel(ctx, modulePacket.SourceChannel, packet.ConfigureMsg.FloodMsg)
				}
			} else {
				im.keeper.Logger(ctx).Info(fmt.Sprintf("VERIFY: problem verifying mh proof: %s\n", err.Error()))
			}
		}
	case *types.RouterPacketData_UpdateChannelMsg:
		// do nothing
	default:
		errMsg := fmt.Sprintf("unrecognized %s packet type: %T", types.ModuleName, packet)
		return sdkerrors.Wrap(sdkerrors.ErrUnknownRequest, errMsg)
	}

	// Process the acknowledgement
	var ack_packet types.RouterAck
	err := ack_packet.Unmarshal(ack.GetResult())
	if err == nil {
		// All of this chain's neighbours' light clients will have updated to a new height
		// We need to know the minimum of these heights. This minimum height will be used
		// for the multihop proofs, as the corresponding consensus height can be verified by
		// all neighbours.

		switch ack_type := ack_packet.Packet.(type) {
		case *types.RouterAck_ConfigureAck:
			// do nothing
		case *types.RouterAck_FloodAck:
			// do nothing
		case *types.RouterAck_UpdateChannelAck:
			// do nothing
		default:
			// Ignore default acknowledgment
			if ack.GetResult()[0] != byte(1) {
				errMsg := fmt.Sprintf("unrecognized %s packet type: %T", types.ModuleName, ack_type)
				return sdkerrors.Wrap(sdkerrors.ErrUnknownRequest, errMsg)
			}
		}
	}

	ctx.EventManager().EmitEvent(
		sdk.NewEvent(
			eventType,
			sdk.NewAttribute(sdk.AttributeKeyModule, types.ModuleName),
			sdk.NewAttribute(types.AttributeKeyAck, fmt.Sprintf("%v", ack)),
		),
	)

	switch resp := ack.Response.(type) {
	case *channeltypes.Acknowledgement_Result:
		ctx.EventManager().EmitEvent(
			sdk.NewEvent(
				eventType,
				sdk.NewAttribute(types.AttributeKeyAckSuccess, string(resp.Result)),
			),
		)
	case *channeltypes.Acknowledgement_Error:
		ctx.EventManager().EmitEvent(
			sdk.NewEvent(
				eventType,
				sdk.NewAttribute(types.AttributeKeyAckError, resp.Error),
			),
		)
	}

	return nil
}

// OnTimeoutPacket implements the IBCModule interface
func (im IBCModule) OnTimeoutPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	relayer sdk.AccAddress,
) error {
	var modulePacketData types.RouterPacketData
	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error())
	}

	// Dispatch packet
	switch packet := modulePacketData.Packet.(type) {
	// this line is used by starport scaffolding # ibc/packet/module/timeout
	case *types.RouterPacketData_FloodPacket:
		// Do nothing for now
	case *types.RouterPacketData_ConfigureMsg:
		// Do nothing for now
	default:
		errMsg := fmt.Sprintf("unrecognized %s packet type: %T", types.ModuleName, packet)
		return sdkerrors.Wrap(sdkerrors.ErrUnknownRequest, errMsg)
	}

	return nil
}

// NOP for Splitter module
func (im IBCModule) Process(ctx sdk.Context, msg interface{}) error {
	return nil
}
