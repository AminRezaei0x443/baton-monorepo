package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// Setup environment for each home: wipe, init, add chains, copy paths, restore/use keys, fund.
func setupHomes(
	ctx context.Context,
	cfg BenchConfig,
	refresh bool,
	clients map[string]*ChainClient,
	faucets map[string]*AccountSigner,
	feeCoins sdk.Coins,
) ([]string, error) {
	if len(cfg.Setup) == 0 {
		if len(cfg.Homes) == 0 {
			return nil, errors.New("no setup_homes or relayer_homes configured")
		}
		return cfg.Homes, nil
	}
	homes := make([]string, 0, len(cfg.Setup))
	for _, h := range cfg.Setup {
		home := filepath.Clean(h.Home)
		homes = append(homes, home)
		if refresh {
			logKV("SETUP: wipe home", "home", home)
			_ = os.RemoveAll(home)
		}
		if err := os.MkdirAll(home, 0o755); err != nil {
			return nil, err
		}
		logKV("SETUP: init", "home", home, "op_mode", h.OpMode, "coi", h.COI)
		args := []string{"config", "init"}
		if h.OpMode != "" {
			args = append(args, "--op-mode", h.OpMode)
		}
		if h.COI != "" {
			args = append(args, "--coi", h.COI)
		}
		if _, err := rlyCmd(ctx, cfg.RlyBin, home, args...); err != nil {
			return nil, err
		}

		for _, ch := range h.Chains {
			if ch.File == "" || ch.ChainID == "" {
				continue
			}
			logKV("SETUP: add chain", "home", home, "chain_id", ch.ChainID, "file", ch.File)
			if _, err := rlyCmd(ctx, cfg.RlyBin, home, "chains", "add", "--file", ch.File, ch.ChainID); err != nil {
				return nil, fmt.Errorf("chains add %s: %w", ch.ChainID, err)
			}
		}

		if cfg.PathsBaseYAML != "" {
			script := cfg.PathsScript
			if strings.TrimSpace(script) == "" {
				script = filepath.Join("lab", "set_path.py")
			}
			target := filepath.Join(home, "config", "config.yaml")
			logKV("SETUP: copy paths", "home", home, "script", script, "from", cfg.PathsBaseYAML, "to", target)
			if _, err := runCmd(ctx, "python3", script, target, cfg.PathsBaseYAML); err != nil {
				return nil, fmt.Errorf("paths copy failed for %s: %w", home, err)
			}
		}

		for _, k := range h.Keys {
			if strings.TrimSpace(k.Mnemonic) == "" {
				continue
			}
			logKV("SETUP: restore key", "home", home, "chain_id", k.ChainID, "name", k.Name)
			if _, err := rlyCmd(ctx, cfg.RlyBin, home, "keys", "restore", k.ChainID, k.Name, k.Mnemonic); err != nil {
				return nil, fmt.Errorf("keys restore %s: %w", k.ChainID, err)
			}
			logKV("SETUP: select key", "home", home, "chain_id", k.ChainID, "name", k.Name)
			_, _ = rlyCmd(ctx, cfg.RlyBin, home, "keys", "use", k.ChainID, k.Name)
		}

		if h.Fund && len(cfg.Faucets) > 0 {
			for _, k := range h.Keys {
				faucetSpec, ok := cfg.Faucets[k.ChainID]
				if !ok {
					continue
				}
				res, err := rlyCmd(ctx, cfg.RlyBin, home, "keys", "show", k.ChainID)
				if err != nil {
					return nil, fmt.Errorf("keys show %s: %w", k.ChainID, err)
				}
				addr := strings.TrimSpace(res.Stdout)
				if addr == "" {
					continue
				}
				client := clients[k.ChainID]
				faucetAcct := faucets[k.ChainID]
				if client == nil || faucetAcct == nil {
					return nil, fmt.Errorf("missing client or faucet for chain %s", k.ChainID)
				}
				setBech32Prefixes(client.AccountPrefix)
				recipient, err := sdk.AccAddressFromBech32(addr)
				if err != nil {
					return nil, fmt.Errorf("invalid address %s: %w", addr, err)
				}
				amt := faucetSpec.Amount
				if strings.TrimSpace(amt) == "" {
					amt = "10000000" + cfg.ChainA.Denom
				}
				coin, err := sdk.ParseCoinNormalized(amt)
				if err != nil {
					return nil, fmt.Errorf("invalid faucet amount %s: %w", amt, err)
				}
				msg := banktypes.NewMsgSend(faucetAcct.Address, recipient, sdk.NewCoins(coin))
				logKV("SETUP: faucet send", "chain_id", k.ChainID, "to", recipient.String(), "amount", coin.String())
				if _, err := client.BroadcastMsgs(ctx, faucetAcct, feeCoins, client.GasLimit, msg); err != nil {
					return nil, fmt.Errorf("faucet send on %s: %w", k.ChainID, err)
				}
			}
		}
	}
	return homes, nil
}
