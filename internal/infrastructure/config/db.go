package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type DBConfig struct {
	Host           string `env:"DB_HOST,required"`
	Port           int    `env:"DB_PORT,required"`
	User           string `env:"DB_USER,required"`
	Password       string `env:"DB_PASSWORD,required"`
	DBName         string `env:"DB_DBNAME,required"`
	SSL            string `env:"DB_SSL,required"`
	MigrationsPath string `env:"DB_MIGRATIONS_PATH,required"`
	MaxPoolConns   int32  `env:"DB_MAXPOOLCONNS,required" envDefault:"5"`
}

func GetDBConfig() (DBConfig, error) {
	return env.ParseAs[DBConfig]()
}

func (c *DBConfig) ConnString() string {
	return fmt.Sprintf(
		`postgresql://%s:%s@%s:%d/%s?sslmode=%s`,
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.DBName,
		c.SSL,
	)
}

func (c *DBConfig) MigrationsSource() string {
	return fmt.Sprintf(`file://%v`, c.MigrationsPath)
}
