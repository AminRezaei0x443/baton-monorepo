package keeper

import (
	"github.com/sdavidson1177/baton/x/router/types"
)

var _ types.QueryServer = Keeper{}
