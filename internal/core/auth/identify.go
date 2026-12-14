package core_auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrUnauthorized = errors.New("unathorized")
	ErrUnavailable  = errors.New("auth unavailable")
)

type Identify struct {
	UserID  uuid.UUID
	IsAdmin bool
}

func (i Identify) CanAccessUser(target uuid.UUID) bool {
	return i.IsAdmin || i.UserID == target
}

type ctxKey struct{}

func WithIdentify(ctx context.Context, id Identify) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

func FromContext(ctx context.Context) (Identify, bool) {
	id, ok := ctx.Value(ctxKey{}).(Identify)
	return id, ok
}
