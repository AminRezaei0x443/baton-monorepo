package keeper

import (
	"errors"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"

	"baton/x/baton/types"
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
		cdc:              cdc,
		storeKey:         storeKey,
		memKey:           memKey,
		paramstore:       ps,
		clientKeeper:     clientKeeper,
		connectionKeeper: connectionKeeper,
		channelKeeper:    channelKeeper,
		portKeeper:       portKeeper,
		scopedKeeper:     scopedKeeper,
		query:            queryServer,
		registry:         registry,
	}
}

func (k Keeper) Logger(ctx sdk.Context) log.Logger {
	return ctx.Logger().With("module", fmt.Sprintf("x/%s", types.ModuleName))
}

func (k Keeper) getStore(ctx sdk.Context) storetypes.KVStore {
	return ctx.KVStore(k.storeKey)
}

func (k Keeper) getVersionOfChannel(ctx sdk.Context, channel_id, port string) (string, error) {
	ch, found := k.channelKeeper.GetChannel(ctx, port, channel_id)
	if !found {
		return "", errors.New("channel not found")
	}

	return ch.GetVersion(), nil
}

func (k Keeper) GetChannelRequestSeq(ctx sdk.Context) uint64 {
	store := k.getStore(ctx)

	seq := store.Get(types.KeyChannelRequestSeq())
	if seq == nil {
		return 0
	}

	return sdk.BigEndianToUint64(seq)
}

func (k Keeper) SetChannelRequestSeq(ctx sdk.Context, value uint64) {
	store := k.getStore(ctx)

	value_bz := sdk.Uint64ToBigEndian(value)
	store.Set(types.KeyChannelRequestSeq(), value_bz)
}

func (k Keeper) GetChannelRequest(ctx sdk.Context, index uint64) (types.MsgChannelRequest, error) {
	store := k.getStore(ctx)

	cr_bz := store.Get(types.KeyChannelRequest(index))
	if cr_bz == nil {
		return types.MsgChannelRequest{}, errors.New("no channel request")
	}

	var cr types.MsgChannelRequest
	if err := cr.Unmarshal(cr_bz); err != nil {
		return types.MsgChannelRequest{}, errors.New("no channel request")
	}

	return cr, nil
}

func (k Keeper) SetChannelRequest(ctx sdk.Context, index uint64, cr *types.MsgChannelRequest) error {
	store := k.getStore(ctx)

	cr_bz, err := cr.Marshal()
	if err != nil {
		return err
	}

	store.Set(types.KeyChannelRequest(index), cr_bz)
	return nil
}

func (k Keeper) GetChainLookupSeq(ctx sdk.Context, chain_id, port string) uint64 {
	store := k.getStore(ctx)

	seq := store.Get(types.KeyChainLookupSeq(chain_id, port))
	if seq == nil {
		return 0
	}

	return sdk.BigEndianToUint64(seq)
}

func (k Keeper) SetChainLookupSeq(ctx sdk.Context, chain_id, port string, value uint64) {
	store := k.getStore(ctx)

	value_bz := sdk.Uint64ToBigEndian(value)
	store.Set(types.KeyChainLookupSeq(chain_id, port), value_bz)
}

func (k Keeper) SetChannelMapping(ctx sdk.Context, channel_id, port string, mapping *types.ChainMapping) error {
	store := k.getStore(ctx)

	mapping_bz, err := mapping.Marshal()
	if err != nil {
		return err
	}

	store.Set(types.KeyChannelChainMapping(channel_id), mapping_bz)
	if port != "" && mapping.GetChainIDs() != nil && len(mapping.GetChainIDs()) > 0 {
		seq := k.GetChainLookupSeq(ctx, mapping.GetChainIDs()[len(mapping.GetChainIDs())-1], port) + 1
		k.SetChainLookupSeq(ctx, mapping.GetChainIDs()[len(mapping.GetChainIDs())-1], port, seq)

		store.Set(types.KeyChainLookup(mapping.ChainIDs[len(mapping.ChainIDs)-1], port, seq), mapping_bz)
	}
	return nil
}

func (k Keeper) GetChannelMapping(ctx sdk.Context, channel_id, port string) (types.ChainMapping, error) {
	store := k.getStore(ctx)

	var mapping types.ChainMapping

	mapping_bz := store.Get(types.KeyChannelChainMapping(channel_id))

	if mapping_bz == nil {
		return types.ChainMapping{}, errors.New("no mapping found")
	}

	if err := mapping.Unmarshal(mapping_bz); err != nil {
		return types.ChainMapping{}, errors.New("unmarshalling error")
	}

	return mapping, nil
}

func (k Keeper) ReconcileChannelEndpoints(ctx sdk.Context, base_channel, cmp_channel, port string) error {
	base_mapping, err := k.GetChannelMapping(ctx, base_channel, port)
	if err != nil {
		// Base mapping does not exist. Cannot continue
		return err
	}

	cmp_mapping, err := k.GetChannelMapping(ctx, cmp_channel, port)
	if err != nil {
		// Comparison mapping does not exist. Must create this mapping
		cmp_mapping.ID = cmp_channel

		channel_end, found := k.channelKeeper.GetChannel(ctx, port, cmp_channel)
		if !found {
			// comparison channel does not exist
			return errors.New("cannot find comparison channel")
		}

		cmp_mapping.Policy = channel_end.GetVersion()
		cmp_mapping.ChainIDs = make([]string, len(channel_end.GetConnectionHops())+1)
		cmp_mapping.GetChainIDs()[0] = base_mapping.GetChainIDs()[0]
	}

	cmp_mapping.GetChainIDs()[len(cmp_mapping.GetChainIDs())-1] = base_mapping.GetChainIDs()[len(base_mapping.GetChainIDs())-1]

	return k.SetChannelMapping(ctx, cmp_channel, port, &cmp_mapping)
}

func (k Keeper) GetAvailableChains(ctx sdk.Context) (types.ChainList, error) {
	store := k.getStore(ctx)

	chains_bz := store.Get(types.KeyChainsAvailable())
	if chains_bz == nil {
		return types.ChainList{}, errors.New("cannot find chains")
	}

	var chains types.ChainList
	if err := chains.Unmarshal(chains_bz); err != nil {
		return types.ChainList{}, errors.New("cannot find chains")
	}

	return chains, nil
}

func (k Keeper) SetAvailableChains(ctx sdk.Context, chain_list *types.ChainList) error {
	store := k.getStore(ctx)

	chains_bz, err := chain_list.Marshal()
	if err != nil {
		return errors.New("cannot marshall chains")
	}

	store.Set(types.KeyChainsAvailable(), chains_bz)
	return nil
}

func (k Keeper) GetAvailableChannels(ctx sdk.Context, chain_id, port string) ([]string, error) {
	store := k.getStore(ctx)

	seq_bz := store.Get(types.KeyChainLookupSeq(chain_id, port))
	if seq_bz == nil {
		return nil, errors.New("cannot find sequence for chains")
	}

	channels := make([]string, 0)

	seq := sdk.BigEndianToUint64(seq_bz)
	for i := uint64(1); i <= seq; i++ {
		chan_bz := store.Get(types.KeyChainLookup(chain_id, port, i))
		if chan_bz == nil {
			return nil, errors.New("cannot find chains")
		}

		var chan_id types.ChainMapping
		if err := chan_id.Unmarshal(chan_bz); err != nil {
			return nil, err
		}

		channels = append(channels, chan_id.ID)
	}

	return channels, nil
}

// func (k Keeper) SetAvailableChannels(ctx sdk.Context, chain_id, port string) error {
// 	store := k.getStore(ctx)

// 	chains_bz, err := chain_list.Marshal()
// 	if err != nil {
// 		return errors.New("cannot marshall chains")
// 	}

// 	store.Set(types.KeyChainsAvailable(), chains_bz)
// 	return nil
// }
