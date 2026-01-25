package types

import "fmt"

const (
	// ModuleName defines the module name
	ModuleName = "splitter"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key
	RouterKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_splitter"

	// Version defines the current version the IBC module supports
	Version = "splitter-1"

	// PortID is the default port id that module binds to
	PortID = "splitter"

	// Location of channel/chain-id map
	ChannelChainKey = "ccmap"
)

var (
	// PortKey defines the key to store the port ID in store
	PortKey = KeyPrefix("splitter-port-")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

// SelfChannelAckKey store self consensus state for given channel ack
func SelfChannelAckKey(port string, channel string) []byte {
	return []byte(fmt.Sprintf("channel/ack/self/%s/%s", port, channel))
}

// SelfChannelConfirmKey store self consensus state for given channel confirm
func SelfChannelConfirmKey(port string, channel string) []byte {
	return []byte(fmt.Sprintf("channel/confirm/self/%s/%s", port, channel))
}

// ChannelAckKey store counterparty consensus state for given channel ack
func ChannelAckKey(port string, channel string) []byte {
	return []byte(fmt.Sprintf("channel/ack/other/%s/%s", port, channel))
}

// ChannelConfirmKey store counterparty consensus state for given channel confirm
func ChannelConfirmKey(port string, channel string) []byte {
	return []byte(fmt.Sprintf("channel/confirm/other/%s/%s", port, channel))
}
