package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgResetBatch = "reset_batch"

var _ sdk.Msg = &MsgResetBatch{}

func NewMsgResetBatch(creator string) *MsgResetBatch {
  return &MsgResetBatch{
		Creator: creator,
	}
}

func (msg *MsgResetBatch) Route() string {
  return RouterKey
}

func (msg *MsgResetBatch) Type() string {
  return TypeMsgResetBatch
}

func (msg *MsgResetBatch) GetSigners() []sdk.AccAddress {
  creator, err := sdk.AccAddressFromBech32(msg.Creator)
  if err != nil {
    panic(err)
  }
  return []sdk.AccAddress{creator}
}

func (msg *MsgResetBatch) GetSignBytes() []byte {
  bz := ModuleCdc.MustMarshalJSON(msg)
  return sdk.MustSortJSON(bz)
}

func (msg *MsgResetBatch) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

