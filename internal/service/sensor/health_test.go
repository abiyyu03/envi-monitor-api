package sensor

import (
	"testing"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
)

func ptr(f float64) *float64 { return &f }

func TestSanitizeReading(t *testing.T) {
	valid := sensorEntity.StoreSensorDataRequest{Temperature: ptr(27.5), Humidity: ptr(60), AirQualityPPM: ptr(400)}

	tests := []struct {
		name string
		edit func(*sensorEntity.StoreSensorDataRequest)
		// which values should be dropped (temperature, humidity, air quality)
		wantNil    [3]bool
		wantFaults int
	}{
		{"valid", func(*sensorEntity.StoreSensorDataRequest) {}, [3]bool{}, 0},
		{"zero values are valid", func(r *sensorEntity.StoreSensorDataRequest) {
			r.Temperature, r.Humidity, r.AirQualityPPM = ptr(0), ptr(0), ptr(0)
		}, [3]bool{}, 0},
		{"air quality null keeps the others", func(r *sensorEntity.StoreSensorDataRequest) { r.AirQualityPPM = nil }, [3]bool{false, false, true}, 1},
		{"temperature null", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = nil }, [3]bool{true, false, false}, 1},
		{"humidity null", func(r *sensorEntity.StoreSensorDataRequest) { r.Humidity = nil }, [3]bool{false, true, false}, 1},
		{"temperature too high", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = ptr(999) }, [3]bool{true, false, false}, 1},
		{"temperature too low", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = ptr(-999) }, [3]bool{true, false, false}, 1},
		{"humidity above 100", func(r *sensorEntity.StoreSensorDataRequest) { r.Humidity = ptr(101) }, [3]bool{false, true, false}, 1},
		{"negative ppm", func(r *sensorEntity.StoreSensorDataRequest) { r.AirQualityPPM = ptr(-1) }, [3]bool{false, false, true}, 1},
		{"everything missing", func(r *sensorEntity.StoreSensorDataRequest) {
			r.Temperature, r.Humidity, r.AirQualityPPM = nil, nil, nil
		}, [3]bool{true, true, true}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := valid
			tt.edit(&req)
			got, faults := sanitizeReading(req)

			gotNil := [3]bool{got.Temperature == nil, got.Humidity == nil, got.AirQualityPPM == nil}
			if gotNil != tt.wantNil {
				t.Errorf("dropped = %v, want %v", gotNil, tt.wantNil)
			}
			if len(faults) != tt.wantFaults {
				t.Errorf("faults = %q, want %d", faults, tt.wantFaults)
			}
			if !gotNil[0] && *got.Temperature != *req.Temperature {
				t.Errorf("temperature = %v, want %v", *got.Temperature, *req.Temperature)
			}
		})
	}
}

func TestEvaluateHealth(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	timeout := 30 * time.Second
	ago := func(d time.Duration) time.Time { return now.Add(-d) }

	tests := []struct {
		name       string
		health     outboundEntity.SensorHealth
		wantStatus string
		wantReason string
	}{
		{"never seen", outboundEntity.SensorHealth{}, sensorEntity.StatusOffline, sensorEntity.ReasonNoData},
		{"fresh data", outboundEntity.SensorHealth{LastSeen: ago(5 * time.Second)}, sensorEntity.StatusOnline, ""},
		{"exactly at timeout", outboundEntity.SensorHealth{LastSeen: ago(timeout)}, sensorEntity.StatusOnline, ""},
		{"past timeout", outboundEntity.SensorHealth{LastSeen: ago(timeout + time.Second)}, sensorEntity.StatusOffline, sensorEntity.ReasonTimeout},
		{"last will after last data", outboundEntity.SensorHealth{
			LastSeen: ago(5 * time.Second), Connection: sensorEntity.ConnectionOffline, ConnectionAt: ago(time.Second),
		}, sensorEntity.StatusOffline, sensorEntity.ReasonDisconnected},
		{"data after last will", outboundEntity.SensorHealth{
			LastSeen: ago(time.Second), Connection: sensorEntity.ConnectionOffline, ConnectionAt: ago(5 * time.Second),
		}, sensorEntity.StatusOnline, ""},
		{"online after last will", outboundEntity.SensorHealth{
			LastSeen: ago(5 * time.Second), Connection: sensorEntity.ConnectionOnline, ConnectionAt: ago(time.Second),
		}, sensorEntity.StatusOnline, ""},
		{"fault while connected", outboundEntity.SensorHealth{
			LastSeen: ago(time.Second), Fault: "humidity reading missing",
		}, sensorEntity.StatusFault, "humidity reading missing"},
		{"timeout outranks fault", outboundEntity.SensorHealth{
			LastSeen: ago(time.Minute), Fault: "humidity reading missing",
		}, sensorEntity.StatusOffline, sensorEntity.ReasonTimeout},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluateHealth(tt.health, now, timeout)
			if got.Status != tt.wantStatus || got.Reason != tt.wantReason {
				t.Errorf("evaluateHealth() = (%q, %q), want (%q, %q)", got.Status, got.Reason, tt.wantStatus, tt.wantReason)
			}
		})
	}
}
