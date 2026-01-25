package context

func GetCtxKey(key string) ContextKey {
	return ContextKey{
		Key: key,
	}
}
