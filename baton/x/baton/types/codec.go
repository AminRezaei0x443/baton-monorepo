package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgChannelRequest{}, "baton/ChannelRequest", nil)
cdc.RegisterConcrete(&MsgSubmitMapping{}, "baton/SubmitMapping", nil)
cdc.RegisterConcrete(&MsgReconcile{}, "baton/Reconcile", nil)
cdc.RegisterConcrete(&MsgGiveId{}, "baton/GiveId", nil)
// this line is used by starport scaffolding # 2
}

func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgChannelRequest{},
)
registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgSubmitMapping{},
)
registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgReconcile{},
)
registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgGiveId{},
)
// this line is used by starport scaffolding # 3

	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

var (
	Amino     = codec.NewLegacyAmino()
	ModuleCdc = codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
)
