package keeper

import (
	"fmt"

	"baton/x/splitter/types"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"

	batonkeeper "baton/x/baton/keeper"

	porttypes "github.com/cosmos/ibc-go/v7/modules/core/05-port/types"
)

type (
	Keeper struct {
		cdc        codec.BinaryCodec
		storeKey   storetypes.StoreKey
		memKey     storetypes.StoreKey
		paramstore paramtypes.Subspace

		clientKeeper     types.ClientKeeper
		channelKeeper    types.ChannelKeeper
		connectionKeeper types.ConnectionKeeper
		portKeeper       types.PortKeeper
		scopedKeeper     exported.ScopedKeeper
		batonKeeper      *batonkeeper.Keeper

		// Middleware
		app                map[string]porttypes.IBCModule
		splitter_ratio_num int32
		splitter_ratio_den int32

		query    func(abci.RequestQuery) abci.ResponseQuery
		registry codectypes.InterfaceRegistry
	}
)

func NewKeeper(
	cdc codec.BinaryCodec,
	storeKey,
	memKey storetypes.StoreKey,
	ps paramtypes.Subspace,
	clientKeeper types.ClientKeeper,
	channelKeeper types.ChannelKeeper,
	connectionKeeper types.ConnectionKeeper,
	portKeeper types.PortKeeper,
	scopedKeeper exported.ScopedKeeper,
	batonKeeper *batonkeeper.Keeper,
	app map[string]porttypes.IBCModule,
	queryServer func(abci.RequestQuery) abci.ResponseQuery,
	registry codectypes.InterfaceRegistry,
) *Keeper {
	// set KeyTable if it has not already been set
	if !ps.HasKeyTable() {
		ps = ps.WithKeyTable(types.ParamKeyTable())
	}

	return &Keeper{
		cdc:                cdc,
		storeKey:           storeKey,
		memKey:             memKey,
		paramstore:         ps,
		app:                app,
		clientKeeper:       clientKeeper,
		channelKeeper:      channelKeeper,
		connectionKeeper:   connectionKeeper,
		portKeeper:         portKeeper,
		query:              queryServer,
		registry:           registry,
		scopedKeeper:       scopedKeeper,
		batonKeeper:        batonKeeper,
		splitter_ratio_num: 1,
		splitter_ratio_den: 2,
	}
}

// GetSelfConsensusState get's this chain's consensus state
func (k Keeper) GetSelfConsensusState(ctx sdk.Context, height exported.Height) (exported.ConsensusState, error) {
	return k.clientKeeper.GetSelfConsensusState(ctx, height)
}

// GetCurrentCounterparyConsensusState gets the most recently seen consensus state of a counter party. Must be at least
// after OpenChanAck.
func (k Keeper) GetCurrentCounterparyConsensusState(ctx sdk.Context, port string, channel string) (exported.ConsensusState, uint64, error) {
	return k.channelKeeper.GetCurrentCounterparyConsensusState(ctx, port, channel)
}

// ReserveChannel reserves a channel
func (k Keeper) ReserveChannel(ctx sdk.Context, hash []byte) string {
	channel_id := k.channelKeeper.GenerateChannelIdentifier(ctx, "")
	store := ctx.KVStore(k.channelKeeper.GetStoreKey())
	store.Set(host.ChannelReserveKey(channel_id), hash)

	return channel_id
}

// Return the store for the splitter
func (k Keeper) CallQuery(req *abci.RequestQuery) abci.ResponseQuery {
	return k.query(*req)
}

// Returns the interface registry for the main app
func (k Keeper) InterfaceRegistry() codectypes.InterfaceRegistry {
	return k.registry
}

// Return the store for the splitter
func (k Keeper) GetStore(ctx sdk.Context) storetypes.KVStore {
	return ctx.KVStore(k.storeKey)
}

// Returns the value in the splitter's store for the given port and channel.
// returns nil if no value exists.
func (k Keeper) GetPortChannelStore(ctx sdk.Context, port string, channel string) []byte {
	store := k.GetStore(ctx)
	key_str := fmt.Sprintf("%s/%s", port, channel)
	return store.Get([]byte(key_str))
}

// Sets the value in the splitter's store for the given port and channel.
func (k Keeper) SetPortChannelStore(ctx sdk.Context, port string, channel string, val []byte) {
	store := k.GetStore(ctx)
	key_str := fmt.Sprintf("%s/%s", port, channel)
	store.Set([]byte(key_str), val)
}

// ----------------------------------------------------------------------------
// IBC Keeper Logic
// ----------------------------------------------------------------------------

func (k Keeper) GetChannelStore(ctx sdk.Context) sdk.KVStore {
	return ctx.KVStore(k.channelKeeper.GetStoreKey())
}

func (k Keeper) GetApp(appname string) porttypes.IBCModule {
	a, found := k.app[appname]
	if !found {
		return nil
	}
	return a
}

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

// GetAppVersion gets the version for the specified channel.
func (k Keeper) GetAppVersion(ctx sdk.Context, portID, channelID string) (string, bool) {
	channel, found := k.channelKeeper.GetChannel(ctx, portID, channelID)
	if !found {
		return "", false
	}

	return channel.Version, true
}

// Set the endpoints for a chain/channel mapping
func (k Keeper) ReconcileChannelEndpoints(ctx sdk.Context, base_channel, cmp_channel, port string) error {
	return k.batonKeeper.ReconcileChannelEndpoints(ctx, base_channel, cmp_channel, port)
}
