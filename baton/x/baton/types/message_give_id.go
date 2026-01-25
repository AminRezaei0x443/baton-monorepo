package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgGiveId = "give_id"

var _ sdk.Msg = &MsgGiveId{}

func NewMsgGiveId(creator string, id string) *MsgGiveId {
  return &MsgGiveId{
		Creator: creator,
    Id: id,
	}
}

func (msg *MsgGiveId) Route() string {
  return RouterKey
}

func (msg *MsgGiveId) Type() string {
  return TypeMsgGiveId
}

func (msg *MsgGiveId) GetSigners() []sdk.AccAddress {
  creator, err := sdk.AccAddressFromBech32(msg.Creator)
  if err != nil {
    panic(err)
  }
  return []sdk.AccAddress{creator}
}

func (msg *MsgGiveId) GetSignBytes() []byte {
  bz := ModuleCdc.MustMarshalJSON(msg)
  return sdk.MustSortJSON(bz)
}

func (msg *MsgGiveId) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

