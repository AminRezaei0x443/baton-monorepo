package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgSubmitMapping = "submit_mapping"

var _ sdk.Msg = &MsgSubmitMapping{}

func NewMsgSubmitMapping(creator string, channel string, port string, chainIds []string) *MsgSubmitMapping {
	return &MsgSubmitMapping{
		Creator:  creator,
		Channel:  channel,
		Port:     port,
		ChainIds: chainIds,
	}
}

func (msg *MsgSubmitMapping) Route() string {
	return RouterKey
}

func (msg *MsgSubmitMapping) Type() string {
	return TypeMsgSubmitMapping
}

func (msg *MsgSubmitMapping) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgSubmitMapping) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgSubmitMapping) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
