package postgres

import (
	"cloud-allocator/internal/infrastructure/config"
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, dbCfg config.DBConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dbCfg.ConnString())
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = dbCfg.MaxPoolConns

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	slog.Info("Postgres connection established", "db", dbCfg.DBName)

	return pool, nil
}
