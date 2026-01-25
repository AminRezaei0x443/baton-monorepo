package main

import (
    "context"
    "fmt"
    "io"
    "math/rand"
    "net"
    "net/http"
    "os"
    "os/exec"
    "path/filepath"
    "time"
)

type RelayerProc struct {
    Home      string
    Cmd       *exec.Cmd
    DebugAddr string
}

func startRelayer(ctx context.Context, rlyBin, home, debugAddr string) (*RelayerProc, error) {
    // rly start --home=HOME --debug-addr <debugAddr>
    logKV("START-RELAYER", "home", home, "debug", debugAddr)
    cmd := exec.CommandContext(ctx, rlyBin, "--home="+home, "start", "--debug-addr", debugAddr)
    // Stream logs to stdout and to a file under home for later inspection
    logPath := filepath.Join(home, "mhbench-relayer.log")
    lf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
    if err != nil {
        return nil, fmt.Errorf("open relayer log: %w", err)
    }
    mw := io.MultiWriter(os.Stdout, lf)
    cmd.Stdout = mw
    cmd.Stderr = mw
    if err := cmd.Start(); err != nil {
        _ = lf.Close()
        return nil, err
    }
    return &RelayerProc{Home: home, Cmd: cmd, DebugAddr: debugAddr}, nil
}

func stopRelayer(p *RelayerProc) {
	if p == nil || p.Cmd == nil || p.Cmd.Process == nil {
		return
	}
	_ = p.Cmd.Process.Kill()
}

func uniqueDebugAddr() string {
	return fmt.Sprintf("localhost:%d", 20000+rand.Intn(30000))
}

// collabCoordinator runs off‑chain round‑robin tasks using existing rly configs.
// It expects homes[1] and homes[2] to have chain configs required for AB/BC updates and AC flush.
func collabCoordinator(ctx context.Context, cfg BenchConfig, homes []string) (stop func()) {
	if len(homes) < 3 {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		tick := time.NewTicker(750 * time.Millisecond)
		defer tick.Stop()
		step := 0
		for {
			select {
			case <-ctx.Done():
				return
            case <-tick.C:
                logKV("COLLAB-TICK", "step", step)
                switch step % 3 {
                case 0:
                    // Update client on AB targeting B
                    logKV("COLLAB", "home", homes[1], "op", "update-client", "path", cfg.PathAB, "target", cfg.ChainB.ChainID)
                    _, _ = rlyCmd(ctx, cfg.RlyBin, homes[1], "tx", "update-client", cfg.PathAB, cfg.ChainB.ChainID)
                case 1:
                    // Update client on BC targeting C
                    logKV("COLLAB", "home", homes[1], "op", "update-client", "path", cfg.PathBC, "target", cfg.ChainC.ChainID)
                    _, _ = rlyCmd(ctx, cfg.RlyBin, homes[1], "tx", "update-client", cfg.PathBC, cfg.ChainC.ChainID)
                case 2:
                    // Flush AC packets (optionally limit to channel)
                    logKV("COLLAB", "home", homes[2], "op", "flush", "path", cfg.PathAC, "channel", cfg.ChainA.Channel)
                    _, _ = rlyCmd(ctx, cfg.RlyBin, homes[2], "tx", "flush", cfg.PathAC, cfg.ChainA.Channel)
                }
                step++
            }
        }
    }()
	return cancel
}

func resolveHomes(base []string, need int) []string {
	if len(base) >= need {
		return base[:need]
	}
	// If fewer provided, duplicate the last as a fallback.
	out := make([]string, 0, need)
	for i := 0; i < need; i++ {
		idx := i
		if idx >= len(base) {
			idx = len(base) - 1
		}
		out = append(out, filepath.Clean(base[idx]))
	}
	return out
}

// waitRelayerReady tries the debug addr HTTP endpoint or TCP to ensure the debug server is up.
func waitRelayerReady(addr string, timeout time.Duration) bool {
    url := "http://" + addr + "/metrics"
    deadline := time.Now().Add(timeout)
    for time.Now().Before(deadline) {
        client := &http.Client{Timeout: 500 * time.Millisecond}
        if resp, err := client.Get(url); err == nil {
            _ = resp.Body.Close()
            return true
        }
        if c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
            _ = c.Close()
            return true
        }
        time.Sleep(250 * time.Millisecond)
    }
    return false
}
