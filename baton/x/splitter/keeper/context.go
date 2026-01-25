package keeper

const (
	UserContextKey  = "UserContextKey"
	ChannelsSentKey = "ChannelsSentKey"
)

type UserContext struct {
	address string
}

type ChannelsSent struct {
	channel_ids []string
}
