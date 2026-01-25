package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgSubmitPath = "submit_path"

var _ sdk.Msg = &MsgSubmitPath{}

func NewMsgSubmitPath(creator string, destination string, hops []string) *MsgSubmitPath {
	return &MsgSubmitPath{
		Creator:     creator,
		Destination: destination,
		Hops:        hops,
	}
}

func (msg *MsgSubmitPath) Route() string {
	return RouterKey
}

func (msg *MsgSubmitPath) Type() string {
	return TypeMsgSubmitPath
}

func (msg *MsgSubmitPath) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgSubmitPath) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgSubmitPath) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
