package types

import fmt "fmt"

const (
	// ModuleName defines the module name
	ModuleName = "mail"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key
	RouterKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_mail"

	// Version defines the current version the IBC module supports
	Version = "mail-1"

	// PortID is the default port id that module binds to
	PortID = "mail"
)

var (
	// PortKey defines the key to store the port ID in store
	PortKey = KeyPrefix("mail-port-")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

// Key for last block batch send was done in
func BatchSendLastBlockKey() []byte {
	return []byte("BatchSendLastBlockKey")
}

// Key for last batch send
func BatchSendKey() []byte {
	return []byte("BatchSendKey")
}

// Key for sequence number of messages from a given blockchain
func InboxSequenceKey(from string) []byte {
	return []byte(fmt.Sprintf("InboxSeq/%s", from))
}

// Key for inbox
func InboxKey(from string, seq uint64) []byte {
	return []byte(fmt.Sprintf("InboxKey/%s/%d", from, seq))
}

// Key for senders list
func FromListKey() []byte {
	return []byte("FromList")
}
