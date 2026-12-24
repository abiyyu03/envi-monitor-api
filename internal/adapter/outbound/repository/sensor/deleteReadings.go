package sensor

import (
	"context"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
)

// DeleteReadings deletes the rows with the given ids and returns how many existed.
func (r sensor) DeleteReadings(ctx context.Context, ids []int64) (int64, error) {
	res := r.pkg.DB.WithContext(ctx).Where("id IN ?", ids).Delete(&outboundEntity.SensorReading{})
	return res.RowsAffected, res.Error
}

// DeleteAllReadings empties the log and returns how many rows it had.
func (r sensor) DeleteAllReadings(ctx context.Context) (int64, error) {
	res := r.pkg.DB.WithContext(ctx).Exec("DELETE FROM sensor_readings")
	return res.RowsAffected, res.Error
}

type IDeleteReadings interface {
	DeleteReadings(ctx context.Context, ids []int64) (int64, error)
	DeleteAllReadings(ctx context.Context) (int64, error)
}
