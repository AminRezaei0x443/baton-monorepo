package utils

import (
	"RelayerDeploy/config"
	"context"
	"errors"
	"fmt"
	"math/rand"
)

// Chooses two different chains at random
func TwoChains(ctx context.Context) (string, string, error) {
	// Choose the chains at random
	conf := config.GetConfig(ctx)
	if conf == nil {
		return "", "", errors.New("cannot get config")
	}

	conf.Lock()
	cache, err := conf.Read()
	conf.UnLock()
	if err != nil {
		fmt.Printf("Error: could not read config when making connections\n")
		return "", "", err
	}

	num_chains := len(cache.Chains)

	a_i := rand.Intn(num_chains)
	b_i := rand.Intn(num_chains)
	for b_i == a_i {
		b_i = rand.Intn(num_chains)
		a_i = rand.Intn(num_chains)
	}

	return cache.Chains[a_i].ChainID, cache.Chains[b_i].ChainID, nil
}
