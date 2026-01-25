package types_test

import (
	"testing"

	"baton/x/ccci/types"
	"github.com/stretchr/testify/require"
)

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc: "valid genesis state",
			genState: &types.GenesisState{
				PortId: types.PortID,
				InvocationList: []types.Invocation{
					{
						Id: 0,
					},
					{
						Id: 1,
					},
				},
				InvocationCount: 2,
				SentInvocationList: []types.SentInvocation{
					{
						Id: 0,
					},
					{
						Id: 1,
					},
				},
				SentInvocationCount: 2,
				TimedoutInvocationList: []types.TimedoutInvocation{
					{
						Id: 0,
					},
					{
						Id: 1,
					},
				},
				TimedoutInvocationCount: 2,
				// this line is used by starport scaffolding # types/genesis/validField
			},
			valid: true,
		},
		{
			desc: "duplicated invocation",
			genState: &types.GenesisState{
				InvocationList: []types.Invocation{
					{
						Id: 0,
					},
					{
						Id: 0,
					},
				},
			},
			valid: false,
		},
		{
			desc: "invalid invocation count",
			genState: &types.GenesisState{
				InvocationList: []types.Invocation{
					{
						Id: 1,
					},
				},
				InvocationCount: 0,
			},
			valid: false,
		},
		{
			desc: "duplicated sentInvocation",
			genState: &types.GenesisState{
				SentInvocationList: []types.SentInvocation{
					{
						Id: 0,
					},
					{
						Id: 0,
					},
				},
			},
			valid: false,
		},
		{
			desc: "invalid sentInvocation count",
			genState: &types.GenesisState{
				SentInvocationList: []types.SentInvocation{
					{
						Id: 1,
					},
				},
				SentInvocationCount: 0,
			},
			valid: false,
		},
		{
			desc: "duplicated timedoutInvocation",
			genState: &types.GenesisState{
				TimedoutInvocationList: []types.TimedoutInvocation{
					{
						Id: 0,
					},
					{
						Id: 0,
					},
				},
			},
			valid: false,
		},
		{
			desc: "invalid timedoutInvocation count",
			genState: &types.GenesisState{
				TimedoutInvocationList: []types.TimedoutInvocation{
					{
						Id: 1,
					},
				},
				TimedoutInvocationCount: 0,
			},
			valid: false,
		},
		// this line is used by starport scaffolding # types/genesis/testcase
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
