package main

import (
	"encoding/json"
	"errors"
	"os"
)

type ChainA struct {
	RPCAddr        string  `json:"rpc_addr"`
	GRPCAddr       string  `json:"grpc_addr"`
	ChainID        string  `json:"chain_id"`
	Channel        string  `json:"channel"`         // A->C multihop channel on A
	Denom          string  `json:"denom"`           // base denom on A (e.g., stake)
	AccountPrefix  string  `json:"account_prefix"`  // bech32 prefix for addresses
	GasPrices      string  `json:"gas_prices"`      // e.g., 0.01stake
	GasAdjustment  float64 `json:"gas_adjustment"`  // optional gas adjustment multiplier
	GasLimit       uint64  `json:"gas_limit"`       // optional fixed gas limit override
	SenderMnemonic string  `json:"sender_mnemonic"` // optional pre-existing mnemonic to reuse
}

type ChainB struct {
	RPCAddr       string `json:"rpc_addr"`
	GRPCAddr      string `json:"grpc_addr"`
	ChainID       string `json:"chain_id"`
	AccountPrefix string `json:"account_prefix"`
}

type ChainC struct {
	RPCAddr       string `json:"rpc_addr"`
	GRPCAddr      string `json:"grpc_addr"`
	ChainID       string `json:"chain_id"`
	AccountPrefix string `json:"account_prefix"`
	RecvAddr      string `json:"recv_addr"` // receiver address on C
}

type BenchConfig struct {
	RlyBin string   `json:"rly_bin"` // path to rly binary
	PathAB string   `json:"path_ab"`
	PathBC string   `json:"path_bc"`
	PathAC string   `json:"path_ac"`
	ChainA ChainA   `json:"chain_a"`
	ChainB ChainB   `json:"chain_b"`
	ChainC ChainC   `json:"chain_c"`
	Homes  []string `json:"relayer_homes"` // set of rly --home paths (simple mode)
	Fees   string   `json:"fees"`          // e.g., 4000stake
	Amount string   `json:"amount"`        // e.g., 100000stake

	// Optional full setup support
	Setup         []HomeSpec            `json:"setup_homes"`
	PathsBaseYAML string                `json:"paths_base_config"`
	PathsScript   string                `json:"paths_script"`
	Faucets       map[string]FaucetSpec `json:"faucets"`
}

func LoadConfig(path string) (BenchConfig, error) {
	var cfg BenchConfig
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	if cfg.RlyBin == "" {
		return cfg, errors.New("invalid config: rly_bin required")
	}
	if cfg.ChainA.RPCAddr == "" || cfg.ChainA.GRPCAddr == "" {
		return cfg, errors.New("invalid config: chain_a.rpc_addr and chain_a.grpc_addr required")
	}
	if cfg.ChainC.RPCAddr == "" || cfg.ChainC.GRPCAddr == "" {
		return cfg, errors.New("invalid config: chain_c.rpc_addr and chain_c.grpc_addr required")
	}
	if cfg.ChainA.ChainID == "" || cfg.ChainC.ChainID == "" {
		return cfg, errors.New("invalid config: chain_a.chain_id and chain_c.chain_id required")
	}
	if cfg.ChainA.AccountPrefix == "" {
		cfg.ChainA.AccountPrefix = "cosmos"
	}
	if cfg.ChainC.AccountPrefix == "" {
		cfg.ChainC.AccountPrefix = cfg.ChainA.AccountPrefix
	}
	for chainID, faucet := range cfg.Faucets {
		if faucet.AccountPrefix == "" {
			faucet.AccountPrefix = cfg.ChainA.AccountPrefix
		}
		if faucet.Denom == "" {
			switch chainID {
			case cfg.ChainA.ChainID:
				faucet.Denom = cfg.ChainA.Denom
			default:
				faucet.Denom = cfg.ChainA.Denom
			}
		}
		cfg.Faucets[chainID] = faucet
	}
	return cfg, nil
}

// Setup types
type ChainConfigFile struct {
	ChainID string `json:"chain_id"`
	File    string `json:"file"`
}

type KeySpec struct {
	ChainID  string `json:"chain_id"`
	Name     string `json:"name"`
	Mnemonic string `json:"mnemonic"`
}

type FaucetSpec struct {
	RPCAddr       string  `json:"rpc_addr"`
	GRPCAddr      string  `json:"grpc_addr"`
	AccountPrefix string  `json:"account_prefix"`
	Mnemonic      string  `json:"mnemonic"`
	Denom         string  `json:"denom"`
	Amount        string  `json:"amount"`
	GasPrices     string  `json:"gas_prices"`
	GasAdjustment float64 `json:"gas_adjustment"`
}

type HomeSpec struct {
	Home   string            `json:"home"`
	OpMode string            `json:"op_mode"` // e.g., "cooperative" or ""
	COI    string            `json:"coi"`
	Chains []ChainConfigFile `json:"chains"`
	Keys   []KeySpec         `json:"keys"`
	Fund   bool              `json:"fund"`
}
