package config

import (
	"errors"
	"strings"

	"github.com/spf13/viper"
)

type CORSConfig struct {
	AllowOrigins []string `mapstructure:"CORS_ALLOW_ORIGINS"`
}

// LoadCORSConfig reads CORS_ALLOW_ORIGINS as a comma-separated list of origin URLs.
func LoadCORSConfig() (CORSConfig, error) {
	InitEnv()

	var origins []string
	for _, origin := range strings.Split(viper.GetString("CORS_ALLOW_ORIGINS"), ",") {
		origin = strings.TrimSuffix(strings.TrimSpace(origin), "/")
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return CORSConfig{}, errors.New("CORS_ALLOW_ORIGINS is not set")
	}

	return CORSConfig{AllowOrigins: origins}, nil
}
