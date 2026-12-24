package sensor

import (
	"context"
	"strings"
	"time"

	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/logger"
)

// StoreSensorData saves the reading as the latest one and adds it to the
// current log window (see RunReadingLog). A value that is missing or impossible
// is saved as nil and recorded as a fault, so one failed sensor does not hide
// the readings of the others.
func (s service) StoreSensorData(ctx context.Context, req sensorEntity.StoreSensorDataRequest) error {
	now := time.Now()

	reading, faults := sanitizeReading(req)
	reading.UpdatedAt = now
	s.window.add(reading, faults)

	if err := s.Outbound.Cache.Sensor.SetSensorData(ctx, reading); err != nil {
		return err
	}

	fault := strings.Join(faults, "; ")
	if fault != "" {
		logger.Warn("invalid sensor reading", "fault", fault)
	}

	return s.Outbound.Cache.Sensor.MarkSeen(ctx, now, fault)
}

type IStoreSensorData interface {
	StoreSensorData(ctx context.Context, req sensorEntity.StoreSensorDataRequest) error
}
