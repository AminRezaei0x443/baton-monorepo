package keeper

import (
	"encoding/binary"

	"baton/x/evme/types"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetRootHashCount get the total number of rootHash
func (k Keeper) GetRootHashCount(ctx sdk.Context) uint64 {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.RootHashCountKey)
	bz := store.Get(byteKey)

	// Count doesn't exist: no element
	if bz == nil {
		return 0
	}

	// Parse bytes
	return binary.BigEndian.Uint64(bz)
}

// SetRootHashCount set the total number of rootHash
func (k Keeper) SetRootHashCount(ctx sdk.Context, count uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), []byte{})
	byteKey := types.KeyPrefix(types.RootHashCountKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, count)
	store.Set(byteKey, bz)
}

// AppendRootHash appends a rootHash in the store with a new id and update the count
func (k Keeper) AppendRootHash(
	ctx sdk.Context,
	rootHash types.RootHash,
) uint64 {
	// Create the rootHash
	count := k.GetRootHashCount(ctx)

	// Set the ID of the appended value
	rootHash.Id = count

	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.RootHashKey))
	appendedValue := k.cdc.MustMarshal(&rootHash)
	store.Set(GetRootHashIDBytes(rootHash.Id), appendedValue)

	// Update rootHash count
	k.SetRootHashCount(ctx, count+1)

	return count
}

// SetRootHash set a specific rootHash in the store
func (k Keeper) SetRootHash(ctx sdk.Context, rootHash types.RootHash) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.RootHashKey))
	b := k.cdc.MustMarshal(&rootHash)
	store.Set(GetRootHashIDBytes(rootHash.Id), b)
}

// GetRootHash returns a rootHash from its id
func (k Keeper) GetRootHash(ctx sdk.Context, id uint64) (val types.RootHash, found bool) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.RootHashKey))
	b := store.Get(GetRootHashIDBytes(id))
	if b == nil {
		return val, false
	}
	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveRootHash removes a rootHash from the store
func (k Keeper) RemoveRootHash(ctx sdk.Context, id uint64) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.RootHashKey))
	store.Delete(GetRootHashIDBytes(id))
}

// GetAllRootHash returns all rootHash
func (k Keeper) GetAllRootHash(ctx sdk.Context) (list []types.RootHash) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefix(types.RootHashKey))
	iterator := sdk.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.RootHash
		k.cdc.MustUnmarshal(iterator.Value(), &val)
		list = append(list, val)
	}

	return
}

// GetRootHashIDBytes returns the byte representation of the ID
func GetRootHashIDBytes(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return bz
}

// GetRootHashIDFromBytes returns ID in uint64 format from a byte array
func GetRootHashIDFromBytes(bz []byte) uint64 {
	return binary.BigEndian.Uint64(bz)
}
