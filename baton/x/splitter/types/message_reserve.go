package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgReserve = "reserve"

var _ sdk.Msg = &MsgReserve{}

func NewMsgReserve(creator string, port string, channel string, bcryptHash string) *MsgReserve {
	return &MsgReserve{
		Creator:    creator,
		Port:       port,
		Channel:    channel,
		BcryptHash: bcryptHash,
	}
}

func (msg *MsgReserve) Route() string {
	return RouterKey
}

func (msg *MsgReserve) Type() string {
	return TypeMsgReserve
}

func (msg *MsgReserve) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgReserve) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgReserve) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
