package config

import (
	"time"

	"github.com/spf13/viper"
)

const defaultSensorOfflineTimeout = 30 * time.Second

type SensorConfig struct {
	// OfflineTimeout is how long the sensor may go without sending data before
	// it is reported offline. Set it to about 3x the device's publish interval.
	OfflineTimeout time.Duration `mapstructure:"SENSOR_OFFLINE_TIMEOUT"`
}

// LoadSensorConfig reads SENSOR_OFFLINE_TIMEOUT as a Go duration ("15s", "1m").
// It falls back to 30s when the value is empty or not a positive duration.
func LoadSensorConfig() SensorConfig {
	InitEnv()

	timeout := viper.GetDuration("SENSOR_OFFLINE_TIMEOUT")
	if timeout <= 0 {
		timeout = defaultSensorOfflineTimeout
	}

	return SensorConfig{OfflineTimeout: timeout}
}
