package pkg

import (
	"go-projects/envi-monitor/config"
)

type Package struct {
	DB    *SQL
	Cache *Redis
	MQTT  *MQTT
}

func NewPackage() (Package, error) {
	config.InitEnv()

	var (
		postgresCfg = config.LoadPostgresConfig()
		redisCfg    = config.LoadRedisConfig()
		mqttCfg     = config.LoadMQTTConfig()
	)

	sql, err := NewSQL(postgresCfg)
	if err != nil {
		return Package{}, err
	}

	// before anything can read or write a table that does not exist yet
	if err := Migrate(postgresCfg); err != nil {
		return Package{}, err
	}

	cache, err := NewRedis(redisCfg)
	if err != nil {
		return Package{}, err
	}

	mqttClient, err := NewMQTT(mqttCfg)
	if err != nil {
		return Package{}, err
	}

	return Package{
		DB:    sql,
		Cache: cache,
		MQTT:  mqttClient,
	}, nil
}
