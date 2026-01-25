package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgConfigure = "configure"

var _ sdk.Msg = &MsgConfigure{}

func NewMsgConfigure(creator string) *MsgConfigure {
	return &MsgConfigure{
		Creator: creator,
	}
}

func (msg *MsgConfigure) Route() string {
	return RouterKey
}

func (msg *MsgConfigure) Type() string {
	return TypeMsgConfigure
}

func (msg *MsgConfigure) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgConfigure) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgConfigure) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
