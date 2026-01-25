package simulation

import (
	"math/rand"

	"baton/x/baton/keeper"
	"baton/x/baton/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
)

func SimulateMsgChannelRequest(
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		simAccount, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgChannelRequest{
			Creator: simAccount.Address.String(),
		}

		// TODO: Handling the ChannelRequest simulation

		return simtypes.NoOpMsg(types.ModuleName, msg.Type(), "ChannelRequest simulation not implemented"), nil, nil
	}
}
