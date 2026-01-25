package keeper

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"
	tmclient "github.com/cosmos/ibc-go/v7/modules/light-clients/07-tendermint"

	"github.com/sdavidson1177/baton/x/router/types"
)

type (
	Keeper struct {
		cdc        codec.BinaryCodec
		storeKey   storetypes.StoreKey
		memKey     storetypes.StoreKey
		paramstore paramtypes.Subspace

		clientKeeper     types.ClientKeeper
		connectionKeeper types.ConnectionKeeper
		channelKeeper    types.ChannelKeeper
		portKeeper       types.PortKeeper
		scopedKeeper     exported.ScopedKeeper
		query            func(abci.RequestQuery) abci.ResponseQuery
		registry         codectypes.InterfaceRegistry
	}
)

func NewKeeper(
	cdc codec.BinaryCodec,
	storeKey,
	memKey storetypes.StoreKey,
	ps paramtypes.Subspace,
	clientKeeper types.ClientKeeper,
	connectionKeeper types.ConnectionKeeper,
	channelKeeper types.ChannelKeeper,
	portKeeper types.PortKeeper,
	scopedKeeper exported.ScopedKeeper,
	queryServer func(abci.RequestQuery) abci.ResponseQuery,
	registry codectypes.InterfaceRegistry,

) *Keeper {
	// set KeyTable if it has not already been set
	if !ps.HasKeyTable() {
		ps = ps.WithKeyTable(types.ParamKeyTable())
	}

	return &Keeper{
		cdc:        cdc,
		storeKey:   storeKey,
		memKey:     memKey,
		paramstore: ps,

		clientKeeper:     clientKeeper,
		connectionKeeper: connectionKeeper,
		channelKeeper:    channelKeeper,
		portKeeper:       portKeeper,
		scopedKeeper:     scopedKeeper,
		query:            queryServer,
		registry:         registry,
	}
}

// ----------------------------------------------------------------------------
// IBC Keeper Logic
// ----------------------------------------------------------------------------

// ChanCloseInit defines a wrapper function for the channel Keeper's function.
func (k Keeper) ChanCloseInit(ctx sdk.Context, portID, channelID string) error {
	capName := host.ChannelCapabilityPath(portID, channelID)
	chanCap, ok := k.scopedKeeper.GetCapability(ctx, capName)
	if !ok {
		return sdkerrors.Wrapf(channeltypes.ErrChannelCapabilityNotFound, "could not retrieve channel capability at: %s", capName)
	}
	return k.channelKeeper.ChanCloseInit(ctx, portID, channelID, chanCap)
}

// IsBound checks if the IBC app module is already bound to the desired port
func (k Keeper) IsBound(ctx sdk.Context, portID string) bool {
	_, ok := k.scopedKeeper.GetCapability(ctx, host.PortPath(portID))
	return ok
}

// BindPort defines a wrapper function for the port Keeper's function in
// order to expose it to module's InitGenesis function
func (k Keeper) BindPort(ctx sdk.Context, portID string) error {
	cap := k.portKeeper.BindPort(ctx, portID)
	return k.ClaimCapability(ctx, cap, host.PortPath(portID))
}

// GetPort returns the portID for the IBC app module. Used in ExportGenesis
func (k Keeper) GetPort(ctx sdk.Context) string {
	store := ctx.KVStore(k.storeKey)
	return string(store.Get(types.PortKey))
}

// SetPort sets the portID for the IBC app module. Used in InitGenesis
func (k Keeper) SetPort(ctx sdk.Context, portID string) {
	store := ctx.KVStore(k.storeKey)
	store.Set(types.PortKey, []byte(portID))
}

// AuthenticateCapability wraps the scopedKeeper's AuthenticateCapability function
func (k Keeper) AuthenticateCapability(ctx sdk.Context, cap *capabilitytypes.Capability, name string) bool {
	return k.scopedKeeper.AuthenticateCapability(ctx, cap, name)
}

// ClaimCapability allows the IBC app module to claim a capability that core IBC
// passes to it
func (k Keeper) ClaimCapability(ctx sdk.Context, cap *capabilitytypes.Capability, name string) error {
	return k.scopedKeeper.ClaimCapability(ctx, cap, name)
}

func (k Keeper) Logger(ctx sdk.Context) log.Logger {
	return ctx.Logger().With("module", fmt.Sprintf("x/%s", types.ModuleName))
}

// GetStore returns the store for the routing module
func (k Keeper) GetStore(ctx sdk.Context) storetypes.KVStore {
	return ctx.KVStore(k.storeKey)
}

// Get the hash of a chain id. This is used for indexing the flood table
func (k Keeper) hashChainID(ctx sdk.Context, chain_id string) ([32]byte, error) {
	if chain_id == "" {
		return [32]byte{}, errors.New("empty chain ID")
	}

	return sha256.Sum256([]byte(chain_id)), nil
}

// GetChannelList returns the list of channels
func (k Keeper) GetChannelList(ctx sdk.Context) (types.ChannelList, error) {
	store := k.GetStore(ctx)

	// Get the routing table
	channel_list_bytes := store.Get(types.ChannelListKey())
	var channel_list types.ChannelList
	if channel_list_bytes == nil {
		channel_list = types.ChannelList{}
	} else {
		if err := channel_list.Unmarshal(channel_list_bytes); err != nil {
			return types.ChannelList{}, err
		}
	}

	return channel_list, nil
}

// SetChannelList sets the list of channels
func (k Keeper) SetChannelList(ctx sdk.Context, channel_list *types.ChannelList) error {
	store := k.GetStore(ctx)

	// Marshal and Store
	res, err := channel_list.Marshal()
	if err != nil {
		return err
	}
	store.Set(types.ChannelListKey(), res)

	return nil
}

// GetFloodTableIndex gets the flood table index
func (k Keeper) GetFloodTableIndex(ctx sdk.Context) (types.FloodTableIndex, error) {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	i_bytes := store.Get(types.FloodIndexKey())
	var i types.FloodTableIndex
	if i_bytes == nil {
		i = types.FloodTableIndex{}
	} else {
		if err := cdc.Unmarshal(i_bytes, &i); err != nil {
			return types.FloodTableIndex{}, err
		}
	}

	return i, nil
}

// SetFloodTableIndex sets the flood table index
func (k Keeper) SetFloodTableIndex(ctx sdk.Context, index *types.FloodTableIndex) error {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	// Marshal and Store
	res, err := cdc.Marshal(index)
	if err != nil {
		fmt.Printf("CROUTER: Problem marshalling: %s\n", err.Error())
		return err
	}
	store.Set(types.FloodIndexKey(), res)
	return nil
}

// GetFloodTableEntry gets the flood table entry
func (k Keeper) GetFloodTableEntry(ctx sdk.Context, chain_id string) (types.FloodMsg, error) {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	re_bytes := store.Get(types.FloodEntryKey(chain_id))
	var re types.FloodMsg
	if re_bytes == nil {
		re = types.FloodMsg{}
	} else {
		if err := cdc.Unmarshal(re_bytes, &re); err != nil {
			return types.FloodMsg{}, err
		}
	}

	return re, nil
}

// SetFloodTableEntry sets the flood table entry
func (k Keeper) SetFloodTableEntry(ctx sdk.Context, re *types.FloodMsg) error {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	cid := re.RouterEntry.GetChainId()

	res, err := cdc.Marshal(re)
	if err != nil {
		fmt.Printf("CROUTER: Problem marshalling: %s\n", err.Error())
		return err
	}

	// Update flood table index if necessary
	index, err := k.GetFloodTableIndex(ctx)
	if err != nil {
		return err
	}

	entry_added := false

	for _, index_e := range index.GetRouterEntries() {
		if cid == index_e {
			entry_added = true
			break
		}
	}

	if !entry_added {
		index.RouterEntries = append(index.RouterEntries, cid)
		if err := k.SetFloodTableIndex(ctx, &index); err != nil {
			return err
		}
	}

	// Store
	store.Set(types.FloodEntryKey(cid), res)
	return nil
}

// GetFloodTable returns the flood table
func (k Keeper) GetFloodTable(ctx sdk.Context) (types.FloodTable, error) {
	flood_table := types.FloodTable{
		RouterEntries: make([]*types.FloodMsg, 0),
	}

	// Get the index
	index, err := k.GetFloodTableIndex(ctx)
	if err != nil {
		return flood_table, err
	}

	for _, ie := range index.RouterEntries {
		re := &types.FloodMsg{}
		*re, err = k.GetFloodTableEntry(ctx, ie)
		if err != nil {
			return types.FloodTable{}, err
		}

		flood_table.RouterEntries = append(flood_table.RouterEntries, re)
	}

	return flood_table, nil
}

// SetFloodTable sets the flood table
func (k Keeper) SetFloodTable(ctx sdk.Context, rt *types.FloodTable) error {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	// Marshal and Store
	res, err := cdc.Marshal(rt)
	if err != nil {
		fmt.Printf("CROUTER: Problem marshalling: %s\n", err.Error())
		return err
	}
	store.Set(types.FloodTableKey(), res)
	return nil
}

// GetRoutingEntry returns an entry from the routing table
func (k Keeper) GetRoutingEntry(ctx sdk.Context, chain_id string) (types.VertexMin, error) {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	re_bytes := store.Get(types.RoutingEntryKey(chain_id))
	var re types.VertexMin
	if re_bytes == nil {
		re = types.VertexMin{}
	} else {
		if err := cdc.Unmarshal(re_bytes, &re); err != nil {
			return types.VertexMin{}, err
		}
	}

	return re, nil
}

// SetRoutingEntry sets an entry in the routing table
func (k Keeper) SetRoutingEntry(ctx sdk.Context, re *types.VertexMin) error {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	cid := re.Value // Chain ID

	res, err := cdc.Marshal(re)
	if err != nil {
		fmt.Printf("CROUTER: Problem marshalling: %s\n", err.Error())
		return err
	}

	// Assume the flood table index was updated already when receiving the
	// corresponding flood message.

	// Store
	fmt.Printf("Saving routing entry for %s as %v\n", cid, *re)
	store.Set(types.RoutingEntryKey(cid), res)
	return nil
}

// SetPathDistanceEntry sets the tracker for the distance from this chain to another chain
func (k Keeper) SetPathDistanceEntry(ctx sdk.Context, pd *types.PathDistanceEntry) error {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())
	cid := pd.Value // Chain ID

	res, err := cdc.Marshal(pd)
	if err != nil {
		fmt.Printf("CROUTER: Problem marshalling: %s\n", err.Error())
		return err
	}

	// Assume the flood table index was updated already when receiving the
	// corresponding flood message.

	// Store
	fmt.Printf("Saving routing entry for %s as %v\n", cid, *pd)
	store.Set(types.RoutingEntryKey(cid), res)
	return nil
}

// GetPathDistanceEntry gets the tracker for the distance from this chain to another chain
func (k Keeper) GetPathDistanceTable(ctx sdk.Context, chain_id string) (types.PathDistanceEntry, error) {
	store := k.GetStore(ctx)
	cdc := codec.NewProtoCodec(k.InterfaceRegistry())

	re_bytes := store.Get(types.PathDistanceEntryKey(chain_id))
	var re types.PathDistanceEntry
	if re_bytes == nil {
		re = types.PathDistanceEntry{}
	} else {
		if err := cdc.Unmarshal(re_bytes, &re); err != nil {
			return types.PathDistanceEntry{}, err
		}
	}

	return re, nil
}

// GetRoutingTable returns the routing table
func (k Keeper) GetRoutingTable(ctx sdk.Context) (types.RoutingTable, error) {
	routing_table := types.RoutingTable{
		Vertexes: make([]*types.VertexMin, 0),
	}

	// Get the index
	index, err := k.GetFloodTableIndex(ctx)
	if err != nil {
		return routing_table, err
	}

	for _, ie := range index.RouterEntries {
		re := &types.VertexMin{}
		*re, err = k.GetRoutingEntry(ctx, ie)
		if err != nil {
			fmt.Printf("ERROR: Could not get routing entry for %s\n", ie)
			return types.RoutingTable{}, err
		}
		fmt.Printf("Got routing entry for %s as %v\n", ie, *re)

		routing_table.Vertexes = append(routing_table.Vertexes, re)
	}

	return routing_table, nil
}

// SetRoutingTable sets the routing table
func (k Keeper) SetRoutingTable(ctx sdk.Context, rt *types.RoutingTable) error {
	defer func() {
		if err := recover(); err != nil {
			k.Logger(ctx).Error(fmt.Sprintf("DIJK: set routing table panic occurred: %v\n", err))
		}
	}()

	store := k.GetStore(ctx)

	// Marshal and Store
	res, err := rt.Marshal()
	if err != nil {
		return err
	}
	store.Set(types.RoutingTableKey(), res)

	return nil
}

// Query abci
func (k Keeper) CallQuery(req *abci.RequestQuery) abci.ResponseQuery {
	return k.query(*req)
}

// Returns the interface registry for the main app
func (k Keeper) InterfaceRegistry() codectypes.InterfaceRegistry {
	return k.registry
}

// SetClientHeight stores the client height for later
func (k Keeper) SetClientHeight(ctx sdk.Context, port string, channel string) (exported.Height, error) {
	this_chan, found := k.channelKeeper.GetChannel(ctx, port, channel)
	if !found {
		fmt.Printf("VERIFY: channel not found\n")
		return &clienttypes.Height{}, errors.New("channel not found")
	}

	conn, found := k.connectionKeeper.GetConnection(ctx, this_chan.ConnectionHops[0])
	if !found {
		fmt.Printf("VERIFY: client error: %s\n", "connection not found")
		return &clienttypes.Height{}, errors.New("connection not found")
	}

	client, found := k.clientKeeper.GetClientState(ctx, conn.ClientId)
	if !found {
		fmt.Printf("VERIFY: client error: %s\n", "client not found")
		return &clienttypes.Height{}, errors.New("client not found")
	}

	tm_client, ok := client.(*tmclient.ClientState)
	if !ok {
		fmt.Printf("VERIFY: cannot retreive client state\n")
		return &clienttypes.Height{}, errors.New("cannot retreive client state")
	}

	ch := tm_client.GetLatestHeight()
	tm_ch := &clienttypes.Height{
		RevisionNumber: ch.GetRevisionNumber(),
		RevisionHeight: ch.GetRevisionHeight(),
	}

	fmt.Printf("VERIFY: Storing height %v\n", tm_ch.String())

	tm_ch_bytes, err := tm_ch.Marshal()
	if err != nil {
		fmt.Printf("VERIFY: client error: %s\n", err.Error())
		return &clienttypes.Height{}, err
	}

	store := k.GetStore(ctx)
	store.Set(types.LastClientHeight(conn.ClientId), tm_ch_bytes)

	return tm_ch, nil
}

// GetClientHeight gets the last client height
func (k Keeper) GetClientHeight(ctx sdk.Context, port string, channel string) (clienttypes.Height, error) {
	this_chan, found := k.channelKeeper.GetChannel(ctx, port, channel)
	if !found {
		return clienttypes.Height{}, errors.New("channel not found")
	}

	conn, found := k.connectionKeeper.GetConnection(ctx, this_chan.ConnectionHops[0])
	if !found {
		fmt.Printf("VERIFY: client error: %s\n", "connection not found")
		return clienttypes.Height{}, errors.New("connection not found")
	}

	store := k.GetStore(ctx)
	tm_ch_bytes := store.Get(types.LastClientHeight(conn.ClientId))

	if tm_ch_bytes == nil {
		return clienttypes.Height{}, errors.New("height not found")
	}

	tm_ch := &clienttypes.Height{}

	err := tm_ch.Unmarshal(tm_ch_bytes)
	if err != nil {
		return clienttypes.Height{}, err
	}

	return *tm_ch, nil
}

// IncrementFloodSeq increments sequence number for flooding
func (k Keeper) IncrementFloodSeq(ctx sdk.Context) uint64 {
	store := k.GetStore(ctx)
	seq := store.Get(types.FloodSeqKey())
	if seq == nil {
		// sequence number does not exist
		store.Set(types.FloodSeqKey(), sdk.Uint64ToBigEndian(1))
		return 1
	}

	seq_new := sdk.BigEndianToUint64(seq) + 1
	store.Set(types.FloodSeqKey(), sdk.Uint64ToBigEndian(seq_new))

	return seq_new
}

// GetFloodSeq gets sequence number for flooding
func (k Keeper) GetFloodSeq(ctx sdk.Context) uint64 {
	store := k.GetStore(ctx)
	seq := store.Get(types.FloodSeqKey())
	if seq == nil {
		// sequence number does not exist
		return 0
	}

	return sdk.BigEndianToUint64(seq)
}

func (k Keeper) GetThisClientHeight(ctx sdk.Context, port string, channel string) exported.Height {
	this_chan, found := k.channelKeeper.GetChannel(ctx, port, channel)
	if !found {
		return clienttypes.Height{}
	}

	conn, found := k.connectionKeeper.GetConnection(ctx, this_chan.ConnectionHops[0])
	if !found {
		fmt.Printf("VERIFY: client error: %s\n", "connection not found")
		return clienttypes.Height{}
	}

	client, found := k.clientKeeper.GetClientState(ctx, conn.ClientId)
	if !found {
		fmt.Printf("VERIFY: client error: %s\n", "client not found")
		return clienttypes.Height{}
	}

	return client.GetLatestHeight()
}

// Sets a channel to be either active or inactive. Router will only send message on active channels.
// Deactivated channels are still present and can be utilized manually.
func (k Keeper) SetChannelStatus(ctx sdk.Context, channel string, active bool) error {
	fmt.Printf("LINK: Setting channel %s status to %v\n", channel, active)

	cl, err := k.GetChannelList(ctx)
	if err != nil {
		return err
	}

	ce_i := -1
	for i, c := range cl.Channels {
		if c.ChannelId == channel {
			ce_i = i
			break
		}
	}

	if ce_i == -1 {
		return fmt.Errorf("channel %s not found", channel)
	}

	if cl.Channels[ce_i].Active != active {
		cl.Channels[ce_i].Active = active
		k.SetChannelList(ctx, &cl)
	}

	return nil
}

// Flips a channel status from active to inactive or vice versa. Router will only
// send message on active channels. Deactivated channels are still present and
// can be utilized manually.
func (k Keeper) FlipChannelStatus(ctx sdk.Context, channel string) error {
	cl, err := k.GetChannelList(ctx)
	if err != nil {
		return err
	}

	ce_i := -1
	for i, c := range cl.Channels {
		if c.ChannelId == channel {
			ce_i = i
			break
		}
	}

	if ce_i == -1 {
		return fmt.Errorf("channel %s not found", channel)
	}

	cl.Channels[ce_i].Active = !cl.Channels[ce_i].Active

	// Tell neighbour to flip channel
	var update_channel_msg types.UpdateChannelStatus
	if cl.Channels[ce_i].Active {
		update_channel_msg.Status = types.STATUS_UP
	} else {
		update_channel_msg.Status = types.STATUS_DOWN
	}

	packet := types.RouterPacketData{
		Packet: &types.RouterPacketData_UpdateChannelMsg{
			UpdateChannelMsg: &update_channel_msg,
		},
	}

	packet_bytes, err := packet.Marshal()
	if err != nil {
		return errors.New("cannot marshal update channel message")
	}

	cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(types.PortID, channel))
	if !found {
		fmt.Printf("VERIFY: Cannot find scoped keeper for channel %s/%s\n", types.PortID, channel)
		return fmt.Errorf("cannot find scoped keeper for channel %s/%s", types.PortID, channel)
	}

	// Now update and send
	k.SetChannelList(ctx, &cl)
	timeout_t := uint64(ctx.BlockTime().UnixNano()) + 8*uint64(time.Hour)
	k.channelKeeper.SendPacket(ctx, cap, types.PortID, channel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, packet_bytes)

	return nil
}
