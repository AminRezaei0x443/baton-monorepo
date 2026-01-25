package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgSendIbcInvocation = "send_ibc_invocation"

var _ sdk.Msg = &MsgSendIbcInvocation{}

func NewMsgSendIbcInvocation(
	creator string,
	port string,
	channelID string,
	timeoutTimestamp uint64,
	target string,
	fundId string,
	fundAmount string,
	dataBody string,
) *MsgSendIbcInvocation {
	return &MsgSendIbcInvocation{
		Creator:          creator,
		Port:             port,
		ChannelID:        channelID,
		TimeoutTimestamp: timeoutTimestamp,
		Target:           target,
		FundId:           fundId,
		FundAmount:       fundAmount,
		DataBody:         dataBody,
	}
}

func (msg *MsgSendIbcInvocation) Route() string {
	return RouterKey
}

func (msg *MsgSendIbcInvocation) Type() string {
	return TypeMsgSendIbcInvocation
}

func (msg *MsgSendIbcInvocation) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgSendIbcInvocation) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgSendIbcInvocation) ValidateBasic() error {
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
