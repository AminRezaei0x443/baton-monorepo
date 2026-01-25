package keeper

import (
	"github.com/sdavidson1177/baton/x/router/types"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"
)

func (k Keeper) GetConnLatestConsensusState(ctx sdk.Context, connection_id string) (exported.ConsensusState, error) {
	conn, found := k.connectionKeeper.GetConnection(ctx, connection_id)
	if !found {
		return nil, fmt.Errorf("cannot find connection %s", connection_id)
	}

	cons_state, found := k.clientKeeper.GetLatestClientConsensusState(ctx, conn.GetClientID())
	if !found {
		return nil, fmt.Errorf("cannot find client %s", conn.GetClientID())
	}

	return cons_state, nil
}

// Configure sends a message to all neighbours to configure this router
func (k Keeper) Configure(ctx sdk.Context, msg *types.ConfigureMsg) error {
	// Get list of channels
	channel_list, err := k.GetChannelList(ctx)
	if err != nil {
		return err
	}

	if msg.Status == 1 {
		connections := k.connectionKeeper.GetAllConnections(ctx)
		for _, c := range connections {
			client, _ := k.clientKeeper.GetClientState(ctx, c.ClientId)
			tm_client, ok := client.(*tmclient.ClientState)
			if ok && tm_client.ChainId == msg.FloodMsg.RouterEntry.ChainId {
				h := client.GetLatestHeight()
				msg.RevisionHeight = h.GetRevisionHeight()
				msg.RevisionNumber = h.GetRevisionNumber()
				break
			}
		}
	}

	packet := types.RouterPacketData{
		Packet: &types.RouterPacketData_ConfigureMsg{
			ConfigureMsg: msg,
		},
	}

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	packet_bytes, _ := cdc.Marshal(&packet)

	// Send the message to all other channels
	for _, send_channel := range channel_list.Channels {
		if !send_channel.Active {
			continue
		}

		fmt.Printf("CONFIG: Sending on %s/%s\n", send_channel.Port, send_channel.ChannelId)

		cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(send_channel.Port, send_channel.ChannelId))
		if !found {
			fmt.Printf("CONFIG: Cannot find scoped keeper for channel %s/%s\n", send_channel.Port, send_channel.ChannelId)
			continue
		}

		timeout_t := uint64(ctx.BlockTime().UnixNano()) + 8*uint64(time.Hour)
		k.channelKeeper.SendPacket(ctx, cap, send_channel.Port, send_channel.ChannelId, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, packet_bytes)
	}

	// Increment flood sequence number
	k.IncrementFloodSeq(ctx)

	return nil
}

// FloodMsgOnlyOnChannel floods the given message only on given channel.
func (k Keeper) FloodMsgOnlyOnChannel(ctx sdk.Context, channel_id string, msg *types.FloodMsg) error {
	// Get list of channels
	channel_list, err := k.GetChannelList(ctx)
	if err != nil {
		return err
	}

	packet := types.RouterPacketData{
		Packet: &types.RouterPacketData_FloodPacket{
			FloodPacket: msg,
		},
	}

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	packet_bytes, _ := cdc.Marshal(&packet)

	// Send the message to all other channels
	for _, send_channel := range channel_list.Channels {
		if send_channel.ChannelId == channel_id && send_channel.Active {
			fmt.Printf("VERIFY: Sending on %s/%s\n", send_channel.Port, send_channel.ChannelId)

			cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(send_channel.Port, send_channel.ChannelId))
			if !found {
				fmt.Printf("VERIFY: Cannot find scoped keeper for channel %s/%s\n", send_channel.Port, send_channel.ChannelId)
				continue
			}

			timeout_t := uint64(ctx.BlockTime().UnixNano()) + 8*uint64(time.Hour)
			k.channelKeeper.SendPacket(ctx, cap, send_channel.Port, send_channel.ChannelId, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, packet_bytes)

			break
		}
	}

	// Increment flood sequence number
	k.IncrementFloodSeq(ctx)

	return nil
}

// FloodMsg floods the given message on all channel EXCEPT the given channel. That is, we assume that
// the message was received on the given channel_id.
func (k Keeper) FloodMsg(ctx sdk.Context, channel_id string, msg *types.FloodMsg) error {
	// Get list of channels
	channel_list, err := k.GetChannelList(ctx)
	if err != nil {
		return err
	}

	packet := types.RouterPacketData{
		Packet: &types.RouterPacketData_FloodPacket{
			FloodPacket: msg,
		},
	}

	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	packet_bytes, _ := cdc.Marshal(&packet)

	// Send the message to all other channels
	for _, send_channel := range channel_list.Channels {
		if send_channel.ChannelId != channel_id && send_channel.Active {
			fmt.Printf("VERIFY: Sending on %s/%s\n", send_channel.Port, send_channel.ChannelId)

			cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(send_channel.Port, send_channel.ChannelId))
			if !found {
				fmt.Printf("VERIFY: Cannot find scoped keeper for channel %s/%s\n", send_channel.Port, send_channel.ChannelId)
				continue
			}

			timeout_t := uint64(ctx.BlockTime().UnixNano()) + 8*uint64(time.Hour)
			k.channelKeeper.SendPacket(ctx, cap, send_channel.Port, send_channel.ChannelId, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, packet_bytes)
		}
	}

	// Increment flood sequence number
	k.IncrementFloodSeq(ctx)

	return nil
}

// NewerHeight:
// returns 0 if equal, 1 if incoming > other and -1 if incoming < other
func (k Keeper) NewerHeight(incoming *clienttypes.Height, other *clienttypes.Height) int32 {
	if incoming.RevisionHeight > other.RevisionHeight {
		return 1
	} else if incoming.RevisionHeight < other.RevisionHeight {
		return -1
	}

	if incoming.RevisionNumber > other.RevisionNumber {
		return 1
	} else if incoming.RevisionNumber < other.RevisionNumber {
		return -1
	}

	return 0
}

// SameNeighbours returns true iff both slices contain
// the same elements. Returns the sort merged slice
func SameNeighbours(n1 []string, n2 []string) (bool, []string) {
	// slices must be sorted
	sort_merge := func(slice_1 []string, slice_2 []string) []string {
		len_1, len_2 := len(slice_1), len(slice_2)
		retval := make([]string, 0)
		i, j := 0, 0

		for i < len_1 && j < len_2 {
			if strings.Compare(slice_1[i], slice_2[j]) < 0 {
				retval = append(retval, slice_1[i])
				i++
			} else if strings.Compare(slice_1[i], slice_2[j]) > 0 {
				retval = append(retval, slice_2[j])
				j++
			} else {
				retval = append(retval, slice_1[i])
				i++
				j++
			}
		}

		if i < len_1 {
			retval = append(retval, slice_1[i:]...)
		} else if j < len_2 {
			retval = append(retval, slice_2[j:]...)
		}

		return retval
	}

	sort.Slice(n1, func(i, j int) bool {
		return strings.Compare(n1[i], n1[j]) < 0
	})

	sort.Slice(n2, func(i, j int) bool {
		return strings.Compare(n2[i], n2[j]) < 0
	})

	if len(n1) != len(n2) {
		return false, sort_merge(n1, n2)
	}

	for i := range n1 {
		if n1[i] != n2[i] {
			return false, sort_merge(n1, n2)
		}
	}

	return true, n1
}

// UpdateFloodTable update's this chain's routing table with the given flood message.
func (k Keeper) UpdateFloodTable(ctx sdk.Context, msg *types.FloodMsg) error {
	// Create a condenced version of the flood message
	msg_minimal := &types.FloodMsg{
		RouterEntry:       msg.RouterEntry,
		NeighbourChainIds: msg.NeighbourChainIds,
	}

	msg_minimal.RouterEntry.Policies = nil

	// Save
	if err := k.SetFloodTableEntry(ctx, msg_minimal); err != nil {
		return err
	}

	return nil
}
