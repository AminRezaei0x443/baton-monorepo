package evme

import (
	"baton/x/evme/keeper"
	"baton/x/evme/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func InitGenesis(ctx sdk.Context, k keeper.Keeper, genState types.GenesisState) {

	// Set all the rootHash
	for _, elem := range genState.RootHashList {
		k.SetRootHash(ctx, elem)
	}

	// Set rootHash count
	k.SetRootHashCount(ctx, genState.RootHashCount)
	// this line is used by starport scaffolding # genesis/module/init
	k.SetParams(ctx, genState.Params)
}

// ExportGenesis returns the module's exported genesis
func ExportGenesis(ctx sdk.Context, k keeper.Keeper) *types.GenesisState {
	genesis := types.DefaultGenesis()
	genesis.Params = k.GetParams(ctx)

	genesis.RootHashList = k.GetAllRootHash(ctx)
	genesis.RootHashCount = k.GetRootHashCount(ctx)
	// this line is used by starport scaffolding # genesis/module/export

	return genesis
}
