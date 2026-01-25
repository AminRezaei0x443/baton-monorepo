package evme_test

import (
	"testing"

	keepertest "baton/testutil/keeper"
	"baton/testutil/nullify"
	"baton/x/evme"
	"baton/x/evme/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params: types.DefaultParams(),

		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		RootHashList: []types.RootHash{
			{
				Id: 0,
			},
			{
				Id: 1,
			},
		},
		RootHashCount: 2,
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.EvmeKeeper(t)
	evme.InitGenesis(ctx, *k, genesisState)
	got := evme.ExportGenesis(ctx, *k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	require.ElementsMatch(t, genesisState.RootHashList, got.RootHashList)
	require.Equal(t, genesisState.RootHashCount, got.RootHashCount)
	// this line is used by starport scaffolding # genesis/test/assert
}
