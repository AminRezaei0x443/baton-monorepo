package simulation

import (
	"math/rand"

	"github.com/sdavidson1177/baton/x/router/keeper"
	"github.com/sdavidson1177/baton/x/router/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
)

func SimulateMsgSubmitPath(
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		simAccount, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgSubmitPath{
			Creator: simAccount.Address.String(),
		}

		// TODO: Handling the SubmitPath simulation

		return simtypes.NoOpMsg(types.ModuleName, msg.Type(), "SubmitPath simulation not implemented"), nil, nil
	}
}
