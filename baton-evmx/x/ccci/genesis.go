package ccci

import (
	"baton/x/ccci/keeper"
	"baton/x/ccci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func InitGenesis(ctx sdk.Context, k keeper.Keeper, genState types.GenesisState) {
	// Set all the invocation
	for _, elem := range genState.InvocationList {
		k.SetInvocation(ctx, elem)
	}

	// Set invocation count
	k.SetInvocationCount(ctx, genState.InvocationCount)
	// Set all the sentInvocation
	for _, elem := range genState.SentInvocationList {
		k.SetSentInvocation(ctx, elem)
	}

	// Set sentInvocation count
	k.SetSentInvocationCount(ctx, genState.SentInvocationCount)
	// Set all the timedoutInvocation
	for _, elem := range genState.TimedoutInvocationList {
		k.SetTimedoutInvocation(ctx, elem)
	}

	// Set timedoutInvocation count
	k.SetTimedoutInvocationCount(ctx, genState.TimedoutInvocationCount)
	// this line is used by starport scaffolding # genesis/module/init
	k.SetPort(ctx, genState.PortId)
	// Only try to bind to port if it is not already bound, since we may already own
	// port capability from capability InitGenesis
	if !k.IsBound(ctx, genState.PortId) {
		// module binds to the port on InitChain
		// and claims the returned capability
		err := k.BindPort(ctx, genState.PortId)
		if err != nil {
			panic("could not claim port capability: " + err.Error())
		}
	}
	k.SetParams(ctx, genState.Params)
}

// ExportGenesis returns the module's exported genesis
func ExportGenesis(ctx sdk.Context, k keeper.Keeper) *types.GenesisState {
	genesis := types.DefaultGenesis()
	genesis.Params = k.GetParams(ctx)

	genesis.PortId = k.GetPort(ctx)
	genesis.InvocationList = k.GetAllInvocation(ctx)
	genesis.InvocationCount = k.GetInvocationCount(ctx)
	genesis.SentInvocationList = k.GetAllSentInvocation(ctx)
	genesis.SentInvocationCount = k.GetSentInvocationCount(ctx)
	genesis.TimedoutInvocationList = k.GetAllTimedoutInvocation(ctx)
	genesis.TimedoutInvocationCount = k.GetTimedoutInvocationCount(ctx)
	// this line is used by starport scaffolding # genesis/module/export

	return genesis
}
