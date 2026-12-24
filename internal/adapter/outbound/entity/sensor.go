package entity

import "time"

// Sensor is the latest reading. A nil value means that sensor failed to read.
type Sensor struct {
	Temperature   *float64  `json:"temperature"`
	Humidity      *float64  `json:"humidity"`
	AirQualityPPM *float64  `json:"air_quality_ppm"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type SensorReading struct {
	ID            int64     `gorm:"column:id;primaryKey;<-:false"`
	RecordedAt    time.Time `gorm:"column:recorded_at"`
	Temperature   *float64  `gorm:"column:temperature"`
	Humidity      *float64  `gorm:"column:humidity"`
	AirQualityPPM *float64  `gorm:"column:air_quality_ppm"`
	Samples       int       `gorm:"column:samples"`
	Fault         *string   `gorm:"column:fault"`
}

func (SensorReading) TableName() string {
	return "sensor_readings"
}

type SensorHealth struct {
	LastSeen     time.Time
	Fault        string
	Connection   string
	ConnectionAt time.Time
}

// SensorReadingFilter selects logged rows; nil fields are not filtered on.
// From is inclusive, To exclusive.
type SensorReadingFilter struct {
	From, To                       time.Time
	HasFault                       *bool
	TemperatureMin, TemperatureMax *float64
	HumidityMin, HumidityMax       *float64
}
