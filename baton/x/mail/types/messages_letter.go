package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgSendLetter = "send_letter"

var _ sdk.Msg = &MsgSendLetter{}

func NewMsgSendLetter(
    creator string,
    port string,
    channelID string,
    timeoutTimestamp uint64,
    from string,
    message string,
) *MsgSendLetter {
    return &MsgSendLetter{
		Creator: creator,
		Port: port,
		ChannelID: channelID,
		TimeoutTimestamp: timeoutTimestamp,
        From: from,
        Message: message,
	}
}

func (msg *MsgSendLetter) Route() string {
    return RouterKey
}

func (msg *MsgSendLetter) Type() string {
    return TypeMsgSendLetter
}

func (msg *MsgSendLetter) GetSigners() []sdk.AccAddress {
    creator, err := sdk.AccAddressFromBech32(msg.Creator)
    if err != nil {
        panic(err)
    }
    return []sdk.AccAddress{creator}
}

func (msg *MsgSendLetter) GetSignBytes() []byte {
    bz := ModuleCdc.MustMarshalJSON(msg)
    return sdk.MustSortJSON(bz)
}

func (msg *MsgSendLetter) ValidateBasic() error {
    _, err := sdk.AccAddressFromBech32(msg.Creator)
    if err != nil {
        return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
    }
	if msg.Port == "" {
		return sdkerrors.Wrap(sdkerrors.ErrInvalidRequest, "invalid packet port")
	}
	if msg.ChannelID == "" {
		return sdkerrors.Wrap(sdkerrors.ErrInvalidRequest, "invalid packet channel")
	}
	if msg.TimeoutTimestamp == 0 {
		return sdkerrors.Wrap(sdkerrors.ErrInvalidRequest, "invalid packet timeout")
	}
    return nil
}
