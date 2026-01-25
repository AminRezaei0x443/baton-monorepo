package config

import (
	"context"

	deployctx "RelayerDeploy/context"
)

func GetConfig(ctx context.Context) *Config {
	conf_value, ok := ctx.Value(deployctx.GetCtxKey(CTX_CONFIG)).(*Config)
	if !ok {
		return nil
	}

	return conf_value
}
