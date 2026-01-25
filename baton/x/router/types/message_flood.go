package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgFlood = "flood"

var _ sdk.Msg = &MsgFlood{}

func NewMsgFlood(creator string) *MsgFlood {
	return &MsgFlood{
		Creator: creator,
	}
}

func (msg *MsgFlood) Route() string {
	return RouterKey
}

func (msg *MsgFlood) Type() string {
	return TypeMsgFlood
}

func (msg *MsgFlood) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgFlood) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgFlood) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
