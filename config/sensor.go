package config

import (
	"time"

	"github.com/spf13/viper"
)

const (
	defaultSensorOfflineTimeout = 30 * time.Second
	defaultSensorLogInterval    = 30 * time.Second
)

type SensorConfig struct {
	// OfflineTimeout is how long the sensor may go without sending data before
	// it is reported offline. Set it to about 3x the device's publish interval.
	OfflineTimeout time.Duration `mapstructure:"SENSOR_OFFLINE_TIMEOUT"`
	// LogInterval is the window each sensor_readings row averages over.
	LogInterval time.Duration `mapstructure:"SENSOR_LOG_INTERVAL"`
}

// LoadSensorConfig reads SENSOR_OFFLINE_TIMEOUT and SENSOR_LOG_INTERVAL as Go
// durations ("15s", "1m"). Each falls back to 30s when empty or not positive.
func LoadSensorConfig() SensorConfig {
	InitEnv()

	timeout := viper.GetDuration("SENSOR_OFFLINE_TIMEOUT")
	if timeout <= 0 {
		timeout = defaultSensorOfflineTimeout
	}

	logInterval := viper.GetDuration("SENSOR_LOG_INTERVAL")
	if logInterval <= 0 {
		logInterval = defaultSensorLogInterval
	}

	return SensorConfig{OfflineTimeout: timeout, LogInterval: logInterval}
}
