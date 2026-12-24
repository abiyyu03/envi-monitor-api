package sensor

import (
	"context"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
)

func (r sensor) InsertReading(ctx context.Context, reading outboundEntity.SensorReading) error {
	return r.pkg.DB.WithContext(ctx).Create(&reading).Error
}

type IInsertReading interface {
	InsertReading(ctx context.Context, reading outboundEntity.SensorReading) error
}
