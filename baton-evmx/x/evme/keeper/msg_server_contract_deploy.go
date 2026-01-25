package keeper

import (
	"baton/x/evme/log"
	"baton/x/evme/types"
	"baton/x/evmx/logic"
	"context"
	"crypto/sha256"
	"encoding/hex"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/ethereum/go-ethereum/common"
)

func (k msgServer) ContractDeploy(goCtx context.Context, msg *types.MsgContractDeploy) (*types.MsgContractDeployResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	_ = ctx

	log.LogLn("%s - %s", msg.Code, msg.Creator)
	lastId := k.Keeper.GetRootHashCount(ctx)
	lastRootHash := common.Hash{}
	if lastId > 0 {
		h, f := k.Keeper.GetRootHash(ctx, lastId-1)
		if !f {
			hb, e := hex.DecodeString(h.HashDigest)
			if e == nil {
				lastRootHash.SetBytes(hb)
			}
		}
	}

	sess := logic.NewEVMSession("/tmp/m-evm/", false)
	e := sess.OpenDB()
	if e != nil {
		return nil, e
	}
	e = sess.OpenState(lastRootHash)
	if e != nil {
		return nil, e
	}

	ch := sha256.Sum256([]byte(msg.Creator))
	deployerAddr := common.BytesToAddress(ch[:])
	code, e := hex.DecodeString(msg.Code)
	if e != nil {
		return nil, e
	}
	lc := logic.LoadContract3(code)
	d := sess.DeployContract(deployerAddr, lc)
	if !d.Ok {
		return nil, d.Error
	}

	log.LogLn("%s %d", d.ContractAddr.String(), d.DeployerNewBalance)

	return &types.MsgContractDeployResponse{}, nil
}
