package main

import (
	"cloud-allocator/internal/application/allocation"
	"cloud-allocator/internal/infrastructure/config"
	"cloud-allocator/internal/infrastructure/http"
	"cloud-allocator/internal/infrastructure/postgres"
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func pp(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	err := config.LoadEnvironment()
	pp(err)

	appCfg, err := config.GetAppConfig()
	pp(err)

	dbCfg, err := config.GetDBConfig()
	pp(err)

	err = postgres.ApplyMigrations(dbCfg)
	pp(err)

	pool, err := postgres.Connect(ctx, dbCfg)
	pp(err)

	err = pool.Ping(ctx)
	pp(err)

	defer pool.Close()

	factory := func(db postgres.Querier) *allocation.ServiceProvider {
		return &allocation.ServiceProvider{
			NodeRepo:       postgres.NewNodeRepository(db),
			TenantRepo:     postgres.NewTenantRepository(db),
			AllocationRepo: postgres.NewAllocationRepository(db),
		}
	}

	// init usecase
	_ = allocation.NewUseCase(postgres.NewTxManager(pool, factory))

	done, shutdown := http.Run(ctx, appCfg.Address())

	select {
	case <-ctx.Done():
	case <-done:
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	shutdown(shutdownCtx)
}
