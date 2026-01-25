package keeper

import (
	"encoding/binary"

	"baton/x/ccci/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetSentInvocationCount get the total number of sentInvocation
func (k Keeper) GetSentInvocationCount(ctx sdk.Context) uint64 {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.SentInvocationCountKey)
	bz := store.Get(byteKey)

	// Count doesn't exist: no element
	if bz == nil {
		return 0
	}

	// Parse bytes
	return binary.BigEndian.Uint64(bz)
}

// SetSentInvocationCount set the total number of sentInvocation
func (k Keeper) SetSentInvocationCount(ctx sdk.Context, count uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.SentInvocationCountKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, count)
	store.Set(byteKey, bz)
}

// AppendSentInvocation appends a sentInvocation in the store with a new id and update the count
func (k Keeper) AppendSentInvocation(
	ctx sdk.Context,
	sentInvocation types.SentInvocation,
) uint64 {
	// Create the sentInvocation
	count := k.GetSentInvocationCount(ctx)

	// Set the ID of the appended value
	sentInvocation.Id = count

	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.SentInvocationKey))
	appendedValue := k.cdc.MustMarshal(&sentInvocation)
	store.Set(GetSentInvocationIDBytes(sentInvocation.Id), appendedValue)

	// Update sentInvocation count
	k.SetSentInvocationCount(ctx, count+1)

	return count
}

// SetSentInvocation set a specific sentInvocation in the store
func (k Keeper) SetSentInvocation(ctx sdk.Context, sentInvocation types.SentInvocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.SentInvocationKey))
	b := k.cdc.MustMarshal(&sentInvocation)
	store.Set(GetSentInvocationIDBytes(sentInvocation.Id), b)
}

// GetSentInvocation returns a sentInvocation from its id
func (k Keeper) GetSentInvocation(ctx sdk.Context, id uint64) (val types.SentInvocation, found bool) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.SentInvocationKey))
	b := store.Get(GetSentInvocationIDBytes(id))
	if b == nil {
		return val, false
	}
	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveSentInvocation removes a sentInvocation from the store
func (k Keeper) RemoveSentInvocation(ctx sdk.Context, id uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.SentInvocationKey))
	store.Delete(GetSentInvocationIDBytes(id))
}

// GetAllSentInvocation returns all sentInvocation
func (k Keeper) GetAllSentInvocation(ctx sdk.Context) (list []types.SentInvocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.SentInvocationKey))
	iterator := sdk.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.SentInvocation
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}

// GetSentInvocationIDBytes returns the byte representation of the ID
func GetSentInvocationIDBytes(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return bz
}

// GetSentInvocationIDFromBytes returns ID in uint64 format from a byte array
func GetSentInvocationIDFromBytes(bz []byte) uint64 {
	return binary.BigEndian.Uint64(bz)
}
