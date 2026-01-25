package types

import (
	"fmt"
	"time"
)

// DefaultIndex is the default global index
const DefaultIndex uint64 = 1

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		RootHashList: []RootHash{},
		// this line is used by starport scaffolding # genesis/types/default
		Params: DefaultParams(),
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	// Check for duplicated ID in rootHash
	rootHashIdMap := make(map[uint64]bool)
	rootHashCount := gs.GetRootHashCount()
	for _, elem := range gs.RootHashList {
		if _, ok := rootHashIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for rootHash")
		}
		if elem.Id >= rootHashCount {
			return fmt.Errorf("rootHash id should be lower or equal than the last id")
		}
		rootHashIdMap[elem.Id] = true
	}
	// this line is used by starport scaffolding # genesis/types/validate
	time.Now()
	return gs.Params.Validate()
}
