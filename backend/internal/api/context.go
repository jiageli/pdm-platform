package api

import "context"

func contextWithValue(parent context.Context, key, val any) context.Context {
	return context.WithValue(parent, key, val)
}
