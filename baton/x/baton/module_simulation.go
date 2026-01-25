package baton

import (
	"math/rand"

	"baton/testutil/sample"
	batonsimulation "baton/x/baton/simulation"
	"baton/x/baton/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"
)

// avoid unused import issue
var (
	_ = sample.AccAddress
	_ = batonsimulation.FindAccount
	_ = simulation.MsgEntryKind
	_ = baseapp.Paramspace
	_ = rand.Rand{}
)

const (
opWeightMsgChannelRequest = "op_weight_msg_channel_request"
	// TODO: Determine the simulation weight value
	defaultWeightMsgChannelRequest int = 100

	opWeightMsgSubmitMapping = "op_weight_msg_submit_mapping"
	// TODO: Determine the simulation weight value
	defaultWeightMsgSubmitMapping int = 100

	opWeightMsgReconcile = "op_weight_msg_reconcile"
	// TODO: Determine the simulation weight value
	defaultWeightMsgReconcile int = 100

	opWeightMsgGiveId = "op_weight_msg_give_id"
	// TODO: Determine the simulation weight value
	defaultWeightMsgGiveId int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	batonGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&batonGenesis)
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

	var weightMsgChannelRequest int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgChannelRequest, &weightMsgChannelRequest, nil,
		func(_ *rand.Rand) {
			weightMsgChannelRequest = defaultWeightMsgChannelRequest
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgChannelRequest,
		batonsimulation.SimulateMsgChannelRequest(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgSubmitMapping int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgSubmitMapping, &weightMsgSubmitMapping, nil,
		func(_ *rand.Rand) {
			weightMsgSubmitMapping = defaultWeightMsgSubmitMapping
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgSubmitMapping,
		batonsimulation.SimulateMsgSubmitMapping(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgReconcile int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgReconcile, &weightMsgReconcile, nil,
		func(_ *rand.Rand) {
			weightMsgReconcile = defaultWeightMsgReconcile
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgReconcile,
		batonsimulation.SimulateMsgReconcile(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgGiveId int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgGiveId, &weightMsgGiveId, nil,
		func(_ *rand.Rand) {
			weightMsgGiveId = defaultWeightMsgGiveId
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgGiveId,
		batonsimulation.SimulateMsgGiveId(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
		simulation.NewWeightedProposalMsg(
	opWeightMsgChannelRequest,
	defaultWeightMsgChannelRequest,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		batonsimulation.SimulateMsgChannelRequest(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgSubmitMapping,
	defaultWeightMsgSubmitMapping,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		batonsimulation.SimulateMsgSubmitMapping(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgReconcile,
	defaultWeightMsgReconcile,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		batonsimulation.SimulateMsgReconcile(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgGiveId,
	defaultWeightMsgGiveId,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		batonsimulation.SimulateMsgGiveId(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
