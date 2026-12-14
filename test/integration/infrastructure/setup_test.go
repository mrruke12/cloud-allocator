//go:build integration

package infrastructure

import (
	"cloud-allocator/internal/infrastructure/postgres"
	"cloud-allocator/test"
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	pgContainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	pool      *pgxpool.Pool
	container *pgContainer.PostgresContainer
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		teardown(ctx)
	}()

	if err := setup(ctx); err != nil {
		slog.Error("could not setup tests", "error", err)
		return 1
	}

	return m.Run()
}

func setup(ctx context.Context) error {
	c, cfg, err := test.SetupPostgresContainer(ctx)
	container = c
	if err != nil {
		return err
	}

	if err := postgres.ApplyMigrations(cfg); err != nil {
		return err
	}

	pool, err = postgres.Connect(ctx, cfg)
	return err
}

func teardown(ctx context.Context) {
	if pool != nil {
		pool.Close()
	}

	if container != nil {
		if err := test.TerminatePostgresContainer(ctx, container); err != nil {
			slog.Error("could not terminate postgres container", "error", err)
		}
	}
}
