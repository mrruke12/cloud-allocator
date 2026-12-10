package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type AppConfig struct {
	Env  string `env:"APP_ENV" envDefault:"dev"`
	Port int    `env:"SERVER_PORT,required"`
}

func GetAppConfig() (AppConfig, error) {
	return env.ParseAs[AppConfig]()
}

func (c *AppConfig) Address() string {
	return fmt.Sprintf(":%v", c.Port)
}
