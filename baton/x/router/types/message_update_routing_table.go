package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgUpdateRoutingTable = "update_routing_table"

var _ sdk.Msg = &MsgUpdateRoutingTable{}

func NewMsgUpdateRoutingTable(creator string) *MsgUpdateRoutingTable {
	return &MsgUpdateRoutingTable{
		Creator: creator,
	}
}

func (msg *MsgUpdateRoutingTable) Route() string {
	return RouterKey
}

func (msg *MsgUpdateRoutingTable) Type() string {
	return TypeMsgUpdateRoutingTable
}

func (msg *MsgUpdateRoutingTable) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgUpdateRoutingTable) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgUpdateRoutingTable) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
