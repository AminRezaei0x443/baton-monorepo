package simulation

import (
	"math/rand"

	"baton/x/splitter/keeper"
	"baton/x/splitter/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
)

func SimulateMsgCheckEndpoint(
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		simAccount, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgCheckEndpoint{
			Creator: simAccount.Address.String(),
		}

		// TODO: Handling the CheckEndpoint simulation

		return simtypes.NoOpMsg(types.ModuleName, msg.Type(), "CheckEndpoint simulation not implemented"), nil, nil
	}
}
