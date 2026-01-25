package mail_test

import (
	"testing"

	keepertest "baton/testutil/keeper"
	"baton/testutil/nullify"
	"baton/x/mail"
	"baton/x/mail/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:	types.DefaultParams(),
		PortId: types.PortID,
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.MailKeeper(t)
	mail.InitGenesis(ctx, *k, genesisState)
	got := mail.ExportGenesis(ctx, *k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	require.Equal(t, genesisState.PortId, got.PortId)

	// this line is used by starport scaffolding # genesis/test/assert
}
