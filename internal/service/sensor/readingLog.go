package sensor

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	"go-projects/envi-monitor/pkg/logger"
)

const insertTimeout = 5 * time.Second

type mean struct {
	total float64
	n     int
}

func (m *mean) add(v *float64) {
	if v != nil {
		m.total += *v
		m.n++
	}
}

func (m mean) value() *float64 {
	if m.n == 0 {
		return nil
	}
	v := m.total / float64(m.n)
	return &v
}

// readingWindow collects the readings that arrive during one log interval.
// It is shared between the MQTT handler and RunReadingLog.
type readingWindow struct {
	mu  sync.Mutex
	acc windowTotals
}

type windowTotals struct {
	temperature, humidity, aqi mean
	faults                     []string
	samples                    int
}

func (w *readingWindow) add(reading outboundEntity.Sensor, faults []string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	a := &w.acc
	a.temperature.add(reading.Temperature)
	a.humidity.add(reading.Humidity)
	a.aqi.add(reading.AirQualityPPM)
	for _, f := range faults {
		if !slices.Contains(a.faults, f) {
			a.faults = append(a.faults, f)
		}
	}
	a.samples++
}

// flush returns the window's averages as a row starting at start and resets
// the window. ok is false when nothing arrived, so no row is written.
func (w *readingWindow) flush(start time.Time) (row outboundEntity.SensorReading, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	a := w.acc
	w.acc = windowTotals{}

	if a.samples == 0 {
		return row, false
	}

	row = outboundEntity.SensorReading{
		RecordedAt:    start,
		Temperature:   a.temperature.value(),
		Humidity:      a.humidity.value(),
		AirQualityPPM: a.aqi.value(),
		Samples:       a.samples,
	}
	if len(a.faults) > 0 {
		fault := strings.Join(a.faults, "; ")
		row.Fault = &fault
	}
	return row, true
}

// RunReadingLog writes one sensor_readings row per log interval until ctx is
// done. Windows are aligned to the clock (with 30s: :00 and :30), so rows from
// different runs line up. A failed insert is logged and that window is lost;
// it never blocks the MQTT handler or the latest reading in Redis.
func (s service) RunReadingLog(ctx context.Context) {
	logger.Info("sensor reading log started", "interval", s.logInterval)

	start := time.Now().Truncate(s.logInterval)
	for {
		next := start.Add(s.logInterval)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(next)):
		}

		if row, ok := s.window.flush(start); ok {
			insertCtx, cancel := context.WithTimeout(ctx, insertTimeout)
			if err := s.Outbound.Repository.Sensor.InsertReading(insertCtx, row); err != nil {
				logger.Error("failed to log sensor reading", "recorded_at", row.RecordedAt, "error", err)
			}
			cancel()
		}
		start = next
	}
}

type IReadingLog interface {
	RunReadingLog(ctx context.Context)
}
