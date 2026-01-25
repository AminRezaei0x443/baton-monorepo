package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const (
	TypeMsgCreateRootHash = "create_root_hash"
	TypeMsgUpdateRootHash = "update_root_hash"
	TypeMsgDeleteRootHash = "delete_root_hash"
)

var _ sdk.Msg = &MsgCreateRootHash{}

func NewMsgCreateRootHash(creator string, hashDigest string) *MsgCreateRootHash {
	return &MsgCreateRootHash{
		Creator:    creator,
		HashDigest: hashDigest,
	}
}

func (msg *MsgCreateRootHash) Route() string {
	return RouterKey
}

func (msg *MsgCreateRootHash) Type() string {
	return TypeMsgCreateRootHash
}

func (msg *MsgCreateRootHash) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgCreateRootHash) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgCreateRootHash) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}

var _ sdk.Msg = &MsgUpdateRootHash{}

func NewMsgUpdateRootHash(creator string, id uint64, hashDigest string) *MsgUpdateRootHash {
	return &MsgUpdateRootHash{
		Id:         id,
		Creator:    creator,
		HashDigest: hashDigest,
	}
}

func (msg *MsgUpdateRootHash) Route() string {
	return RouterKey
}

func (msg *MsgUpdateRootHash) Type() string {
	return TypeMsgUpdateRootHash
}

func (msg *MsgUpdateRootHash) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgUpdateRootHash) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgUpdateRootHash) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}

var _ sdk.Msg = &MsgDeleteRootHash{}

func NewMsgDeleteRootHash(creator string, id uint64) *MsgDeleteRootHash {
	return &MsgDeleteRootHash{
		Id:      id,
		Creator: creator,
	}
}
func (msg *MsgDeleteRootHash) Route() string {
	return RouterKey
}

func (msg *MsgDeleteRootHash) Type() string {
	return TypeMsgDeleteRootHash
}

func (msg *MsgDeleteRootHash) GetSigners() []sdk.AccAddress {
	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{creator}
}

func (msg *MsgDeleteRootHash) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgDeleteRootHash) ValidateBasic() error {
	_, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return sdkerrors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}
	return nil
}
