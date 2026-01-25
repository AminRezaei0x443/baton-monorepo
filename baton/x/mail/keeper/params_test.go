package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	testkeeper "baton/testutil/keeper"
	"baton/x/mail/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := testkeeper.MailKeeper(t)
	params := types.DefaultParams()

	k.SetParams(ctx, params)

	require.EqualValues(t, params, k.GetParams(ctx))
}
