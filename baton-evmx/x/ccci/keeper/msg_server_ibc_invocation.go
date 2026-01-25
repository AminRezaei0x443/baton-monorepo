package keeper

import (
	"context"

	"baton/x/ccci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
)

func (k msgServer) SendIbcInvocation(goCtx context.Context, msg *types.MsgSendIbcInvocation) (*types.MsgSendIbcInvocationResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// TODO: logic before transmitting the packet

	// Construct the packet
	var packet types.IbcInvocationPacketData

	packet.Target = msg.Target
	packet.FundId = msg.FundId
	packet.FundAmount = msg.FundAmount
	packet.DataBody = msg.DataBody

	// Transmit the packet
	_, err := k.TransmitIbcInvocationPacket(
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

	return &types.MsgSendIbcInvocationResponse{}, nil
}
