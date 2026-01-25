package keeper

import (
	"baton/x/evme/types"
)

var _ types.QueryServer = Keeper{}
