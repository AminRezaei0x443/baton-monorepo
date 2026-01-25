package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgReconcile = "reconcile"

var _ sdk.Msg = &MsgReconcile{}

func NewMsgReconcile(creator string, channel1 string, channel2 string, port string, index1 string, index2 string, msg string) *MsgReconcile {
	return &MsgReconcile{
		Creator:  creator,
		Channel1: channel1,
		Channel2: channel2,
		Port:     port,
	}
}

func (msg *MsgReconcile) Route() string {
	return RouterKey
}

func (msg *MsgReconcile) Type() string {
	return TypeMsgReconcile
}

func (msg *MsgReconcile) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgReconcile) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgReconcile) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
