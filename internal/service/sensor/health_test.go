package sensor

import (
	"testing"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
)

func ptr(f float64) *float64 { return &f }

func TestValidateReading(t *testing.T) {
	valid := sensorEntity.StoreSensorDataRequest{Temperature: ptr(27.5), Humidity: ptr(60), AirQualityPPM: ptr(400)}

	tests := []struct {
		name      string
		edit      func(*sensorEntity.StoreSensorDataRequest)
		wantFault bool
	}{
		{"valid", func(*sensorEntity.StoreSensorDataRequest) {}, false},
		{"zero values are valid", func(r *sensorEntity.StoreSensorDataRequest) {
			r.Temperature, r.Humidity, r.AirQualityPPM = ptr(0), ptr(0), ptr(0)
		}, false},
		{"temperature null", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = nil }, true},
		{"humidity null", func(r *sensorEntity.StoreSensorDataRequest) { r.Humidity = nil }, true},
		{"air quality null", func(r *sensorEntity.StoreSensorDataRequest) { r.AirQualityPPM = nil }, true},
		{"temperature too high", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = ptr(999) }, true},
		{"temperature too low", func(r *sensorEntity.StoreSensorDataRequest) { r.Temperature = ptr(-999) }, true},
		{"humidity above 100", func(r *sensorEntity.StoreSensorDataRequest) { r.Humidity = ptr(101) }, true},
		{"negative ppm", func(r *sensorEntity.StoreSensorDataRequest) { r.AirQualityPPM = ptr(-1) }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := valid
			tt.edit(&req)
			fault := validateReading(req)
			if (fault != "") != tt.wantFault {
				t.Errorf("validateReading() = %q, want fault: %v", fault, tt.wantFault)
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
