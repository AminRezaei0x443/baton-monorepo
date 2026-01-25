package utils

import (
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

const (
	SERVICE_BATON   = "baton"
	SERVICE_LEADER  = "leader"
	SERVICE_PEER    = "peer"
	SERVICE_RELAYER = "relayer"
)

const (
	GENESIS_LOCATION = "/root/.baton/config/genesis.json"
	CONFIG_LOCATION  = "/root/.baton/config/config.toml"
)

type HostContainer struct {
	Container types.Container
	Host      string
}

type ChainProcessor struct {
	ChainID   string
	Container types.Container
	Cli       *client.Client
}

type RelayerProcessor struct {
	ID        string
	Container types.Container
	Cli       *client.Client
}

type ChainProcessors map[string]ChainProcessor
type RelayerProcessors map[string]RelayerProcessor
