package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
    cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgSend{}, "mail/Send", nil)
cdc.RegisterConcrete(&MsgSendLetter{}, "mail/SendLetter", nil)
cdc.RegisterConcrete(&MsgResetBatch{}, "mail/ResetBatch", nil)
// this line is used by starport scaffolding # 2
} 

func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgSend{},
)
registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgSendLetter{},
)
registry.RegisterImplementations((*sdk.Msg)(nil),
	&MsgResetBatch{},
)
// this line is used by starport scaffolding # 3

	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

var (
	Amino = codec.NewLegacyAmino()
	ModuleCdc = codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
)
