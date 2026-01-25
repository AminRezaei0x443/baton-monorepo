package main

import (
	"context"
	"fmt"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// ensureSenderAccounts prepares N accounts on chain A backed by random keys and
// funds them via the configured faucet account. Returned accounts are ready to
// sign Cosmos SDK transactions using Tendermint RPC broadcasting.
func ensureSenderAccounts(
	ctx context.Context,
	cfg BenchConfig,
	chain *ChainClient,
	faucet *AccountSigner,
	faucetSpec FaucetSpec,
	n int,
	prefix string,
	feeCoins sdk.Coins,
) ([]*AccountSigner, error) {
	if chain == nil {
		return nil, fmt.Errorf("chain client for %s is nil", cfg.ChainA.ChainID)
	}
	if faucet == nil {
		return nil, fmt.Errorf("faucet account missing for chain %s", cfg.ChainA.ChainID)
	}
	if n <= 0 {
		n = 1
	}

	amount := strings.TrimSpace(faucetSpec.Amount)
	if amount == "" {
		amount = "10000000" + cfg.ChainA.Denom
	}
	fundCoin, err := sdk.ParseCoinNormalized(amount)
	if err != nil {
		return nil, fmt.Errorf("invalid faucet amount %q: %w", amount, err)
	}

	out := make([]*AccountSigner, 0, n)
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("%s%d", prefix, i)
		sender, err := NewRandomAccount(name, chain.AccountPrefix)
		if err != nil {
			return nil, fmt.Errorf("create account %s: %w", name, err)
		}
		msg := banktypes.NewMsgSend(faucet.Address, sender.Address, sdk.NewCoins(fundCoin))
		logKV("FUND-SENDER", "name", name, "addr", sender.Address.String(), "amount", fundCoin.String())
		if _, err := chain.BroadcastMsgs(ctx, faucet, feeCoins, chain.GasLimit, msg); err != nil {
			return nil, fmt.Errorf("faucet send to %s: %w", sender.Address.String(), err)
		}
		out = append(out, sender)
	}
	return out, nil
}
