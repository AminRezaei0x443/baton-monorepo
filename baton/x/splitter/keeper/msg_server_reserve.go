package keeper

import (
	"context"
	"fmt"
	"time"

	"baton/x/splitter/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v7/modules/core/02-client/types"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
)

// Reserve reserves a channel id on the destination chain associated channel port/channel.
// Channel is locked with the given hash. In order to use the reserved channel id, must
// perform channel handshake with ".../key:prehash/..." in the version.
func (k Keeper) Reserve(ctx sdk.Context, port string, channel string, hash []byte) error {
	// Construct packet
	request := types.SplitterPacket{
		Type:       types.TYPE_RSRV_REQUEST,
		PacketData: hash,
	}

	cap, found := k.scopedKeeper.GetCapability(ctx, host.ChannelCapabilityPath(port, channel))
	if !found {
		fmt.Printf("SPLITTER: cannot find capability")
		return fmt.Errorf("cannot find capability")
	}

	// TODO: Determine what the timeout should be
	now := uint64(time.Now().UnixNano())
	timeout_t := now + 6*uint64(time.Hour)

	req_bytes, err := request.Marshal()
	if err != nil {
		fmt.Printf("SPLITTER: Cannot marshal request")
		return err
	}

	k.SendPacketBypass(ctx, cap, port, channel, clienttypes.Height{RevisionNumber: 0, RevisionHeight: 0}, timeout_t, req_bytes)
	return nil
}

func (k msgServer) Reserve(goCtx context.Context, msg *types.MsgReserve) (*types.MsgReserveResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	k.Keeper.Reserve(ctx, msg.Port, msg.Channel, []byte(msg.BcryptHash))

	return &types.MsgReserveResponse{}, nil
}
