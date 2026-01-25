package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgDeactivateChannel = "deactivate_channel"

var _ sdk.Msg = &MsgDeactivateChannel{}

func NewMsgDeactivateChannel(creator string, channelId string) *MsgDeactivateChannel {
	return &MsgDeactivateChannel{
		Creator:   creator,
		ChannelId: channelId,
	}
}

func (msg *MsgDeactivateChannel) Route() string {
	return RouterKey
}

func (msg *MsgDeactivateChannel) Type() string {
	return TypeMsgDeactivateChannel
}

func (msg *MsgDeactivateChannel) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgDeactivateChannel) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgDeactivateChannel) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
