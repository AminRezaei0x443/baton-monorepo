package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgFlipChannelStatus = "flip_channel_status"

var _ sdk.Msg = &MsgFlipChannelStatus{}

func NewMsgFlipChannelStatus(creator string, channelId string) *MsgFlipChannelStatus {
	return &MsgFlipChannelStatus{
		Creator:   creator,
		ChannelId: channelId,
	}
}

func (msg *MsgFlipChannelStatus) Route() string {
	return RouterKey
}

func (msg *MsgFlipChannelStatus) Type() string {
	return TypeMsgFlipChannelStatus
}

func (msg *MsgFlipChannelStatus) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgFlipChannelStatus) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgFlipChannelStatus) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
