package types

import "fmt"

const (
	// ModuleName defines the module name
	ModuleName = "baton"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// RouterKey defines the module's message routing key
	RouterKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_baton"
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

func KeyChannelRequest(index uint64) []byte {
	return []byte(fmt.Sprintf("Baton/ChannelRequest/%d", index))
}

func KeyChannelRequestSeq() []byte {
	return []byte("Baton/ChannelRequestSeq")
}

func KeyChainsAvailable() []byte {
	return []byte("Baton/ChainLookup/all")
}

func KeyChainLookupSeq(chain_id, port string) []byte {
	return []byte(fmt.Sprintf("Baton/ChainLookup/%s/seq/%s", chain_id, port))
}

func KeyChainLookup(chain_id, port string, index uint64) []byte {
	return []byte(fmt.Sprintf("Baton/ChainLookup/%s/channel/%s/%d", chain_id, port, index))
}

func KeyChannelChainMapping(channel_id string) []byte {
	return []byte(fmt.Sprintf("Baton/Mapping/%s", channel_id))
}
