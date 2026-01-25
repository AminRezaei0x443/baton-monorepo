package splitter

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	channeltypes "github.com/cosmos/ibc-go/v7/modules/core/04-channel/types"
)

func (im IBCModule) QueryChannelProof(ctx sdk.Context, port string, channel string, height int64) *channeltypes.MultihopProof {
	return im.keeper.QueryChannelProof(ctx, port, channel, height)
}
