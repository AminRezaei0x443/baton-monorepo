package keeper_test

import (
	"testing"

	keepertest "baton/testutil/keeper"
	"baton/testutil/nullify"
	"baton/x/ccci/keeper"
	"baton/x/ccci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func createNTimedoutInvocation(keeper *keeper.Keeper, ctx sdk.Context, n int) []types.TimedoutInvocation {
	items := make([]types.TimedoutInvocation, n)
	for i := range items {
		items[i].Id = keeper.AppendTimedoutInvocation(ctx, items[i])
	}
	return items
}

func TestTimedoutInvocationGet(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNTimedoutInvocation(keeper, ctx, 10)
	for _, item := range items {
		got, found := keeper.GetTimedoutInvocation(ctx, item.Id)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&got),
		)
	}
}

func TestTimedoutInvocationRemove(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNTimedoutInvocation(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveTimedoutInvocation(ctx, item.Id)
		_, found := keeper.GetTimedoutInvocation(ctx, item.Id)
		require.False(t, found)
	}
}

func TestTimedoutInvocationGetAll(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNTimedoutInvocation(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllTimedoutInvocation(ctx)),
	)
}

func TestTimedoutInvocationCount(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNTimedoutInvocation(keeper, ctx, 10)
	count := uint64(len(items))
	require.Equal(t, count, keeper.GetTimedoutInvocationCount(ctx))
}
