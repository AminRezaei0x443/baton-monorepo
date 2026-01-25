package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgCheckEndpoint = "check_endpoint"

var _ sdk.Msg = &MsgCheckEndpoint{}

func NewMsgCheckEndpoint(creator string, base string, base_port string, compare string, compare_port string) *MsgCheckEndpoint {
	return &MsgCheckEndpoint{
		Creator:     creator,
		Base:        base,
		BasePort:    base_port,
		Compare:     compare,
		ComparePort: compare_port,
	}
}

func (msg *MsgCheckEndpoint) Route() string {
	return RouterKey
}

func (msg *MsgCheckEndpoint) Type() string {
	return TypeMsgCheckEndpoint
}

func (msg *MsgCheckEndpoint) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgCheckEndpoint) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgCheckEndpoint) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
