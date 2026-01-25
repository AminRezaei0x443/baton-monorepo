package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgActivateChannel = "activate_channel"

var _ sdk.Msg = &MsgActivateChannel{}

func NewMsgActivateChannel(creator string, channelId string) *MsgActivateChannel {
	return &MsgActivateChannel{
		Creator:   creator,
		ChannelId: channelId,
	}
}

func (msg *MsgActivateChannel) Route() string {
	return RouterKey
}

func (msg *MsgActivateChannel) Type() string {
	return TypeMsgActivateChannel
}

func (msg *MsgActivateChannel) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgActivateChannel) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgActivateChannel) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
