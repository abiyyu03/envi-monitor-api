package sensor

import (
	"errors"
	"time"
)

// ErrNoSensorData means the sensor has never sent a valid reading.
var ErrNoSensorData = errors.New("no sensor data received yet")

// Health status values.
const (
	StatusOnline  = "online"
	StatusOffline = "offline"
	// StatusFault means the device is connected but its last reading was invalid,
	// e.g. a sensor that is unplugged or failing to read.
	StatusFault = "fault"
)

// Reasons given with StatusOffline.
const (
	ReasonNoData       = "no_data"
	ReasonTimeout      = "timeout"
	ReasonDisconnected = "disconnected"
)

// Connection states published on the status topic.
const (
	ConnectionOnline  = "online"
	ConnectionOffline = "offline"
)

type (
	GetSensorDataRequest struct{}

	GetSensorDataResponse struct {
		Temperature   float64   `json:"temperature"`
		Humidity      float64   `json:"humidity"`
		AirQualityPPM float64   `json:"air_quality_ppm"`
		UpdatedAt     time.Time `json:"updated_at"`

		Health
	}

	// Health is the sensor's current liveness, computed at read time.
	Health struct {
		Status   string     `json:"status"`
		Reason   string     `json:"reason,omitempty"`
		LastSeen *time.Time `json:"last_seen"`
	}

	// StoreSensorDataRequest holds one reading. A nil field means the device
	// sent null or left it out, which is how a failed sensor read usually arrives.
	StoreSensorDataRequest struct {
		Temperature   *float64
		Humidity      *float64
		AirQualityPPM *float64
	}

	UpdateConnectionRequest struct {
		State string
	}
)
