package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgCheckEndpoint{}, "splitter/CheckEndpoint", nil)
	cdc.RegisterConcrete(&MsgReserve{}, "splitter/Reserve", nil)
	cdc.RegisterConcrete(&MsgSplit{}, "splitter/Split", nil)
// this line is used by starport scaffolding # 2
}

func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgCheckEndpoint{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgReserve{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgSplit{},
)
// this line is used by starport scaffolding # 3

	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

var (
	Amino     = codec.NewLegacyAmino()
	ModuleCdc = codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
)
