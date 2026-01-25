package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgStoreLsa = "store_lsa"

var _ sdk.Msg = &MsgStoreLsa{}

func NewMsgStoreLsa(creator string) *MsgStoreLsa {
	return &MsgStoreLsa{
		Creator: creator,
	}
}

func (msg *MsgStoreLsa) Route() string {
	return RouterKey
}

func (msg *MsgStoreLsa) Type() string {
	return TypeMsgStoreLsa
}

func (msg *MsgStoreLsa) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgStoreLsa) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgStoreLsa) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
