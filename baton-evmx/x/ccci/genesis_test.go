package ccci_test

import (
	"testing"

	keepertest "baton/testutil/keeper"
	"baton/testutil/nullify"
	"baton/x/ccci"
	"baton/x/ccci/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),
		PortId: types.PortID,
		InvocationList: []types.Invocation{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		InvocationCount: 2,
		SentInvocationList: []types.SentInvocation{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		SentInvocationCount: 2,
		TimedoutInvocationList: []types.TimedoutInvocation{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		TimedoutInvocationCount: 2,
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.CcciKeeper(t)
	ccci.InitGenesis(ctx, *k, genesisState)
	got := ccci.ExportGenesis(ctx, *k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	require.Equal(t, genesisState.PortId, got.PortId)

	require.ElementsMatch(t, genesisState.InvocationList, got.InvocationList)
	require.Equal(t, genesisState.InvocationCount, got.InvocationCount)
	require.ElementsMatch(t, genesisState.SentInvocationList, got.SentInvocationList)
	require.Equal(t, genesisState.SentInvocationCount, got.SentInvocationCount)
	require.ElementsMatch(t, genesisState.TimedoutInvocationList, got.TimedoutInvocationList)
	require.Equal(t, genesisState.TimedoutInvocationCount, got.TimedoutInvocationCount)
	// this line is used by starport scaffolding # genesis/test/assert
}
