package sensor

import (
	"context"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/logger"
)

// StoreSensorData saves a valid reading. Every message, valid or not, counts
// as a sign of life; an invalid one is recorded as a fault and leaves the last
// valid reading in place.
func (s service) StoreSensorData(ctx context.Context, req sensorEntity.StoreSensorDataRequest) error {
	now := time.Now()

	fault := validateReading(req)
	if fault == "" {
		err := s.Outbound.Cache.Sensor.SetSensorData(ctx, outboundEntity.Sensor{
			Temperature:   *req.Temperature,
			Humidity:      *req.Humidity,
			AirQualityPPM: *req.AirQualityPPM,
			UpdatedAt:     now,
		})
		if err != nil {
			return err
		}
	} else {
		logger.Warn("invalid sensor reading", "fault", fault)
	}

	return s.Outbound.Cache.Sensor.MarkSeen(ctx, now, fault)
}

type IStoreSensorData interface {
	StoreSensorData(ctx context.Context, req sensorEntity.StoreSensorDataRequest) error
}
