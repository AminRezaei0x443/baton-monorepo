package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgFlood{}, "router/Flood", nil)
	cdc.RegisterConcrete(&MsgUpdateRoutingTable{}, "router/UpdateRoutingTable", nil)
	cdc.RegisterConcrete(&MsgConfigure{}, "router/Configure", nil)
	cdc.RegisterConcrete(&MsgDeactivateChannel{}, "router/DeactivateChannel", nil)
	cdc.RegisterConcrete(&MsgActivateChannel{}, "router/ActivateChannel", nil)
	cdc.RegisterConcrete(&MsgFlipChannelStatus{}, "router/FlipChannelStatus", nil)
	cdc.RegisterConcrete(&MsgClear{}, "router/Clear", nil)
	cdc.RegisterConcrete(&MsgSubmitPath{}, "router/SubmitPath", nil)
	cdc.RegisterConcrete(&MsgStoreLsa{}, "router/StoreLsa", nil)
	cdc.RegisterConcrete(&MsgAcceptLsa{}, "router/AcceptLsa", nil)
// this line is used by starport scaffolding # 2
}

func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgFlood{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgUpdateRoutingTable{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgConfigure{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgDeactivateChannel{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgActivateChannel{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgFlipChannelStatus{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgClear{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgSubmitPath{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgStoreLsa{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgAcceptLsa{},
)
// this line is used by starport scaffolding # 3

	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

var (
	Amino     = codec.NewLegacyAmino()
	ModuleCdc = codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
)
