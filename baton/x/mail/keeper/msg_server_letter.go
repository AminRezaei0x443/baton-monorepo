package keeper

import (
	"context"

    "baton/x/mail/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
)


func (k msgServer) SendLetter(goCtx context.Context,  msg *types.MsgSendLetter) (*types.MsgSendLetterResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

    // TODO: logic before transmitting the packet

    // Construct the packet
    var packet types.LetterPacketData
    
    packet.From = msg.From
    packet.Message = msg.Message

    // Transmit the packet
    _, err := k.TransmitLetterPacket(
        ctx,
        packet,
        msg.Port,
        msg.ChannelID,
        clienttypes.ZeroHeight(),
        msg.TimeoutTimestamp,
    )
    if err != nil {
        return nil, err
    }

	return &types.MsgSendLetterResponse{}, nil
}
