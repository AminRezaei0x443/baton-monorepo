package types

import (
	"fmt"
	host "github.com/cosmos/ibc-go/v7/modules/core/24-host"
)

// DefaultIndex is the default global index
const DefaultIndex uint64 = 1

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		PortId:                 PortID,
		InvocationList:         []Invocation{},
		SentInvocationList:     []SentInvocation{},
		TimedoutInvocationList: []TimedoutInvocation{},
		// this line is used by starport scaffolding # genesis/types/default
		Params: DefaultParams(),
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	if err := host.PortIdentifierValidator(gs.PortId); err != nil {
		return err
	}
	// Check for duplicated ID in invocation
	invocationIdMap := make(map[uint64]bool)
	invocationCount := gs.GetInvocationCount()
	for _, elem := range gs.InvocationList {
		if _, ok := invocationIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for invocation")
		}
		if elem.Id >= invocationCount {
			return fmt.Errorf("invocation id should be lower or equal than the last id")
		}
		invocationIdMap[elem.Id] = true
	}
	// Check for duplicated ID in sentInvocation
	sentInvocationIdMap := make(map[uint64]bool)
	sentInvocationCount := gs.GetSentInvocationCount()
	for _, elem := range gs.SentInvocationList {
		if _, ok := sentInvocationIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for sentInvocation")
		}
		if elem.Id >= sentInvocationCount {
			return fmt.Errorf("sentInvocation id should be lower or equal than the last id")
		}
		sentInvocationIdMap[elem.Id] = true
	}
	// Check for duplicated ID in timedoutInvocation
	timedoutInvocationIdMap := make(map[uint64]bool)
	timedoutInvocationCount := gs.GetTimedoutInvocationCount()
	for _, elem := range gs.TimedoutInvocationList {
		if _, ok := timedoutInvocationIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for timedoutInvocation")
		}
		if elem.Id >= timedoutInvocationCount {
			return fmt.Errorf("timedoutInvocation id should be lower or equal than the last id")
		}
		timedoutInvocationIdMap[elem.Id] = true
	}
	// this line is used by starport scaffolding # genesis/types/validate

	return gs.Params.Validate()
}
