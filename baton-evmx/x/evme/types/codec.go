package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgContractDeploy{}, "evme/ContractDeploy", nil)
	cdc.RegisterConcrete(&MsgCreateRootHash{}, "evme/CreateRootHash", nil)
	cdc.RegisterConcrete(&MsgUpdateRootHash{}, "evme/UpdateRootHash", nil)
	cdc.RegisterConcrete(&MsgDeleteRootHash{}, "evme/DeleteRootHash", nil)
	// this line is used by starport scaffolding # 2
}

func RegisterInterfaces(registry cdctypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgContractDeploy{},
	)
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgCreateRootHash{},
		&MsgUpdateRootHash{},
		&MsgDeleteRootHash{},
	)
	// this line is used by starport scaffolding # 3

	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

var (
	Amino     = codec.NewLegacyAmino()
	ModuleCdc = codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
)
