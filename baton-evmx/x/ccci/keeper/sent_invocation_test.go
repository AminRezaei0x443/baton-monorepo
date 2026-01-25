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

func createNSentInvocation(keeper *keeper.Keeper, ctx sdk.Context, n int) []types.SentInvocation {
	items := make([]types.SentInvocation, n)
	for i := range items {
		items[i].Id = keeper.AppendSentInvocation(ctx, items[i])
	}
	return items
}

func TestSentInvocationGet(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNSentInvocation(keeper, ctx, 10)
	for _, item := range items {
		got, found := keeper.GetSentInvocation(ctx, item.Id)
		require.True(t, found)
		require.Equal(t,
			nullify.Fill(&item),
			nullify.Fill(&got),
		)
	}
}

func TestSentInvocationRemove(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNSentInvocation(keeper, ctx, 10)
	for _, item := range items {
		keeper.RemoveSentInvocation(ctx, item.Id)
		_, found := keeper.GetSentInvocation(ctx, item.Id)
		require.False(t, found)
	}
}

func TestSentInvocationGetAll(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNSentInvocation(keeper, ctx, 10)
	require.ElementsMatch(t,
		nullify.Fill(items),
		nullify.Fill(keeper.GetAllSentInvocation(ctx)),
	)
}

func TestSentInvocationCount(t *testing.T) {
	keeper, ctx := keepertest.CcciKeeper(t)
	items := createNSentInvocation(keeper, ctx, 10)
	count := uint64(len(items))
	require.Equal(t, count, keeper.GetSentInvocationCount(ctx))
}
