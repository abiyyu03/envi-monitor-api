package entity

import "time"

// Sensor is the latest reading. A nil value means that sensor failed to read.
type Sensor struct {
	Temperature   *float64  `json:"temperature"`
	Humidity      *float64  `json:"humidity"`
	AirQualityPPM *float64  `json:"air_quality_ppm"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SensorHealth is what the server knows about the device's liveness.
// A zero time means the event has not happened yet.
type SensorHealth struct {
	// LastSeen is when the last message arrived on the data topic, valid or not.
	LastSeen time.Time
	// Fault describes why the last reading was rejected; empty when it was valid.
	Fault string
	// Connection is the last state on the status topic ("online" or "offline"),
	// usually the broker publishing the device's Last Will when it drops.
	Connection   string
	ConnectionAt time.Time
}
