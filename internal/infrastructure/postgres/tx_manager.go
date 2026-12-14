package postgres

import (
	"cloud-allocator/internal/application/transaction"
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxManager[T any] struct {
	db      *pgxpool.Pool
	factory func(Querier) T
}

func NewTxManager[T any](db *pgxpool.Pool, factory func(Querier) T) transaction.Manager[T] {
	return &TxManager[T]{
		db:      db,
		factory: factory,
	}
}

func (m *TxManager[T]) WithTransaction(ctx context.Context, fn func(ctx context.Context, provider T) error) error {
	return pgx.BeginFunc(ctx, m.db, func(tx pgx.Tx) error {
		return fn(ctx, m.factory(tx))
	})
}
