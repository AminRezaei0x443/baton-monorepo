package router

import (
	"math/rand"

	routersimulation "github.com/sdavidson1177/baton/x/router/simulation"
	"github.com/sdavidson1177/baton/x/router/types"

	"github.com/sdavidson1177/baton/testutil/sample"

	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"
)

// avoid unused import issue
var (
	_ = sample.AccAddress
	_ = routersimulation.FindAccount
	_ = simulation.MsgEntryKind
	_ = baseapp.Paramspace
	_ = rand.Rand{}
)

const (
	opWeightMsgFlood = "op_weight_msg_flood"
	// TODO: Determine the simulation weight value
	defaultWeightMsgFlood int = 100

	opWeightMsgUpdateRoutingTable = "op_weight_msg_update_routing_table"
	// TODO: Determine the simulation weight value
	defaultWeightMsgUpdateRoutingTable int = 100

	opWeightMsgConfigure = "op_weight_msg_configure"
	// TODO: Determine the simulation weight value
	defaultWeightMsgConfigure int = 100

	opWeightMsgDeactivateChannel = "op_weight_msg_deactivate_channel"
	// TODO: Determine the simulation weight value
	defaultWeightMsgDeactivateChannel int = 100

	opWeightMsgActivateChannel = "op_weight_msg_activate_channel"
	// TODO: Determine the simulation weight value
	defaultWeightMsgActivateChannel int = 100

	opWeightMsgFlipChannelStatus = "op_weight_msg_flip_channel_status"
	// TODO: Determine the simulation weight value
	defaultWeightMsgFlipChannelStatus int = 100

	opWeightMsgClear = "op_weight_msg_clear"
	// TODO: Determine the simulation weight value
	defaultWeightMsgClear int = 100

	opWeightMsgSubmitPath = "op_weight_msg_submit_path"
	// TODO: Determine the simulation weight value
	defaultWeightMsgSubmitPath int = 100

	opWeightMsgStoreLsa = "op_weight_msg_store_lsa"
	// TODO: Determine the simulation weight value
	defaultWeightMsgStoreLsa int = 100

	opWeightMsgAcceptLsa = "op_weight_msg_accept_lsa"
	// TODO: Determine the simulation weight value
	defaultWeightMsgAcceptLsa int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	routerGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		PortId: types.PortID,
		// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&routerGenesis)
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

	var weightMsgFlood int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgFlood, &weightMsgFlood, nil,
		func(_ *rand.Rand) {
			weightMsgFlood = defaultWeightMsgFlood
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgFlood,
		routersimulation.SimulateMsgFlood(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgUpdateRoutingTable int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgUpdateRoutingTable, &weightMsgUpdateRoutingTable, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateRoutingTable = defaultWeightMsgUpdateRoutingTable
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateRoutingTable,
		routersimulation.SimulateMsgUpdateRoutingTable(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgConfigure int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgConfigure, &weightMsgConfigure, nil,
		func(_ *rand.Rand) {
			weightMsgConfigure = defaultWeightMsgConfigure
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgConfigure,
		routersimulation.SimulateMsgConfigure(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgDeactivateChannel int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgDeactivateChannel, &weightMsgDeactivateChannel, nil,
		func(_ *rand.Rand) {
			weightMsgDeactivateChannel = defaultWeightMsgDeactivateChannel
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeactivateChannel,
		routersimulation.SimulateMsgDeactivateChannel(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgActivateChannel int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgActivateChannel, &weightMsgActivateChannel, nil,
		func(_ *rand.Rand) {
			weightMsgActivateChannel = defaultWeightMsgActivateChannel
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgActivateChannel,
		routersimulation.SimulateMsgActivateChannel(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgFlipChannelStatus int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgFlipChannelStatus, &weightMsgFlipChannelStatus, nil,
		func(_ *rand.Rand) {
			weightMsgFlipChannelStatus = defaultWeightMsgFlipChannelStatus
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgFlipChannelStatus,
		routersimulation.SimulateMsgFlipChannelStatus(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgClear int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgClear, &weightMsgClear, nil,
		func(_ *rand.Rand) {
			weightMsgClear = defaultWeightMsgClear
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgClear,
		routersimulation.SimulateMsgClear(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgSubmitPath int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgSubmitPath, &weightMsgSubmitPath, nil,
		func(_ *rand.Rand) {
			weightMsgSubmitPath = defaultWeightMsgSubmitPath
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgSubmitPath,
		routersimulation.SimulateMsgSubmitPath(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgStoreLsa int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgStoreLsa, &weightMsgStoreLsa, nil,
		func(_ *rand.Rand) {
			weightMsgStoreLsa = defaultWeightMsgStoreLsa
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgStoreLsa,
		routersimulation.SimulateMsgStoreLsa(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgAcceptLsa int
	simState.AppParams.GetOrGenerate(simState.Cdc, opWeightMsgAcceptLsa, &weightMsgAcceptLsa, nil,
		func(_ *rand.Rand) {
			weightMsgAcceptLsa = defaultWeightMsgAcceptLsa
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgAcceptLsa,
		routersimulation.SimulateMsgAcceptLsa(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
		simulation.NewWeightedProposalMsg(
			opWeightMsgFlood,
			defaultWeightMsgFlood,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgFlood(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgUpdateRoutingTable,
			defaultWeightMsgUpdateRoutingTable,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgUpdateRoutingTable(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgConfigure,
			defaultWeightMsgConfigure,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgConfigure(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgDeactivateChannel,
			defaultWeightMsgDeactivateChannel,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgDeactivateChannel(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgActivateChannel,
			defaultWeightMsgActivateChannel,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgActivateChannel(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgFlipChannelStatus,
			defaultWeightMsgFlipChannelStatus,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgFlipChannelStatus(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgClear,
			defaultWeightMsgClear,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgClear(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgSubmitPath,
			defaultWeightMsgSubmitPath,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgSubmitPath(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
			opWeightMsgStoreLsa,
			defaultWeightMsgStoreLsa,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				routersimulation.SimulateMsgStoreLsa(am.accountKeeper, am.bankKeeper, am.keeper)
				return nil
			},
		),
		simulation.NewWeightedProposalMsg(
	opWeightMsgAcceptLsa,
	defaultWeightMsgAcceptLsa,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		routersimulation.SimulateMsgAcceptLsa(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
