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

func createNInvocation(keeper *keeper.Keeper, ctx sdk.Context, n int) []types.Invocation {
	items := make([]types.Invocation, n)
	for i := range items {
		items[i].Id = keeper.AppendInvocation(ctx, items[i])
	}
	return items
}

func TestInvocationGet(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNInvocation(keeper, ctx, 10)
	for _, item := range items {
		got, found := keeper.GetInvocation(ctx, item.Id)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&got),
		)
	}
}

func TestInvocationRemove(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNInvocation(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveInvocation(ctx, item.Id)
		_, found := keeper.GetInvocation(ctx, item.Id)
		require.False(t, found)
	}
}

func TestInvocationGetAll(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNInvocation(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllInvocation(ctx)),
	)
}

func TestInvocationCount(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNInvocation(keeper, ctx, 10)
	count := uint64(len(items))
	require.Equal(t, count, keeper.GetInvocationCount(ctx))
}
