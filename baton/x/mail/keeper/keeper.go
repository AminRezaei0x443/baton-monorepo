package keeper

import (
	"errors"
	"fmt"

	"github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	capabilitytypes "github.com/cosmos/cosmos-sdk/x/capability/types"
	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
	"github.com/cosmos/ibc-go/v7/modules/core/exported"

	"baton/x/mail/types"
)

type (
	Keeper struct {
		cdc        codec.BinaryCodec
		storeKey   storetypes.StoreKey
		memKey     storetypes.StoreKey
		paramstore paramtypes.Subspace

		channelKeeper types.ChannelKeeper
		portKeeper    types.PortKeeper
		scopedKeeper  exported.ScopedKeeper
	}
)

func NewKeeper(
	cdc codec.BinaryCodec,
	storeKey,
	memKey storetypes.StoreKey,
	ps paramtypes.Subspace,
	channelKeeper types.ChannelKeeper,
	portKeeper types.PortKeeper,
	scopedKeeper exported.ScopedKeeper,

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

		channelKeeper: channelKeeper,
		portKeeper:    portKeeper,
		scopedKeeper:  scopedKeeper,
	}
}

// ----------------------------------------------------------------------------
// IBC Keeper Logic
// ----------------------------------------------------------------------------

// GetStore returns the store for the routing module
func (k Keeper) GetStore(ctx sdk.Context) storetypes.KVStore {
	return ctx.KVStore(k.storeKey)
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

func (k Keeper) GetBatchSendLastBlock(ctx sdk.Context) uint64 {
	store := k.GetStore(ctx)
	seq := store.Get(types.BatchSendLastBlockKey())
	if seq == nil {
		// sequence number does not exist
		return 0
	}

	return sdk.BigEndianToUint64(seq)
}

func (k Keeper) SetBatchSendLastBlock(ctx sdk.Context, value uint64) {
	store := k.GetStore(ctx)
	store.Set(types.BatchSendLastBlockKey(), sdk.Uint64ToBigEndian(value))
}

func (k Keeper) SetBatchSend(ctx sdk.Context, data *types.MsgSend) error {
	store := k.GetStore(ctx)
	lst_bytes := store.Get(types.BatchSendKey())
	var lst types.MsgList
	if lst_bytes != nil {
		// sequence number does not exist
		if err := k.cdc.Unmarshal(lst_bytes, &lst); err != nil {
			return errors.New("cannot unmarshal batch ")
		}
	} else {
		lst.Msgs = make([]*types.MsgSend, 0)
	}

	// Set
	lst.Msgs = append(lst.Msgs, data)
	lst_bytes_new, err := k.cdc.Marshal(&lst)
	if err != nil {
		return err
	}
	store.Set(types.BatchSendKey(), lst_bytes_new)

	return nil
}

func (k Keeper) GetBatchSend(ctx sdk.Context) (types.MsgList, error) {
	store := k.GetStore(ctx)
	lst_bytes := store.Get(types.BatchSendKey())
	var lst types.MsgList
	if lst_bytes != nil {
		// sequence number does not exist
		if err := k.cdc.Unmarshal(lst_bytes, &lst); err != nil {
			return types.MsgList{}, errors.New("cannot unmarshal batch ")
		}
	} else {
		lst.Msgs = make([]*types.MsgSend, 0)
	}

	return lst, nil
}

func (k Keeper) ClearBatchSend(ctx sdk.Context) error {
	store := k.GetStore(ctx)
	lst := types.MsgList{
		Msgs: make([]*types.MsgSend, 0),
	}
	lst_bytes, err := k.cdc.Marshal(&lst)
	if err != nil {
		return err
	}

	store.Set(types.BatchSendKey(), lst_bytes)

	return nil
}

func (k Keeper) GetFromList(ctx sdk.Context) types.FromList {
	store := k.GetStore(ctx)
	from_list_bytes := store.Get(types.FromListKey())
	var from_list types.FromList
	if from_list_bytes == nil {
		from_list = types.FromList{}
	} else {
		k.cdc.Unmarshal(from_list_bytes, &from_list)
	}

	return from_list
}

func (k Keeper) SendToInbox(ctx sdk.Context, letter *types.LetterPacketData) error {
	// Update senders list
	store := k.GetStore(ctx)
	from_list := k.GetFromList(ctx)

	found := false
	for _, sender := range from_list.Senders {
		if sender == letter.From {
			found = true
			break
		}
	}

	if !found {
		from_list.Senders = append(from_list.Senders, letter.From)
		new_list_bytes, err := k.cdc.Marshal(&from_list)
		if err != nil {
			return err
		}
		store.Set(types.FromListKey(), new_list_bytes)
	}

	sequence := k.GetInboxSequence(ctx, letter.From)
	k.SetMessage(ctx, letter.From, sequence, letter.Message)
	k.SetInboxSequence(ctx, letter.From, sequence+1)

	return nil
}

func (k Keeper) GetInboxSequence(ctx sdk.Context, from string) uint64 {
	store := k.GetStore(ctx)
	seq_bytes := store.Get(types.InboxSequenceKey(from))
	if seq_bytes == nil {
		return 0
	}

	return sdk.BigEndianToUint64(seq_bytes)
}

func (k Keeper) SetInboxSequence(ctx sdk.Context, from string, seq uint64) {
	store := k.GetStore(ctx)
	seq_bytes := sdk.Uint64ToBigEndian(seq)
	store.Set(types.InboxSequenceKey(from), seq_bytes)
}

func (k Keeper) GetMessage(ctx sdk.Context, from string, seq uint64) (string, error) {
	store := k.GetStore(ctx)
	m_bytes := store.Get(types.InboxKey(from, seq))
	if m_bytes == nil {
		return "", errors.New("no message present")
	}
	return string(m_bytes), nil
}

func (k Keeper) SetMessage(ctx sdk.Context, from string, seq uint64, msg string) {
	store := k.GetStore(ctx)
	store.Set(types.InboxKey(from, seq), []byte(msg))
}

func (k Keeper) GetInbox(ctx sdk.Context) types.Inbox {
	from_list := k.GetFromList(ctx)
	inbox := types.Inbox{}
	inbox.Slots = make([]*types.Slot, 0)

	for s_i, sender := range from_list.Senders {
		inbox.Slots = append(inbox.Slots, &types.Slot{
			From: sender,
			Msgs: make([]string, 0),
		})

		seq := k.GetInboxSequence(ctx, sender)
		for i := uint64(0); i < seq; i++ {
			msg, err := k.GetMessage(ctx, sender, i)
			if err == nil {
				inbox.Slots[s_i].Msgs = append(inbox.Slots[s_i].Msgs, msg)
			}
		}
	}

	return inbox
}
