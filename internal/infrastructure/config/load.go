package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadEnvironment() error {
	if os.Getenv("APP_ENV") == "prod" {
		return nil
	}

	return godotenv.Load()
}
