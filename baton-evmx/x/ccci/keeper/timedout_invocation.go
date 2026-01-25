package keeper

import (
	"encoding/binary"

	"baton/x/ccci/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetTimedoutInvocationCount get the total number of timedoutInvocation
func (k Keeper) GetTimedoutInvocationCount(ctx sdk.Context) uint64 {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.TimedoutInvocationCountKey)
	bz := store.Get(byteKey)

	// Count doesn't exist: no element
	if bz == nil {
		return 0
	}

	// Parse bytes
	return binary.BigEndian.Uint64(bz)
}

// SetTimedoutInvocationCount set the total number of timedoutInvocation
func (k Keeper) SetTimedoutInvocationCount(ctx sdk.Context, count uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.TimedoutInvocationCountKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, count)
	store.Set(byteKey, bz)
}

// AppendTimedoutInvocation appends a timedoutInvocation in the store with a new id and update the count
func (k Keeper) AppendTimedoutInvocation(
	ctx sdk.Context,
	timedoutInvocation types.TimedoutInvocation,
) uint64 {
	// Create the timedoutInvocation
	count := k.GetTimedoutInvocationCount(ctx)

	// Set the ID of the appended value
	timedoutInvocation.Id = count

	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.TimedoutInvocationKey))
	appendedValue := k.cdc.MustMarshal(&timedoutInvocation)
	store.Set(GetTimedoutInvocationIDBytes(timedoutInvocation.Id), appendedValue)

	// Update timedoutInvocation count
	k.SetTimedoutInvocationCount(ctx, count+1)

	return count
}

// SetTimedoutInvocation set a specific timedoutInvocation in the store
func (k Keeper) SetTimedoutInvocation(ctx sdk.Context, timedoutInvocation types.TimedoutInvocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.TimedoutInvocationKey))
	b := k.cdc.MustMarshal(&timedoutInvocation)
	store.Set(GetTimedoutInvocationIDBytes(timedoutInvocation.Id), b)
}

// GetTimedoutInvocation returns a timedoutInvocation from its id
func (k Keeper) GetTimedoutInvocation(ctx sdk.Context, id uint64) (val types.TimedoutInvocation, found bool) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.TimedoutInvocationKey))
	b := store.Get(GetTimedoutInvocationIDBytes(id))
	if b == nil {
		return val, false
	}
	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveTimedoutInvocation removes a timedoutInvocation from the store
func (k Keeper) RemoveTimedoutInvocation(ctx sdk.Context, id uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.TimedoutInvocationKey))
	store.Delete(GetTimedoutInvocationIDBytes(id))
}

// GetAllTimedoutInvocation returns all timedoutInvocation
func (k Keeper) GetAllTimedoutInvocation(ctx sdk.Context) (list []types.TimedoutInvocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.TimedoutInvocationKey))
	iterator := sdk.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.TimedoutInvocation
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}

// GetTimedoutInvocationIDBytes returns the byte representation of the ID
func GetTimedoutInvocationIDBytes(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return bz
}

// GetTimedoutInvocationIDFromBytes returns ID in uint64 format from a byte array
func GetTimedoutInvocationIDFromBytes(bz []byte) uint64 {
	return binary.BigEndian.Uint64(bz)
}
