package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgContractDeploy = "contract_deploy"

var _ sdk.Msg = &MsgContractDeploy{}

func NewMsgContractDeploy(creator string, deployer string, code string) *MsgContractDeploy {
	return &MsgContractDeploy{
		Creator:  creator,
		Deployer: deployer,
		Code:     code,
	}
}

func (msg *MsgContractDeploy) Route() string {
	return RouterKey
}

func (msg *MsgContractDeploy) Type() string {
	return TypeMsgContractDeploy
}

func (msg *MsgContractDeploy) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgContractDeploy) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgContractDeploy) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
