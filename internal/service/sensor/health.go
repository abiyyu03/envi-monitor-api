package sensor

import (
	"context"
	"fmt"
	"math"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/logger"
)

// Physically possible ranges. A reading outside them means the sensor is
// broken or disconnected, not that the room is that hot or humid.
const (
	minTemperature = -40.0
	maxTemperature = 125.0
	minHumidity    = 0.0
	maxHumidity    = 100.0
	minAirQuality  = 0.0
)

const monitorInterval = time.Second

// sanitizeReading keeps each value that is present and within its range, and
// returns a fault for each one that is not.
func sanitizeReading(req sensorEntity.StoreSensorDataRequest) (outboundEntity.Sensor, []string) {
	var faults []string

	check := func(name string, v *float64, min, max float64) *float64 {
		switch {
		case v == nil:
			faults = append(faults, name+" reading missing")
			return nil
		case *v < min || *v > max:
			faults = append(faults, fmt.Sprintf("%s out of range: %g", name, *v))
			return nil
		}
		return v
	}

	reading := outboundEntity.Sensor{
		Temperature:   check("temperature", req.Temperature, minTemperature, maxTemperature),
		Humidity:      check("humidity", req.Humidity, minHumidity, maxHumidity),
		AirQualityPPM: check("air quality", req.AirQualityPPM, minAirQuality, math.Inf(1)),
	}

	return reading, faults
}

// evaluateHealth turns what the server knows about the device into a status.
// Being offline outranks a fault: a dead device's last fault is no longer news.
func evaluateHealth(h outboundEntity.SensorHealth, now time.Time, timeout time.Duration) sensorEntity.Health {
	if h.LastSeen.IsZero() {
		return sensorEntity.Health{Status: sensorEntity.StatusOffline, Reason: sensorEntity.ReasonNoData}
	}

	health := sensorEntity.Health{LastSeen: &h.LastSeen}

	switch {
	// The Last Will only counts if no data has arrived since: a device that
	// reconnects but never publishes "online" comes back with its next reading.
	case h.Connection == sensorEntity.ConnectionOffline && !h.ConnectionAt.Before(h.LastSeen):
		health.Status, health.Reason = sensorEntity.StatusOffline, sensorEntity.ReasonDisconnected
	case now.Sub(h.LastSeen) > timeout:
		health.Status, health.Reason = sensorEntity.StatusOffline, sensorEntity.ReasonTimeout
	case h.Fault != "":
		health.Status, health.Reason = sensorEntity.StatusFault, h.Fault
	default:
		health.Status = sensorEntity.StatusOnline
	}

	return health
}

func (s service) health(ctx context.Context) (sensorEntity.Health, error) {
	h, err := s.Outbound.Cache.Sensor.GetSensorHealth(ctx)
	if err != nil {
		return sensorEntity.Health{}, err
	}
	return evaluateHealth(h, time.Now(), s.offlineTimeout), nil
}

// MonitorHealth checks the sensor every second until ctx is done and logs each
// change of status, so an outage shows up in the logs within about a second
// of being detected. Alerting (mail, chat) belongs where the warning is logged.
func (s service) MonitorHealth(ctx context.Context) {
	ticker := time.NewTicker(monitorInterval)
	defer ticker.Stop()

	logger.Info("sensor health monitor started", "offline_timeout", s.offlineTimeout)

	var last sensorEntity.Health
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		current, err := s.health(ctx)
		if err != nil {
			logger.Error("sensor health check failed", "error", err)
			continue
		}
		if current.Status == last.Status && current.Reason == last.Reason {
			continue
		}

		args := []any{"status", current.Status, "reason", current.Reason, "previous", last.Status}
		if current.LastSeen != nil {
			args = append(args, "last_seen", *current.LastSeen)
		}
		if current.Status == sensorEntity.StatusOnline {
			logger.Info("sensor is online", args...)
		} else {
			logger.Warn("sensor is not healthy", args...)
		}
		last = current
	}
}

func (s service) UpdateConnection(ctx context.Context, req sensorEntity.UpdateConnectionRequest) error {
	switch req.State {
	case sensorEntity.ConnectionOnline, sensorEntity.ConnectionOffline:
	default:
		return fmt.Errorf("unknown connection state %q", req.State)
	}
	return s.Outbound.Cache.Sensor.SetConnection(ctx, req.State, time.Now())
}

type ISensorHealth interface {
	MonitorHealth(ctx context.Context)
	UpdateConnection(ctx context.Context, req sensorEntity.UpdateConnectionRequest) error
}
