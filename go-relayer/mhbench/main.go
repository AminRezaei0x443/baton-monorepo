package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func main() {
	var (
		cfgPath  string
		mode     string
		relayers int
		messages int
		rate     float64
		duration time.Duration
		timeout  time.Duration
		outPath  string
		setup    bool
		refresh  bool
		warmup   time.Duration
		accounts int
		acctPref string
	)
	flag.StringVar(&cfgPath, "config", "", "path to config.json")
	flag.StringVar(&mode, "mode", "single", "single|multi|collab")
	flag.IntVar(&relayers, "relayers", 1, "number of relayers for multi/collab")
	flag.IntVar(&messages, "messages", 100, "messages to send if duration=0")
	flag.Float64Var(&rate, "rate", 10, "send rate (msgs/sec), 0=asap")
	flag.DurationVar(&duration, "duration", 0, "duration cap; overrides messages if >0")
	flag.DurationVar(&timeout, "timeout", 60*time.Second, "per-message ack timeout")
	flag.StringVar(&outPath, "out", "", "optional output JSON path")
	flag.BoolVar(&setup, "setup", true, "run setup (init homes, chains, keys, paths)")
	flag.BoolVar(&refresh, "refresh", true, "wipe relayer homes before setup")
	flag.DurationVar(&warmup, "relayer-warmup", 8*time.Second, "time to wait for relayer readiness (or until debug server responds)")
	flag.IntVar(&accounts, "accounts", 0, "number of distinct send accounts to use (default: ceil(rate))")
	flag.StringVar(&acctPref, "account-prefix", "bench", "prefix for generated send account key names")
	flag.Parse()

	if cfgPath == "" {
		fmt.Fprintln(os.Stderr, "--config required")
		os.Exit(2)
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	feeCoins := sdk.NewCoins()
	if strings.TrimSpace(cfg.Fees) != "" {
		coins, err := sdk.ParseCoinsNormalized(cfg.Fees)
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid fees:", err)
			os.Exit(1)
		}
		feeCoins = coins
	}
	transferCoin, err := sdk.ParseCoinNormalized(cfg.Amount)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid amount:", err)
		os.Exit(1)
	}
	setVerbose(true)
	logKV("START", "mode", mode, "relayers", relayers, "messages", messages, "rate", rate, "duration", duration, "timeout", timeout)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	chainClients := make(map[string]*ChainClient)

	mustAddClient := func(chainID, rpcAddr, grpcAddr, prefix, denom, gasPrices string, gasAdjustment float64, gasLimit uint64) *ChainClient {
		client, err := NewChainClient(ctx, chainID, rpcAddr, grpcAddr, prefix, denom, gasPrices, gasAdjustment, gasLimit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		chainClients[chainID] = client
		return client
	}

	chainAClient := mustAddClient(cfg.ChainA.ChainID, cfg.ChainA.RPCAddr, cfg.ChainA.GRPCAddr, cfg.ChainA.AccountPrefix, cfg.ChainA.Denom, cfg.ChainA.GasPrices, cfg.ChainA.GasAdjustment, cfg.ChainA.GasLimit)

	chainCClient := chainClients[cfg.ChainC.ChainID]
	if chainCClient == nil {
		chainCClient = mustAddClient(cfg.ChainC.ChainID, cfg.ChainC.RPCAddr, cfg.ChainC.GRPCAddr, cfg.ChainC.AccountPrefix, cfg.ChainA.Denom, cfg.ChainA.GasPrices, cfg.ChainA.GasAdjustment, cfg.ChainA.GasLimit)
	}

	faucetAccounts := make(map[string]*AccountSigner)
	for chainID, spec := range cfg.Faucets {
		if strings.TrimSpace(spec.Mnemonic) == "" {
			fmt.Fprintln(os.Stderr, "faucet mnemonic required for chain", chainID)
			os.Exit(1)
		}
		prefix := spec.AccountPrefix
		if prefix == "" {
			switch chainID {
			case cfg.ChainA.ChainID:
				prefix = cfg.ChainA.AccountPrefix
			case cfg.ChainC.ChainID:
				prefix = cfg.ChainC.AccountPrefix
			default:
				prefix = cfg.ChainA.AccountPrefix
			}
		}
		acct, err := NewAccountFromMnemonic("faucet-"+chainID, spec.Mnemonic, prefix)
		if err != nil {
			fmt.Fprintln(os.Stderr, "faucet account error:", err)
			os.Exit(1)
		}
		faucetAccounts[chainID] = acct

		if _, ok := chainClients[chainID]; !ok {
			rpcAddr := spec.RPCAddr
			grpcAddr := spec.GRPCAddr
			if rpcAddr == "" {
				switch chainID {
				case cfg.ChainA.ChainID:
					rpcAddr = cfg.ChainA.RPCAddr
				case cfg.ChainC.ChainID:
					rpcAddr = cfg.ChainC.RPCAddr
				}
			}
			if grpcAddr == "" {
				switch chainID {
				case cfg.ChainA.ChainID:
					grpcAddr = cfg.ChainA.GRPCAddr
				case cfg.ChainC.ChainID:
					grpcAddr = cfg.ChainC.GRPCAddr
				}
			}
			denom := spec.Denom
			if denom == "" {
				denom = cfg.ChainA.Denom
			}
			chainClients[chainID] = mustAddClient(chainID, rpcAddr, grpcAddr, prefix, denom, spec.GasPrices, spec.GasAdjustment, cfg.ChainA.GasLimit)
		}
	}

	if _, ok := faucetAccounts[cfg.ChainA.ChainID]; !ok {
		fmt.Fprintln(os.Stderr, "faucet config missing for chain", cfg.ChainA.ChainID)
		os.Exit(1)
	}

	defer func() {
		seen := map[*ChainClient]struct{}{}
		for _, client := range chainClients {
			if client == nil {
				continue
			}
			if _, ok := seen[client]; ok {
				continue
			}
			seen[client] = struct{}{}
			client.Close()
		}
	}()

	// Setup homes if requested, otherwise use basic list
	var homes []string
	if setup {
		var err error
		homes, err = setupHomes(ctx, cfg, refresh, chainClients, faucetAccounts, feeCoins)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		homes = resolveHomes(cfg.Homes, relayers)
	}
	var procs []*RelayerProc
	var collabStop func()

	switch mode {
	case "single":
		dbg := "localhost:7597"
		p, err := startRelayer(ctx, cfg.RlyBin, homes[0], dbg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		procs = append(procs, p)
		defer stopRelayer(p)
		if !waitRelayerReady(dbg, warmup) {
			logKV("RELAYER-NOT-READY", "debug", dbg, "waited", warmup)
		} else {
			logKV("RELAYER-READY", "debug", dbg)
		}
	case "multi":
		for i := 0; i < relayers; i++ {
			dbg := fmt.Sprintf("localhost:%d", 7597+i)
			p, err := startRelayer(ctx, cfg.RlyBin, homes[i], dbg)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			procs = append(procs, p)
			defer stopRelayer(p)
			_ = waitRelayerReady(dbg, warmup)
		}
	case "collab":
		// Start A and C relayers; coordinate updates/flush with B.
		if len(homes) >= 1 {
			dbg := "localhost:7597"
			p, err := startRelayer(ctx, cfg.RlyBin, homes[0], dbg)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			procs = append(procs, p)
			defer stopRelayer(p)
			_ = waitRelayerReady(dbg, warmup)
		}
		if len(homes) >= 3 {
			dbg2 := "localhost:7598"
			p, err := startRelayer(ctx, cfg.RlyBin, homes[2], dbg2)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			procs = append(procs, p)
			defer stopRelayer(p)
			_ = waitRelayerReady(dbg2, warmup)
		}
		collabStop = collabCoordinator(ctx, cfg, homes)
		defer collabStop()
	default:
		fmt.Fprintln(os.Stderr, "invalid --mode")
		os.Exit(2)
	}

	// Small delay to let relayers initialize
	logKV("SLEEP", "msg", "wait relayers to initialize", "sec", 2)
	time.Sleep(2 * time.Second)

	// Prepare sender accounts (avoid sequence conflicts by using distinct keys)
	senderCount := accounts
	if senderCount <= 0 {
		if rate > 0 {
			senderCount = int(math.Ceil(rate))
		} else {
			senderCount = 1
		}
	}
	faucetSpec := cfg.Faucets[cfg.ChainA.ChainID]
	senders, err := ensureSenderAccounts(ctx, cfg, chainAClient, faucetAccounts[cfg.ChainA.ChainID], faucetSpec, senderCount, acctPref, feeCoins)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Load generation
	start := time.Now()
	logKV("LOAD", "msg", "starting load generation")
	var wg sync.WaitGroup
	sent, acked, failed := 0, 0, 0
	latencies := make([]float64, 0, messages)
	mu := sync.Mutex{}

	sendOne := func(i int) {
		defer wg.Done()
		t0 := time.Now()
		sender := senders[i%len(senders)]
		res := sendIBCTransfer(ctx, cfg, chainAClient, sender, transferCoin, feeCoins)
		mu.Lock()
		if res.Err != nil {
			failed++
			mu.Unlock()
			return
		}
		mu.Unlock()
		if err := waitAck(ctx, cfg, chainCClient, res.Sequence, timeout); err != nil {
			mu.Lock()
			sent++
			failed++
			mu.Unlock()
			return
		}
		mu.Lock()
		sent++
		acked++
		latencies = append(latencies, time.Since(t0).Seconds())
		mu.Unlock()
	}

	if duration > 0 {
		ticker := time.NewTicker(time.Duration(float64(time.Second) / rate))
		defer ticker.Stop()
		for time.Since(start) < duration {
			<-ticker.C
			wg.Add(1)
			go sendOne(sent)
		}
	} else {
		// bounded messages
		if rate > 0 {
			ticker := time.NewTicker(time.Duration(float64(time.Second) / rate))
			defer ticker.Stop()
			for i := 0; i < messages; i++ {
				<-ticker.C
				wg.Add(1)
				go sendOne(i)
			}
		} else {
			for i := 0; i < messages; i++ {
				wg.Add(1)
				go sendOne(i)
			}
		}
	}
	wg.Wait()

	dur := time.Since(start).Seconds()
	stats := summarize(mode, relayers, messages, dur, latencies, sent, acked, failed)
	enc, _ := json.MarshalIndent(stats, "", "  ")
	logKV("DONE", "duration_sec", dur, "sent", sent, "acked", acked, "failed", failed)
	if outPath == "" {
		fmt.Println(string(enc))
	} else {
		_ = os.WriteFile(outPath, enc, 0o644)
		fmt.Println("wrote:", outPath)
	}
}
