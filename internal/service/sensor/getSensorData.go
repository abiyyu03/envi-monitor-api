package sensor

import (
	"context"
	"errors"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

	"github.com/redis/go-redis/v9"
)

// GetSensorData returns the last valid reading with the sensor's health. When
// no valid reading is stored yet, the readings are zero and the health says
// why (offline, or a fault such as a field the device keeps sending as null).
func (s service) GetSensorData(ctx context.Context, req sensorEntity.GetSensorDataRequest) (sensorEntity.GetSensorDataResponse, error) {
	var response sensorEntity.GetSensorDataResponse

	sensorData, err := s.Outbound.Cache.Sensor.GetSensorData(ctx)
	if errors.Is(err, redis.Nil) {
		sensorData = outboundEntity.Sensor{}
	} else if err != nil {
		return response, err
	}

	health, err := s.health(ctx)
	if err != nil {
		return response, err
	}

	response = sensorEntity.GetSensorDataResponse{
		Temperature:   sensorData.Temperature,
		Humidity:      sensorData.Humidity,
		AirQualityPPM: sensorData.AirQualityPPM,
		UpdatedAt:     sensorData.UpdatedAt,
		Health:        health,
	}

	return response, nil
}

type IGetSensorData interface {
	GetSensorData(ctx context.Context, req sensorEntity.GetSensorDataRequest) (sensorEntity.GetSensorDataResponse, error)
}
