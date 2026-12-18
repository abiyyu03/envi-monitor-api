package entity

import sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

// SensorPayload uses pointers so a null or missing field (how firmware usually
// reports a failed read, e.g. NaN serialized as null) is not mistaken for 0.
type SensorPayload struct {
	Temperature   *float64 `json:"temperature"`
	AirQualityPPM *float64 `json:"air_quality_ppm"`
	Humidity      *float64 `json:"humidity"`
}

func (p SensorPayload) ToServiceEntity() sensorEntity.StoreSensorDataRequest {
	return sensorEntity.StoreSensorDataRequest{
		Temperature:   p.Temperature,
		AirQualityPPM: p.AirQualityPPM,
		Humidity:      p.Humidity,
	}
}
