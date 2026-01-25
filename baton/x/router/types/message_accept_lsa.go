package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgAcceptLsa = "accept_lsa"

var _ sdk.Msg = &MsgAcceptLsa{}

func NewMsgAcceptLsa(creator string, message string) *MsgAcceptLsa {
	return &MsgAcceptLsa{
		Creator: creator,
		Memo:    message,
	}
}

func (msg *MsgAcceptLsa) Route() string {
	return RouterKey
}

func (msg *MsgAcceptLsa) Type() string {
	return TypeMsgAcceptLsa
}

func (msg *MsgAcceptLsa) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgAcceptLsa) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgAcceptLsa) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
