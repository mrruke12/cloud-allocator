package test

import (
	"cloud-allocator/internal/infrastructure/config"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/log"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

func SetupPostgresContainer(ctx context.Context) (*postgres.PostgresContainer, config.DBConfig, error) {
	cfg := config.DBConfig{
		User:           "postgres",
		Password:       "postgres",
		DBName:         "main",
		SSL:            "disable",
		MigrationsPath: "../../../internal/infrastructure/postgres/migrations",
		MaxPoolConns:   5,
	}

	c, err := postgres.Run(
		ctx,
		"postgres:18-alpine",
		postgres.WithDatabase(cfg.DBName),
		postgres.WithUsername(cfg.User),
		postgres.WithPassword(cfg.Password),
		testcontainers.WithLogger(log.NewNoopLogger()),
		postgres.BasicWaitStrategies(),
	)

	if err != nil {
		return nil, cfg, err
	}

	cfg.Host, err = c.Host(ctx)
	if err != nil {
		return c, cfg, err
	}

	port, err := c.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return c, cfg, err
	}

	cfg.Port = int(port.Num())

	return c, cfg, nil
}

func TerminatePostgresContainer(ctx context.Context, c *postgres.PostgresContainer) error {
	return c.Terminate(ctx)
}

func TruncateTables(db *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	sql := `
		DO $$ 
		DECLARE 
			r RECORD;
		BEGIN
			FOR r IN (SELECT tablename FROM pg_tables WHERE schemaname = 'public') LOOP
				EXECUTE 'TRUNCATE TABLE ' || quote_ident(r.tablename) || ' RESTART IDENTITY CASCADE;';
			END LOOP;
		END $$;
	`

	_, err := db.Exec(ctx, sql)

	return err
}
