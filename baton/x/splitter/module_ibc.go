package splitter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"baton/x/splitter/keeper"
	"baton/x/splitter/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	middlewaretypes "github.com/cosmos/ibc-go/v7/modules/apps/30-middleware/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	ibcexported "github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

type IBCModule struct {
	keeper       keeper.Keeper
	scopedkeeper ibcexported.ScopedKeeper
}

func NewIBCModule(k keeper.Keeper, s ibcexported.ScopedKeeper) IBCModule {
	return IBCModule{
		keeper:       k,
		scopedkeeper: s,
	}
}

func (im IBCModule) getCounterpartyConsensusStateBytes(ctx sdk.Context, port string, channel string) ([]byte, error) {
	// Store the counterparty's consensus state
	cons_state, height, err := im.keeper.GetCurrentCounterparyConsensusState(ctx, port, channel)
	if err != nil {
		return nil, err
	}

	tm_cons_state, ok := cons_state.(*tmclient.ConsensusState)
	if !ok {
		return nil, fmt.Errorf("expected tendermint type client")
	}

	tmcs_bytes, err := tm_cons_state.Marshal()
	if err != nil {
		return nil, err
	}

	fmt.Printf("SPLITTER: Getting height %d\n", height)

	return tmcs_bytes, nil
}

func (im IBCModule) getSelfConsensusStateBytes(ctx sdk.Context, port string, channel string) ([]byte, error) {
	// Store the counterparty's consensus state
	client_height := clienttypes.Height{
		RevisionHeight: uint64(ctx.BlockHeight()),
		RevisionNumber: clienttypes.ParseChainID(ctx.ChainID()),
	}
	self_cs, err := im.keeper.GetSelfConsensusState(ctx, client_height)
	if err != nil {
		return nil, err
	}

	tm_self_cs, ok := self_cs.(*tmclient.ConsensusState)
	if !ok {
		return nil, fmt.Errorf("expected tendermint type client")
	}

	self_cs_bytes, err := tm_self_cs.Marshal()
	if err != nil {
		return nil, err
	}

	fmt.Printf("SPLITTER: Setting height %v\n", ctx.BlockHeight())

	return self_cs_bytes, nil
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

	var metadata middlewaretypes.MiddlewareVersion

	if version != "" {
		// try to unmarshal JSON-encoded version string and pass
		// the app-specific version to app callback.
		// otherwise, pass version directly to app callback.

		err := json.Unmarshal([]byte(version), &metadata)
		if err != nil {
			// call the underlying application's onChanOpenInit callback
			return im.keeper.GetApp(portID).OnChanOpenInit(
				ctx,
				order,
				connectionHops,
				portID,
				channelID,
				chanCap,
				counterparty,
				version,
			)
		}
	} else {
		// TODO: better way to get the app's default version
		metadata = middlewaretypes.MiddlewareVersion{
			MiddlewareVersion: "splitter",
			AppVersion:        "ics20-1",
		}
	}

	// CUSTOM LOGIC GOES HERE

	// call the underlying application's OnChanOpenInit callback.
	// if the version string is empty, OnChanOpenInit is expected to return
	// a default version string representing the version(s) it supports
	appVersion, err := im.keeper.GetApp(portID).OnChanOpenInit(
		ctx,
		order,
		connectionHops,
		portID,
		channelID,
		chanCap,
		counterparty,
		metadata.AppVersion, // The version asso
	)
	if err != nil {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "could not complete app chan open init")
	}

	metadata.AppVersion = appVersion

	// Marshal the version
	version_bytes, err := json.Marshal(metadata)
	if err != nil {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "cannot marshal new version")
	}

	return string(version_bytes), nil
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

	// try to unmarshal JSON-encoded version string and pass
	// the app-specific version to app callback.
	// otherwise, pass version directly to app callback.
	var cpMetadata middlewaretypes.MiddlewareVersion
	err := json.Unmarshal([]byte(counterpartyVersion), &cpMetadata)
	if err != nil {
		// call the underlying application's OnChanOpenTry callback
		return im.keeper.GetApp(portID).OnChanOpenTry(
			ctx,
			order,
			connectionHops,
			portID,
			channelID,
			chanCap,
			counterparty,
			counterpartyVersion,
		)
	}

	// select mutually compatible middleware version
	// TODO: Check this
	// if !isCompatible(cpMetadata.middlewareVersion) {
	// 	return "", error
	// }
	// middlewareVersion = selectMiddlewareVersion(cpMetadata.middlewareVersion)

	// call the underlying application's OnChanOpenTry callback
	appVersion, err := im.keeper.GetApp(portID).OnChanOpenTry(
		ctx,
		order,
		connectionHops,
		portID,
		channelID,
		chanCap,
		counterparty,
		cpMetadata.AppVersion, // note we only pass counterparty app version here
	)
	if err != nil {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "could not complete app chan open init")
	}

	cpMetadata.AppVersion = appVersion

	// Marshal the version
	version_bytes, err := json.Marshal(cpMetadata)
	if err != nil {
		return "", sdkerrors.Wrapf(types.ErrInvalidVersion, "cannot marshal new version")
	}

	return string(version_bytes), nil
}

// OnChanOpenAck implements the IBCModule interface
func (im IBCModule) OnChanOpenAck(
	ctx sdk.Context,
	portID,
	channelID string,
	counterpartChannelID string,
	counterpartyVersion string,
) error {
	var cpMetadata middlewaretypes.MiddlewareVersion
	err := json.Unmarshal([]byte(counterpartyVersion), &cpMetadata)
	if err != nil {
		// call the underlying application's OnChanOpenAck callback
		return im.keeper.GetApp(portID).OnChanOpenAck(
			ctx,
			portID,
			channelID,
			counterpartChannelID,
			counterpartyVersion,
		)
	}

	// TODO: Check this
	// if !isSupported(cpMetadata.middlewareVersion) {
	// 	return error
	// }
	// doCustomLogic()

	// call the underlying application's OnChanOpenAck callback
	return im.keeper.GetApp(portID).OnChanOpenAck(
		ctx,
		portID,
		channelID,
		counterpartChannelID,
		cpMetadata.AppVersion,
	)
}

func (im IBCModule) UpdateEndpointChainID(ctx sdk.Context, port string, channel string) error {
	// Packet to update the chain id
	sp := types.SplitterPacket{
		Type:    types.TYPE_HANDSHAKE,
		ChainId: ctx.ChainID(),
	}

	capKey, _ := im.scopedkeeper.GetCapability(ctx, host.ChannelCapabilityPath(port, channel))

	data, err_mar := sp.Marshal()
	if err_mar != nil {
		return err_mar
	}

	now := uint64(ctx.BlockTime().UnixNano())

	// TODO: Determine what the timeout should be
	timeout_t := now + 6*uint64(time.Hour)

	_, err := im.keeper.SendPacketBypass(ctx, capKey, port, channel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, data)
	if err != nil {
		return fmt.Errorf("error for send %v", err.Error())
	}

	return nil
}

// OnChanOpenConfirm implements the IBCModule interface
func (im IBCModule) OnChanOpenConfirm(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	err := im.keeper.GetApp(portID).OnChanOpenConfirm(ctx, portID, channelID)
	if err == nil {
		val := im.UpdateEndpointChainID(ctx, portID, channelID)
		return val
	}
	return err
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

func (im IBCModule) GetChannelChainMap(ctx sdk.Context) (types.ChannelChainMap, error) {
	// Store the port/channel and chain id pair to the KV store
	store := im.keeper.GetStore(ctx)

	// Get the current channel chain map
	var cc_map types.ChannelChainMap
	map_bytes := store.Get([]byte(types.ChannelChainKey))
	if map_bytes == nil {
		return types.ChannelChainMap{}, nil
	}

	err := cc_map.Unmarshal(map_bytes)
	if err != nil {
		fmt.Printf("cannot unmarshal channel chain map")
		return types.ChannelChainMap{}, err
	}

	return cc_map, nil
}

func (im IBCModule) SetChannelChainMap(ctx sdk.Context, cc_map *types.ChannelChainMap) error {
	// Store the port/channel and chain id pair to the KV store
	store := im.keeper.GetStore(ctx)

	// Get the current channel chain map
	cc_map_bytes, err := cc_map.Marshal()
	if err != nil {
		return nil
	}

	store.Set([]byte(types.ChannelChainKey), cc_map_bytes)

	return nil
}

// GetPacketHash hashes the packet data
// Use (packet + sender block height) hash has key.
func (im IBCModule) GetPacketHash(packet *channeltypes.Packet, height uint64) [32]byte {
	h := []byte(strconv.FormatInt(int64(height), 10))
	data_to_hash := append(packet.GetData(), h...)
	return sha256.Sum256(data_to_hash)
}

// OnRecvPacket implements the IBCModule interface
func (im IBCModule) OnRecvPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	relayer sdk.AccAddress,
) ibcexported.Acknowledgement {
	// We need to check if this packet is part of the Splitter protocol, or if it is for the underlying module
	var splitter_packet types.SplitterPacket
	err := splitter_packet.Unmarshal(modulePacket.Data)

	// Create ack response
	ack := channeltypes.NewResultAcknowledgement([]byte{byte(1)})

	if err != nil {
		// An error has occurred. Since we cannot unmarshal, this packet likely belongs to the underlying module
		fmt.Printf("cannot unmarshal splitter packet\n")
		return im.keeper.GetApp(modulePacket.DestinationPort).OnRecvPacket(ctx, modulePacket, relayer)
	}

	// TODO: Unify packets to avoid this silly hack
	switch splitter_packet.Type {
	case types.TYPE_HANDSHAKE:
		cc_map, err := im.GetChannelChainMap(ctx)
		if err != nil {
			fmt.Printf("cannot retrieve channel chain map")
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		// Check if the channel is already accounted for
		for _, v := range cc_map.Values {
			if v.Port == modulePacket.DestinationPort && v.Channel == modulePacket.DestinationChannel {
				return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
			}
		}

		// Track endpoint info about the channel
		cc_map.Values = append(cc_map.Values, &types.ChannelChain{
			Port:     modulePacket.DestinationPort,
			Channel:  modulePacket.DestinationChannel,
			Chain:    splitter_packet.ChainId,
			Verified: false,
		})

		err = im.SetChannelChainMap(ctx, &cc_map)
		if err != nil {
			fmt.Printf("error saving channel chain map\n")
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		// Send a response
		err = im.UpdateEndpointChainID(ctx, modulePacket.DestinationPort, modulePacket.DestinationChannel)
		if err != nil {
			fmt.Printf("error resending: %v\n", err.Error())
		}
	case types.TYPE_WRAPPER:
		fmt.Printf("SPLITTER: Recv Packet: channel %v port %v\n", modulePacket.DestinationChannel, modulePacket.DestinationPort)
		// TODO: Need to prevent the scenario where the same malicious channel sends the same
		// packet over and over again to increment amount.

		// Increment the number of packets receiver
		store := im.keeper.GetStore(ctx)
		hash := im.GetPacketHash(&modulePacket, splitter_packet.Height)
		packet_val := store.Get(hash[:])
		var packet_tracker types.SplitterPacketTracker

		// Save the tracker on cleanup
		save_tracker := func(p *types.SplitterPacketTracker) {
			tracker_bytes, err := p.Marshal()
			if err == nil {
				store.Set(hash[:], tracker_bytes)
			}
		}
		defer save_tracker(&packet_tracker)

		if packet_val == nil {
			// Compute the number of channels
			num_channels := splitter_packet.GetChannelsSent()
			fmt.Printf("RECV: number of channels: %v.\n", num_channels)

			// Create a new entry to track this packet
			packet_tracker = types.SplitterPacketTracker{
				Port:        modulePacket.SourcePort,
				Channel:     modulePacket.SourceChannel,
				Amount:      0,
				NumChannels: int64(num_channels),
				PacketHash:  hash[:],
			}
		} else {
			err = packet_tracker.Unmarshal(packet_val)
			if err != nil {
				return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
			}
		}

		if packet_tracker.NumChannels > 1 {
			// There are multiple channels connecting these endpoints
			fmt.Printf("RECV: Tracker amount and number of channels: %d, %d.\n", packet_tracker.Amount+1, packet_tracker.GetNumChannels())
			if packet_tracker.Amount+1 < uint32(packet_tracker.GetNumChannels()) {
				// don't send packet yet
				packet_tracker.Amount++
				return ack
			}

			if packet_tracker.Amount >= uint32(packet_tracker.GetNumChannels()) {
				return ack
			}

			// Send the packet. Update amount in case packet with the same
			// hash is sent later
			packet_tracker.Amount = uint32(packet_tracker.GetNumChannels()) + 1
		}

		// Send the packet
		modulePacket.Data = splitter_packet.PacketData
		modulePacket.SourcePort = splitter_packet.SourcePort
		modulePacket.SourceChannel = splitter_packet.SourceChannel
		modulePacket.DestinationPort = splitter_packet.DstPort
		modulePacket.DestinationChannel = splitter_packet.DstChannel
		return im.keeper.GetApp(modulePacket.DestinationPort).OnRecvPacket(ctx, modulePacket, relayer)
	case types.TYPE_PROOF_REQUEST:
		// Requesting a proof that this blockchain has a particular port/channel pair
		// The source port/channel from the module packet must correspond to the source
		// port/channel on this chain.
		fmt.Printf("SPLITTER: found request for channel: %v port %v : height %d\n", splitter_packet.SourceChannel, splitter_packet.SourcePort, splitter_packet.Height)

		// Get the height to generate the proof for. Generate proof
		// TODO: Change splitter height type from uint64 to int64
		proof := im.keeper.QueryChannelProof(ctx, splitter_packet.SourcePort, splitter_packet.SourceChannel, int64(splitter_packet.Height))
		proof_bytes, _ := proof.Marshal()

		// Get the most recent height of the consensus state of counterpary used to prove this packet
		store := im.keeper.GetChannelStore(ctx)
		ctpy_height_bytes := store.Get(host.ChannelEndHeightKey(splitter_packet.SourcePort, splitter_packet.SourceChannel))
		var ctpy_height channeltypes.CounterpartyConsensusHeight
		ctpy_height.Unmarshal(ctpy_height_bytes)

		fmt.Printf("SPLITTER: Got the height %v\n", ctpy_height)

		// Packet to update the chain id
		sp := types.SplitterPacket{
			Type:               types.TYPE_PROOF_RESPONSE,
			PacketData:         proof_bytes,
			SourcePort:         splitter_packet.SourcePort,
			SourceChannel:      splitter_packet.SourceChannel,
			DstPort:            splitter_packet.DstPort,
			DstChannel:         splitter_packet.DstChannel,
			Height:             splitter_packet.Height,
			CounterpartyHeight: ctpy_height.Value,
		}

		data, err_mar := sp.Marshal()
		if err_mar != nil {
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		capKey, _ := im.scopedkeeper.GetCapability(ctx, host.ChannelCapabilityPath(modulePacket.DestinationPort, modulePacket.DestinationChannel))
		now := uint64(time.Now().UnixNano())

		// TODO: Determine what the timeout should be
		timeout_t := now + 6*uint64(time.Hour)
		im.keeper.SendPacketBypass(ctx, capKey, modulePacket.DestinationPort, modulePacket.DestinationChannel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, data)
	case types.TYPE_PROOF_RESPONSE:
		// Responding with proof that a particular channel exists on this chain

		fmt.Printf("SPLITTER: found response for channel: %v port %v\n", splitter_packet.SourceChannel, splitter_packet.SourcePort)

		var proof channeltypes.MultihopProof
		err := proof.Unmarshal(splitter_packet.PacketData)
		if err != nil {
			fmt.Printf("SPLITTER: cannot unmarshal multihop proof\n")
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		fmt.Printf("SPLITTER: Proof value and length: %d - %x\n", len(proof.Value), proof.Value)

		err = im.keeper.VerifyChannelProof(ctx, modulePacket.DestinationPort, modulePacket.DestinationChannel,
			splitter_packet.SourcePort, splitter_packet.SourceChannel, &proof, int64(splitter_packet.Height))
		if err != nil {
			// Cannot verify the channel
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		// Proof has been validated. Update channel/chain mapping
		if err := im.keeper.ReconcileChannelEndpoints(ctx, modulePacket.DestinationChannel, splitter_packet.SourceChannel, splitter_packet.SourcePort); err != nil {
			fmt.Printf("SPLITTER: Reconcile endpoint error %s\n", err.Error())
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter cannot reconcile channel endpoints"))
		} else {
			fmt.Printf("SPLITTER: Successfully reconciled endpoints!\n")
		}

		fmt.Printf("SPLITTER: Checking consensus height at %d\n", splitter_packet.CounterpartyHeight)

		// Send back an ack with the requested consensus height
		self_cs, err := im.keeper.GetSelfConsensusState(ctx, clienttypes.Height{
			RevisionHeight: uint64(splitter_packet.CounterpartyHeight),
			RevisionNumber: clienttypes.ParseChainID(ctx.ChainID()),
		})

		sp_ack := types.SplitterPacket{
			Type:               types.TYPE_PROOF_ACK,
			SourcePort:         splitter_packet.SourcePort,
			SourceChannel:      splitter_packet.SourceChannel,
			DstPort:            splitter_packet.DstPort,
			DstChannel:         splitter_packet.DstChannel,
			Height:             splitter_packet.Height,
			CounterpartyHeight: splitter_packet.CounterpartyHeight,
		}

		if err == nil {
			self_tmcs := self_cs.(*tmclient.ConsensusState)
			self_cs_bytes, err := self_tmcs.Marshal()
			if err != nil {
				fmt.Printf("SPLITTER: cannot get self consensus bytes\n")
				return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
			}
			sp_ack.PacketData = make([]byte, len(self_cs_bytes))
			copy(sp_ack.PacketData, self_cs_bytes)
		} else {
			fmt.Printf("SPLITTER: Error with consensus state: %s\n", err.Error())
		}

		data, err_mar := sp_ack.Marshal()
		if err_mar != nil {
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		capKey, _ := im.scopedkeeper.GetCapability(ctx, host.ChannelCapabilityPath(modulePacket.DestinationPort, modulePacket.DestinationChannel))
		now := uint64(time.Now().UnixNano())

		// TODO: Determine what the timeout should be
		timeout_t := now + 6*uint64(time.Hour)
		im.keeper.SendPacketBypass(ctx, capKey, modulePacket.DestinationPort, modulePacket.DestinationChannel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, data)
	case types.TYPE_PROOF_ACK:
		// Get the counterparty's consensus state
		store := im.keeper.GetChannelStore(ctx)
		ctpy_bytes := store.Get(host.ChannelEndConsensusKey(splitter_packet.SourcePort, splitter_packet.SourceChannel,
			splitter_packet.CounterpartyHeight))

		// Ensure that consensus states are the same
		if len(ctpy_bytes) != len(splitter_packet.PacketData) {
			fmt.Printf("SPLITTER: consensus state does not match. Expected %s Got %s\n",
				hex.EncodeToString(ctpy_bytes), hex.EncodeToString(splitter_packet.PacketData))
			return channeltypes.NewErrorAcknowledgement(fmt.Errorf("consensus state does not match. Expected %s Got %s",
				hex.EncodeToString(ctpy_bytes), hex.EncodeToString(splitter_packet.PacketData)))
		}

		for i, v := range ctpy_bytes {
			if v != splitter_packet.PacketData[i] {
				fmt.Printf("SPLITTER: consensus state does not match. Expected %s Got %s\n",
					hex.EncodeToString(ctpy_bytes), hex.EncodeToString(splitter_packet.PacketData))
				return channeltypes.NewErrorAcknowledgement(fmt.Errorf("consensus state does not match. Expected %s Got %s",
					hex.EncodeToString(ctpy_bytes), hex.EncodeToString(splitter_packet.PacketData)))
			}
		}

		// TODO: Remove this part about accessing the ChannelChainMap. This should be handled by Baton module.
		// Update channel chain map
		cc_map, err := im.GetChannelChainMap(ctx)
		if err != nil {
			fmt.Printf("cannot retrieve channel chain map")
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		// Validate the compare channel AND the base channel
		for i, v := range cc_map.Values {
			if (v.Port == modulePacket.DestinationPort && v.Channel == modulePacket.DestinationChannel) ||
				(v.Port == splitter_packet.SourcePort && v.Channel == splitter_packet.SourceChannel) {
				fmt.Printf("SPLITTER: Successfully reconciled %s/%s to %s/%s", splitter_packet.SourcePort, splitter_packet.SourceChannel,
					modulePacket.DestinationPort, modulePacket.DestinationChannel)
				cc_map.Values[i].Verified = true
			}
		}

		// Set the map
		im.SetChannelChainMap(ctx, &cc_map)
	case types.TYPE_RSRV_REQUEST:
		// packet date should be hash
		channel_id := im.keeper.ReserveChannel(ctx, splitter_packet.PacketData)

		fmt.Printf("SPLITTER: reserving for hash: %s OR %s. channel id %s\n", string(splitter_packet.PacketData),
			hex.EncodeToString(splitter_packet.PacketData),
			channel_id)

		// Send back the response
		// Send back an ack
		rsrv_resp := types.SplitterPacket{
			Type:       types.TYPE_RSRV_RESPONSE,
			DstChannel: channel_id,
		}

		data, err_mar := rsrv_resp.Marshal()
		if err_mar != nil {
			return channeltypes.NewErrorAcknowledgement(errors.New("splitter on recv error"))
		}

		capKey, _ := im.scopedkeeper.GetCapability(ctx, host.ChannelCapabilityPath(modulePacket.DestinationPort, modulePacket.DestinationChannel))
		now := uint64(time.Now().UnixNano())

		// TODO: Determine what the timeout should be
		timeout_t := now + 6*uint64(time.Hour)
		im.keeper.SendPacketBypass(ctx, capKey, modulePacket.DestinationPort, modulePacket.DestinationChannel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, data)
	case types.TYPE_RSRV_RESPONSE:
		fmt.Printf("SPLITTER: reserved channel id %s\n", splitter_packet.DstChannel)
	}

	// this line is used by starport scaffolding # oracle/packet/module/recv
	return ack
}

// OnAcknowledgementPacket implements the IBCModule interface
func (im IBCModule) OnAcknowledgementPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	acknowledgement []byte,
	relayer sdk.AccAddress,
) error {
	var splitter_packet types.SplitterPacket
	err := splitter_packet.Unmarshal(modulePacket.Data)
	if err != nil {
		// An error has occurred. Since we cannot unmarshal, this packet likely belongs to the underlying module
		return im.keeper.GetApp(modulePacket.SourcePort).OnAcknowledgementPacket(ctx, modulePacket, acknowledgement, relayer)
	}

	if splitter_packet.Type == types.TYPE_WRAPPER {
		modulePacket.Data = splitter_packet.PacketData
		modulePacket.SourcePort = splitter_packet.SourcePort
		modulePacket.SourceChannel = splitter_packet.SourceChannel
		modulePacket.DestinationPort = splitter_packet.DstPort
		modulePacket.DestinationChannel = splitter_packet.DstChannel
		return im.keeper.GetApp(modulePacket.SourcePort).OnAcknowledgementPacket(ctx, modulePacket, acknowledgement, relayer)
	}

	return nil
}

// OnTimeoutPacket implements the IBCModule interface
func (im IBCModule) OnTimeoutPacket(
	ctx sdk.Context,
	modulePacket channeltypes.Packet,
	relayer sdk.AccAddress,
) error {
	var splitter_packet types.SplitterPacket
	err := splitter_packet.Unmarshal(modulePacket.Data)
	if err != nil {
		return im.keeper.GetApp(modulePacket.DestinationPort).OnTimeoutPacket(ctx, modulePacket, relayer)
	}

	if splitter_packet.Type == types.TYPE_WRAPPER {
		modulePacket.Data = splitter_packet.PacketData
		modulePacket.SourcePort = splitter_packet.SourcePort
		modulePacket.SourceChannel = splitter_packet.SourceChannel
		modulePacket.DestinationPort = splitter_packet.DstPort
		modulePacket.DestinationChannel = splitter_packet.DstChannel
		return im.keeper.GetApp(modulePacket.DestinationPort).OnTimeoutPacket(ctx, modulePacket, relayer)
	}

	return nil
}

// NOP for Splitter module
func (im IBCModule) Process(ctx sdk.Context, msg interface{}) error {
	return nil
}
