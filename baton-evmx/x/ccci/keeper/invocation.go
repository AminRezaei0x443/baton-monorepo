package keeper

import (
	"encoding/binary"

	"baton/x/ccci/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetInvocationCount get the total number of invocation
func (k Keeper) GetInvocationCount(ctx sdk.Context) uint64 {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.InvocationCountKey)
	bz := store.Get(byteKey)

	// Count doesn't exist: no element
	if bz == nil {
		return 0
	}

	// Parse bytes
	return binary.BigEndian.Uint64(bz)
}

// SetInvocationCount set the total number of invocation
func (k Keeper) SetInvocationCount(ctx sdk.Context, count uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.InvocationCountKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, count)
	store.Set(byteKey, bz)
}

// AppendInvocation appends a invocation in the store with a new id and update the count
func (k Keeper) AppendInvocation(
	ctx sdk.Context,
	invocation types.Invocation,
) uint64 {
	// Create the invocation
	count := k.GetInvocationCount(ctx)

	// Set the ID of the appended value
	invocation.Id = count

	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.InvocationKey))
	appendedValue := k.cdc.MustMarshal(&invocation)
	store.Set(GetInvocationIDBytes(invocation.Id), appendedValue)

	// Update invocation count
	k.SetInvocationCount(ctx, count+1)

	return count
}

// SetInvocation set a specific invocation in the store
func (k Keeper) SetInvocation(ctx sdk.Context, invocation types.Invocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.InvocationKey))
	b := k.cdc.MustMarshal(&invocation)
	store.Set(GetInvocationIDBytes(invocation.Id), b)
}

// GetInvocation returns a invocation from its id
func (k Keeper) GetInvocation(ctx sdk.Context, id uint64) (val types.Invocation, found bool) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.InvocationKey))
	b := store.Get(GetInvocationIDBytes(id))
	if b == nil {
		return val, false
	}
	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveInvocation removes a invocation from the store
func (k Keeper) RemoveInvocation(ctx sdk.Context, id uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.InvocationKey))
	store.Delete(GetInvocationIDBytes(id))
}

// GetAllInvocation returns all invocation
func (k Keeper) GetAllInvocation(ctx sdk.Context) (list []types.Invocation) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.InvocationKey))
	iterator := sdk.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.Invocation
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}

// GetInvocationIDBytes returns the byte representation of the ID
func GetInvocationIDBytes(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return bz
}

// GetInvocationIDFromBytes returns ID in uint64 format from a byte array
func GetInvocationIDFromBytes(bz []byte) uint64 {
	return binary.BigEndian.Uint64(bz)
}
