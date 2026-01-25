package keeper_test

import (
	"context"
	"testing"

	keepertest "github.com/sdavidson1177/baton/testutil/keeper"
	"github.com/sdavidson1177/baton/x/router/keeper"
	"github.com/sdavidson1177/baton/x/router/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
)

func setupMsgServer(t testing.TB) (types.MsgServer, context.Context) {
	k, ctx := keepertest.RouterKeeper(t)
	return keeper.NewMsgServerImpl(*k), sdk.WrapSDKContext(ctx)
}

func TestMsgServer(t *testing.T) {
	ms, ctx := setupMsgServer(t)
	require.NotNil(t, ms)
	require.NotNil(t, ctx)
}
