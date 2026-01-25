package types

import (
	"fmt"
	"strconv"
)

const (
	// ModuleName defines the module name
	ModuleName = "router"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key
	RouterKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_router"

	// Version defines the current version the IBC module supports
	Version = "router-1"

	// PortID is the default port id that module binds to
	PortID = "router"
)

var (
	// PortKey defines the key to store the port ID in store
	PortKey = KeyPrefix("router-port-")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

// FloodTableKey returns the store key for the flood table
func FloodTableKey() []byte {
	return []byte("FloodTable")
}

// RoutingTableKey returns the store key for the routing table
func RoutingTableKey() []byte {
	return []byte("RoutingTable")
}

func RoutingEntryKey(chain_id string) []byte {
	return []byte(fmt.Sprintf("RoutingEntry/%s", chain_id))
}

func PathDistanceEntryKey(chain_id string) []byte {
	return []byte(fmt.Sprintf("PathDistanceEntry/%s", chain_id))
}

// ChannelListKey returns the store key for the list of channels
func ChannelListKey() []byte {
	return []byte("ChannelList")
}

// LastClientHeight store the last height for light client
func LastClientHeight(client_id string) []byte {
	return []byte("CurrentClientHeight/%s")
}

// FloodSeqKey stores the sequence number for flooding
func FloodSeqKey() []byte {
	return []byte("FloodSeq")
}

// FloodIndexKey stores the index for the flood table
func FloodIndexKey() []byte {
	return []byte("FloodTableIndex")
}

// FloodEntryKey stores the flood table entries
func FloodEntryKey(chain_id string) []byte {
	return []byte(fmt.Sprintf("FloodEntry/%s", chain_id))
}

// LSAKey stores the lsa for this chain
func LSAKey() []byte {
	return []byte("SelfLSA")
}

// KnownHeightKey returns key where latest known height of this chain is stored
// All light clients for neighbours have height >= this value.
func KnownHeightKey(seq int64) []byte {
	return []byte(fmt.Sprintf("KnownHeight/%s", strconv.FormatInt(seq, 10)))
}
