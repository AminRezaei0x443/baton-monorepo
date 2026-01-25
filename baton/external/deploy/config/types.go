package config

import (
	"os"
	"sync"
)

const CTX_CONFIG_FILE = "config_file"
const CTX_CONFIG = "config"
const BATON_CONFIG_ENV = "BATON_CONFIG_ENV"
const DEFAULT_CONFIG = "./deploy_config.json"

type CounterpartyInfo struct {
	ChainID      string `json:"chain_id"`
	ChannelID    string `json:"channel_id"`
	ClientID     string `json:"client_id"`
	ConnectionID string `json:"connection_id"`
	PortID       string `json:"port_id"`
}

type ConnCounterpartyInfo struct {
	ChainID      string
	ClientID     string `json:"client_id"`
	ConnectionID string `json:"connection_id"`
}

type ConnectionInfo struct {
	ChainID      string
	ConnectionID string               `json:"id"`
	ClientID     string               `json:"client_id"`
	Counterparty ConnCounterpartyInfo `json:"counterparty"`
	State        string               `json:"state"`
}

type Connection struct {
	Connection ConnectionInfo `json:"connection"`
}

type ChannelInfo struct {
	ChainID        string           `json:"chain_id"`
	ChannelID      string           `json:"channel_id"`
	ClientID       string           `json:"client_id"`
	ConnectionHops []string         `json:"connection_hops"`
	Counterparty   CounterpartyInfo `json:"counterparty"`
	Ordering       string           `json:"ordering"`
	PortID         string           `json:"port_id"`
	State          string           `json:"state"`
	Version        string           `json:"version"`
}

type ChannelsInfo struct {
	Channels []ChannelInfo
}

type ChainData struct {
	ChainID  string
	Hostname string
	Seed     string
}

type Neighbour struct {
	ChainID   string
	RelayerID string
}

type ConfigData struct {
	Chains          []ChainData
	NumPeers        uint64
	ChainNeighbours map[string][]Neighbour // maps chain id to chain ids
	Connected       bool
	ChainChannels   map[string]ChannelsInfo // maps chain id to channel ids
}

type Config struct {
	mu       sync.Mutex
	Filename string
	File     *os.File
	Data     ConfigData
}
