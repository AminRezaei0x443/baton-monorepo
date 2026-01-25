package splitter

import (
	"math/rand"

	"baton/testutil/sample"
	splittersimulation "baton/x/splitter/simulation"
	"baton/x/splitter/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"
)

// avoid unused import issue
var (
	_ = sample.AccAddress
	_ = splittersimulation.FindAccount
	_ = simulation.MsgEntryKind
	_ = baseapp.Paramspace
	_ = rand.Rand{}
)

const (
	opWeightMsgCheckEndpoint = "op_weight_msg_check_endpoint"
	// TODO: Determine the simulation weight value
	defaultWeightMsgCheckEndpoint int = 100

	opWeightMsgReserve = "op_weight_msg_reserve"
	// TODO: Determine the simulation weight value
	defaultWeightMsgReserve int = 100

	opWeightMsgSplit = "op_weight_msg_split"
	// TODO: Determine the simulation weight value
	defaultWeightMsgSplit int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	splitterGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		PortId: types.PortID,
		// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&splitterGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ sdk.StoreDecoderRegistry) {}

// ProposalContents doesn't return any content functions for governance proposals.
func (AppModule) ProposalContents(_ module.SimulationState) []simtypes.WeightedProposalContent {
	return nil
}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)

	var weightMsgCheckEndpoint int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgCheckEndpoint, &weightMsgCheckEndpoint, nil,
		func(_ *rand.Rand) {
			weightMsgCheckEndpoint = defaultWeightMsgCheckEndpoint
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCheckEndpoint,
		splittersimulation.SimulateMsgCheckEndpoint(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgReserve int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgReserve, &weightMsgReserve, nil,
		func(_ *rand.Rand) {
			weightMsgReserve = defaultWeightMsgReserve
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgReserve,
		splittersimulation.SimulateMsgReserve(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgSplit int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgSplit, &weightMsgSplit, nil,
		func(_ *rand.Rand) {
			weightMsgSplit = defaultWeightMsgSplit
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgSplit,
		splittersimulation.SimulateMsgSplit(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
		simulation.NewWeightedProposalMsg(
			opWeightMsgCheckEndpoint,
			defaultWeightMsgCheckEndpoint,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				splittersimulation.SimulateMsgCheckEndpoint(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgReserve,
			defaultWeightMsgReserve,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				splittersimulation.SimulateMsgReserve(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
	opWeightMsgSplit,
	defaultWeightMsgSplit,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		splittersimulation.SimulateMsgSplit(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
