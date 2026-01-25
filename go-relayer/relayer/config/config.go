package config

import (
    "errors"
    "sync"
    "sync/atomic"
    "os"
    "strings"
)

type Config struct {
    OperationMode   string
    ChainOfInterest string
    DisableHopCoord bool
}

var (
	// Atomic pointer for lock-free reads
	configPtr  atomic.Pointer[Config]
	initConfig sync.Once
)

func Initialize(cfg *Config) error {
	var initErr error
	initConfig.Do(func() {
		if cfg == nil {
			initErr = errors.New("nil configuration provided")
			return
		}
		configPtr.Store(cfg)
	})
	return initErr
}

func Get() *Config {
	return configPtr.Load()
}

func CheckCooperative() (bool, string) {
	cfg := Get()
	if cfg == nil {
		return false, ""
	}
	cp := cfg.OperationMode == "cooperative"
	if cp {
		return true, cfg.ChainOfInterest
	}
	return false, ""
}

// HopCoordDisabled reports whether hop coordination caches/locks should be bypassed.
func HopCoordDisabled() bool {
    cfg := Get()
    if cfg != nil {
        return cfg.DisableHopCoord
    }
    // Fallback to env var when no config has been initialized
    // RELAYER_DISABLE_HOP_COORD=1|true to disable
    v := strings.ToLower(os.Getenv("RELAYER_DISABLE_HOP_COORD"))
    return v == "1" || v == "true" || v == "yes"
}
