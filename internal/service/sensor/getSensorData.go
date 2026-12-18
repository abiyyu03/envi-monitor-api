package sensor

import (
	"context"
	"errors"

	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

	"github.com/redis/go-redis/v9"
)

func (s service) GetSensorData(ctx context.Context, req sensorEntity.GetSensorDataRequest) (sensorEntity.GetSensorDataResponse, error) {
	var response sensorEntity.GetSensorDataResponse

	sensorData, err := s.Outbound.Cache.Sensor.GetSensorData(ctx)
	if errors.Is(err, redis.Nil) {
		return response, sensorEntity.ErrNoSensorData
	}
	if err != nil {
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
