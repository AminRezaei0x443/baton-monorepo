package keeper_test

import (
	"testing"

	keepertest "baton/testutil/keeper"
	"baton/testutil/nullify"
	"baton/x/evme/keeper"
	"baton/x/evme/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func createNRootHash(keeper *keeper.Keeper, ctx sdk.Context, n int) []types.RootHash {
	items := make([]types.RootHash, n)
	for i := range items {
		items[i].Id = keeper.AppendRootHash(ctx, items[i])
	}
	return items
}

func TestRootHashGet(t *testing.T) {
	keeper, ctx := keepertest.EvmeKeeper(t)
	items := createNRootHash(keeper, ctx, 10)
	for _, item := range items {
		got, found := keeper.GetRootHash(ctx, item.Id)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&got),
		)
	}
}

func TestRootHashRemove(t *testing.T) {
	keeper, ctx := keepertest.EvmeKeeper(t)
	items := createNRootHash(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveRootHash(ctx, item.Id)
		_, found := keeper.GetRootHash(ctx, item.Id)
		require.False(t, found)
	}
}

func TestRootHashGetAll(t *testing.T) {
	keeper, ctx := keepertest.EvmeKeeper(t)
	items := createNRootHash(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllRootHash(ctx)),
	)
}

func TestRootHashCount(t *testing.T) {
	keeper, ctx := keepertest.EvmeKeeper(t)
	items := createNRootHash(keeper, ctx, 10)
	count := uint64(len(items))
	require.Equal(t, count, keeper.GetRootHashCount(ctx))
}
