package sensor

import (
	"errors"
	"time"

	"go-projects/envi-monitor/pkg/pagination"
)

var (
	// ErrInvalidRequest wraps every validation error, so the REST layer can answer 400.
	ErrInvalidRequest = errors.New("invalid request")
	// ErrNotFound means the requested log row does not exist (404).
	ErrNotFound = errors.New("not found")
)

type (
	// GetSensorLogsRequest reads one page of the log between From (inclusive)
	// and To (exclusive). Zero values get defaults: To is now, From is 24h
	// before To, page 1 of pagination.DefaultPageSize, newest first.
	// Interval 0 returns the logged rows as they are; otherwise they are
	// averaged into buckets of that width. Filters pick rows before averaging.
	GetSensorLogsRequest struct {
		From, To time.Time
		Interval time.Duration

		HasFault                       *bool
		TemperatureMin, TemperatureMax *float64
		HumidityMin, HumidityMax       *float64

		Sort, Order    string
		Page, PageSize int
	}

	GetSensorLogsResponse struct {
		From time.Time `json:"from"`
		To   time.Time `json:"to"`
		// null when the rows are returned as logged
		IntervalSeconds *int64          `json:"interval_seconds"`
		Logs            []SensorLog     `json:"logs"`
		Pagination      pagination.Meta `json:"pagination"`
	}

	// SensorLog is one logged row or one bucket. Values are averages over its
	// window; null when no valid reading arrived in it.
	SensorLog struct {
		// only for logged rows, used to delete selected rows
		ID               *int64    `json:"id,omitempty"`
		RecordedAt       time.Time `json:"recorded_at"`
		Temperature      *float64  `json:"temperature"`
		Humidity         *float64  `json:"humidity"`
		AirQualityPPM    *float64  `json:"air_quality_ppm"`
		DewPoint         *float64  `json:"dew_point"`
		AbsoluteHumidity *float64  `json:"absolute_humidity"`
		Samples          int       `json:"samples"`
		Fault            *string   `json:"fault"`
	}

	// DeleteSensorLogsRequest deletes either the rows in IDs or, with All, every row.
	DeleteSensorLogsRequest struct {
		IDs []int64 `json:"ids"`
		All bool    `json:"all"`
	}

	DeleteSensorLogsResponse struct {
		Deleted int64 `json:"deleted"`
	}
)

const (
	DefaultLogRange = 24 * time.Hour
	MaxDeleteIDs    = 10000
	MinLogInterval  = time.Second
)

// LogSortFields maps the sort values the API accepts to their columns.
var LogSortFields = map[string]string{
	"recorded_at":     "recorded_at",
	"temperature":     "temperature",
	"humidity":        "humidity",
	"air_quality_ppm": "air_quality_ppm",
	"samples":         "samples",
}
