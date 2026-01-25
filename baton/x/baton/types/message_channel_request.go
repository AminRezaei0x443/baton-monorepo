package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgChannelRequest = "channel_request"

var _ sdk.Msg = &MsgChannelRequest{}

func NewMsgChannelRequest(creator string, dst string, policy string, creationTip string, validationTip string, memo string) *MsgChannelRequest {
  return &MsgChannelRequest{
		Creator: creator,
    Dst: dst,
    Policy: policy,
    CreationTip: creationTip,
    ValidationTip: validationTip,
    Memo: memo,
	}
}

func (msg *MsgChannelRequest) Route() string {
  return RouterKey
}

func (msg *MsgChannelRequest) Type() string {
  return TypeMsgChannelRequest
}

func (msg *MsgChannelRequest) GetSigners() []sdk.AccAddress {
  creator, err := sdk.AccAddressFromBech32(msg.Creator)
  if err != nil {
    panic(err)
  }
  return []sdk.AccAddress{creator}
}

func (msg *MsgChannelRequest) GetSignBytes() []byte {
  bz := ModuleCdc.MustMarshalJSON(msg)
  return sdk.MustSortJSON(bz)
}

func (msg *MsgChannelRequest) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

