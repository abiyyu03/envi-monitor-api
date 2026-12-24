package config

import (
	"errors"
	"io/fs"

	"go-projects/envi-monitor/pkg/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	PostgresConfig
	RedisConfig
}

// InitEnv makes the settings readable through viper. They come from environment
// variables; a .env file in the working directory, if there is one, fills in
// the ones that are not set (used for local development).
func InitEnv() {
	if err := loadDotEnv(".env"); err != nil {
		logger.Fatal("failed to load .env file", "error", err)
	}

	viper.AutomaticEnv()
}

// loadDotEnv loads path without overriding variables that are already set.
// A missing file is fine; one that cannot be read or parsed is an error.
func loadDotEnv(path string) error {
	if err := godotenv.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
