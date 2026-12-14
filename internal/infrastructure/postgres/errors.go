package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func handleAsPgErr(err error, handler func(pgErr *pgconn.PgError) error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		return handler(pgErr)
	}

	return err
}
