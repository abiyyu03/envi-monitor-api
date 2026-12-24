package sensor

import (
	"context"
	"errors"

	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

	"github.com/redis/go-redis/v9"
)

// GetSensorData returns the latest reading with the sensor's health. Before the
// first reading arrives, every value and UpdatedAt are null and the health
// says why.
func (s service) GetSensorData(ctx context.Context, req sensorEntity.GetSensorDataRequest) (sensorEntity.GetSensorDataResponse, error) {
	var response sensorEntity.GetSensorDataResponse

	sensorData, err := s.Outbound.Cache.Sensor.GetSensorData(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return response, err
	}

	health, err := s.health(ctx)
	if err != nil {
		return response, err
	}

	response = sensorEntity.GetSensorDataResponse{
		Temperature:      sensorData.Temperature,
		Humidity:         sensorData.Humidity,
		AirQualityPPM:    sensorData.AirQualityPPM,
		DewPoint:         dewPoint(sensorData.Temperature, sensorData.Humidity),
		AbsoluteHumidity: absoluteHumidity(sensorData.Temperature, sensorData.Humidity),
		Health:           health,
	}
	if !sensorData.UpdatedAt.IsZero() {
		response.UpdatedAt = &sensorData.UpdatedAt
	}

	return response, nil
}

type IGetSensorData interface {
	GetSensorData(ctx context.Context, req sensorEntity.GetSensorDataRequest) (sensorEntity.GetSensorDataResponse, error)
}
