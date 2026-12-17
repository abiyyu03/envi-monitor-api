package config

import (
	"go-projects/envi-monitor/pkg/logger"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	PostgresConfig
	RedisConfig
}

func InitEnv() {
	err := godotenv.Load(".env")
	if err != nil {
		logger.Fatal("failed to load .env file", "error", err)
	}

	viper.AutomaticEnv()
}
