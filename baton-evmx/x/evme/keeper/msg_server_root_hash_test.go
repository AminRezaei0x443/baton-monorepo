package keeper_test

import (
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"baton/x/evme/types"
)

func TestRootHashMsgServerCreate(t *testing.T) {
	srv, ctx := setupMsgServer(t)
	creator := "A"
	for i := 0; i < 5; i++ {
		resp, err := srv.CreateRootHash(ctx, &types.MsgCreateRootHash{Creator: creator})
		require.NoError(t, err)
		require.Equal(t, i, int(resp.Id))
	}
}

func TestRootHashMsgServerUpdate(t *testing.T) {
	creator := "A"

	tests := []struct {
		desc    string
		request *types.MsgUpdateRootHash
		err     error
	}{
		{
			desc:    "Completed",
			request: &types.MsgUpdateRootHash{Creator: creator},
		},
		{
			desc:    "Unauthorized",
			request: &types.MsgUpdateRootHash{Creator: "B"},
			err:     sdkerrors.ErrUnauthorized,
		},
		{
			desc:    "Unauthorized",
			request: &types.MsgUpdateRootHash{Creator: creator, Id: 10},
			err:     sdkerrors.ErrKeyNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			srv, ctx := setupMsgServer(t)
			_, err := srv.CreateRootHash(ctx, &types.MsgCreateRootHash{Creator: creator})
			require.NoError(t, err)

			_, err = srv.UpdateRootHash(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRootHashMsgServerDelete(t *testing.T) {
	creator := "A"

	tests := []struct {
		desc    string
		request *types.MsgDeleteRootHash
		err     error
	}{
		{
			desc:    "Completed",
			request: &types.MsgDeleteRootHash{Creator: creator},
		},
		{
			desc:    "Unauthorized",
			request: &types.MsgDeleteRootHash{Creator: "B"},
			err:     sdkerrors.ErrUnauthorized,
		},
		{
			desc:    "KeyNotFound",
			request: &types.MsgDeleteRootHash{Creator: creator, Id: 10},
			err:     sdkerrors.ErrKeyNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			srv, ctx := setupMsgServer(t)

			_, err := srv.CreateRootHash(ctx, &types.MsgCreateRootHash{Creator: creator})
			require.NoError(t, err)
			_, err = srv.DeleteRootHash(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
