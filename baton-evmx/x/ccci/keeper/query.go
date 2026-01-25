package keeper

import (
	"baton/x/ccci/types"
)

var _ types.QueryServer = Keeper{}
