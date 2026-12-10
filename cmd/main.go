package main

import (
	"cloud-allocator/internal/infrastructure/config"
	"cloud-allocator/internal/infrastructure/http"
	"cloud-allocator/internal/infrastructure/postgres"
	"context"
)

func pp(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	err := config.LoadEnvironment()
	pp(err)

	appCfg, err := config.GetAppConfig()
	pp(err)

	dbCfg, err := config.GetDBConfig()
	pp(err)

	err = postgres.ApplyMigrations(dbCfg)
	pp(err)

	pool, err := postgres.Connect(context.Background(), dbCfg)
	pp(err)

	err = pool.Ping(context.Background())
	pp(err)

	defer pool.Close()

	err = http.Run(appCfg.Address())
	pp(err)
}
