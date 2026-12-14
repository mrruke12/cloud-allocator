package transaction

import "context"

type Manager[T any] interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context, provider T) error) error
}
