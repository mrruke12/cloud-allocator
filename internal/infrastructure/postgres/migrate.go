package postgres

import (
	"cloud-allocator/internal/infrastructure/config"
	"errors"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func ApplyMigrations(dbCfg config.DBConfig) error {
	m, err := migrate.New(dbCfg.MigrationsSource(), dbCfg.ConnString())
	if err != nil {
		return err
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			slog.Info("Migrations are up to date")
			return nil
		}
		return err
	}

	slog.Info("Migrations applied successfully")
	return nil
}
