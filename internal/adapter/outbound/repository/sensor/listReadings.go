package sensor

import (
	"context"
	"fmt"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	"go-projects/envi-monitor/pkg/pagination"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListReadings returns one page of the logged rows matching filter, and how
// many rows match in total.
func (r sensor) ListReadings(ctx context.Context, filter outboundEntity.SensorReadingFilter, sort pagination.Sort, page pagination.Page) ([]outboundEntity.SensorReading, int64, error) {
	query := r.pkg.DB.WithContext(ctx).Model(&outboundEntity.SensorReading{}).Scopes(readingFilter(filter))

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []outboundEntity.SensorReading
	err := query.Order(sort.Clause("recorded_at", "id")).Scopes(page.Scope).Find(&rows).Error
	return rows, total, err
}

// ListReadingBuckets averages the rows matching filter into buckets of the
// given width and returns one page of buckets, and how many buckets there are.
// Buckets start at multiples of the width from midnight 2000-01-01 in the
// session time zone (DB_TIMEZONE), so daily buckets begin at local midnight.
// ID is zero; Samples is the total messages in the bucket.
func (r sensor) ListReadingBuckets(ctx context.Context, filter outboundEntity.SensorReadingFilter, width time.Duration, sort pagination.Sort, page pagination.Page) ([]outboundEntity.SensorReading, int64, error) {
	db := r.pkg.DB.WithContext(ctx)
	buckets := db.Table("sensor_readings").
		Select(`date_bin(?::interval, recorded_at, TIMESTAMPTZ '2000-01-01') AS recorded_at,
			AVG(temperature)     AS temperature,
			AVG(humidity)        AS humidity,
			AVG(air_quality_ppm) AS air_quality_ppm,
			SUM(samples)         AS samples,
			string_agg(DISTINCT fault, '; ') AS fault`,
			fmt.Sprintf("%d seconds", int64(width/time.Second))).
		Scopes(readingFilter(filter)).
		Clauses(clause.GroupBy{Columns: []clause.Column{{Name: "1", Raw: true}}})

	var total int64
	if err := db.Table("(?) AS b", buckets).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []outboundEntity.SensorReading
	err := db.Table("(?) AS b", buckets).
		Order(sort.Clause("recorded_at")).
		Scopes(page.Scope).
		Scan(&rows).Error
	return rows, total, err
}

func readingFilter(f outboundEntity.SensorReadingFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = db.Where("recorded_at >= ? AND recorded_at < ?", f.From, f.To)
		if f.HasFault != nil {
			if *f.HasFault {
				db = db.Where("fault IS NOT NULL")
			} else {
				db = db.Where("fault IS NULL")
			}
		}
		if f.TemperatureMin != nil {
			db = db.Where("temperature >= ?", *f.TemperatureMin)
		}
		if f.TemperatureMax != nil {
			db = db.Where("temperature <= ?", *f.TemperatureMax)
		}
		if f.HumidityMin != nil {
			db = db.Where("humidity >= ?", *f.HumidityMin)
		}
		if f.HumidityMax != nil {
			db = db.Where("humidity <= ?", *f.HumidityMax)
		}
		return db
	}
}

type IListReadings interface {
	ListReadings(ctx context.Context, filter outboundEntity.SensorReadingFilter, sort pagination.Sort, page pagination.Page) ([]outboundEntity.SensorReading, int64, error)
	ListReadingBuckets(ctx context.Context, filter outboundEntity.SensorReadingFilter, width time.Duration, sort pagination.Sort, page pagination.Page) ([]outboundEntity.SensorReading, int64, error)
}
