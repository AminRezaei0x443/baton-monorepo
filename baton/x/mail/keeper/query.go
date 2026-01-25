package keeper

import (
	"baton/x/mail/types"
)

var _ types.QueryServer = Keeper{}
