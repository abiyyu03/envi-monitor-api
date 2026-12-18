package sensor

import (
	"context"
	"encoding/json"
	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
)

const sensorKey = "sensor:data"

func (c sensorCache) SetSensorData(ctx context.Context, data outboundEntity.Sensor) error {
	val, err := json.Marshal(&data)
	if err != nil {
		return err
	}

	_, err = c.pkg.Cache.Client.Set(ctx, sensorKey, val, 0).Result()
	return err
}

type ISetSensorData interface {
	SetSensorData(ctx context.Context, data outboundEntity.Sensor) error
}
