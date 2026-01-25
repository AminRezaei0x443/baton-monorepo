package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgSplit = "split"

var _ sdk.Msg = &MsgSplit{}

func NewMsgSplit(creator string, data string, dstChainId string, channels []string) *MsgSplit {
	return &MsgSplit{
		Creator:    creator,
		Data:       data,
		DstChainId: dstChainId,
		Channels:   channels,
	}
}

func (msg *MsgSplit) Route() string {
	return RouterKey
}

func (msg *MsgSplit) Type() string {
	return TypeMsgSplit
}

func (msg *MsgSplit) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgSplit) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgSplit) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
