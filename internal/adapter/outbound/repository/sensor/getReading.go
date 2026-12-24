package sensor

import (
	"context"
	"errors"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

// GetReading returns the logged row with the given id; found is false when there is none.
func (r sensor) GetReading(ctx context.Context, id int64) (row outboundEntity.SensorReading, found bool, err error) {
	err = r.pkg.DB.WithContext(ctx).First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return row, false, nil
	}
	return row, err == nil, err
}

type IGetReading interface {
	GetReading(ctx context.Context, id int64) (outboundEntity.SensorReading, bool, error)
}
