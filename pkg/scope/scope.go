package scope

import (
	"context"

	"github.com/google/uuid"
)

type key string

const (
	userKey    key = "user_id"
	requestKey key = "request_id"
)

func WithUser(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey, id)
}

func User(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(userKey).(uuid.UUID)
	return v, ok
}

func MustUser(ctx context.Context) uuid.UUID {
	v, ok := User(ctx)
	if !ok {
		panic("scope: user missing from context")
	}
	return v
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey, id)
}

func RequestID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestKey).(string)
	return v, ok
}

func MustRequestID(ctx context.Context) string {
	v, ok := RequestID(ctx)
	if !ok {
		panic("scope: request_id missing from context")
	}
	return v
}
