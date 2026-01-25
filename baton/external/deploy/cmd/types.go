package cmd

import "sync"

type KeyJSON struct {
	Name          string `json:"name"`
	Type          string `json:"type"`
	Address       string `json:"address"`
	PubKey        string `json:"pubkey"`
	Mnemonic      string `json:"mnemonic"`
	ContainerName string
}

// Slice of slice of keys. Element of outer slice is for
// each relayer replica.
type CalibrateAcc struct {
	Keys     [][]*KeyJSON // dim. 0 baton, dim 1 relayers
	Replicas uint64
	Wg       sync.WaitGroup
}

func NewCalibrateAcc(replicas uint64, num_chains uint64) *CalibrateAcc {
	ca := &CalibrateAcc{}
	ca.Keys = make([][]*KeyJSON, num_chains)
	for i := range ca.Keys {
		ca.Keys[i] = make([]*KeyJSON, 0)
	}
	ca.Wg = sync.WaitGroup{}
	ca.Replicas = replicas
	return ca
}
