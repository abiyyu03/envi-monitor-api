package sensor

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/pagination"
)

// GetSensorLogs returns one page of the logged readings, as logged or averaged
// into buckets, with dew point and absolute humidity computed from each row's
// averages.
func (s service) GetSensorLogs(ctx context.Context, req sensorEntity.GetSensorLogsRequest) (sensorEntity.GetSensorLogsResponse, error) {
	q, err := parseLogsQuery(req, time.Now())
	if err != nil {
		return sensorEntity.GetSensorLogsResponse{}, err
	}

	var (
		rows  []outboundEntity.SensorReading
		total int64
	)
	if q.interval == 0 {
		rows, total, err = s.Outbound.Repository.Sensor.ListReadings(ctx, q.filter, q.sort, q.page)
	} else {
		rows, total, err = s.Outbound.Repository.Sensor.ListReadingBuckets(ctx, q.filter, q.interval, q.sort, q.page)
	}
	if err != nil {
		return sensorEntity.GetSensorLogsResponse{}, err
	}

	resp := sensorEntity.GetSensorLogsResponse{
		From:       q.filter.From,
		To:         q.filter.To,
		Logs:       make([]sensorEntity.SensorLog, 0, len(rows)),
		Pagination: q.page.Meta(total),
	}
	if q.interval > 0 {
		seconds := int64(q.interval / time.Second)
		resp.IntervalSeconds = &seconds
	}

	for _, row := range rows {
		resp.Logs = append(resp.Logs, toSensorLog(row, q.interval == 0))
	}

	return resp, nil
}

// GetSensorLog returns one logged row by id.
func (s service) GetSensorLog(ctx context.Context, id int64) (sensorEntity.SensorLog, error) {
	if id <= 0 {
		return sensorEntity.SensorLog{}, invalid("id must be positive, got %d", id)
	}

	row, found, err := s.Outbound.Repository.Sensor.GetReading(ctx, id)
	if err != nil {
		return sensorEntity.SensorLog{}, err
	}
	if !found {
		return sensorEntity.SensorLog{}, fmt.Errorf("%w: sensor log %d", sensorEntity.ErrNotFound, id)
	}

	return toSensorLog(row, true), nil
}

// toSensorLog shapes a logged row or a bucket for the API. withID is false for
// buckets, which have no id of their own.
func toSensorLog(row outboundEntity.SensorReading, withID bool) sensorEntity.SensorLog {
	log := sensorEntity.SensorLog{
		RecordedAt:       row.RecordedAt,
		Temperature:      round2(row.Temperature),
		Humidity:         round2(row.Humidity),
		AirQualityPPM:    round2(row.AirQualityPPM),
		DewPoint:         dewPoint(row.Temperature, row.Humidity),
		AbsoluteHumidity: absoluteHumidity(row.Temperature, row.Humidity),
		Samples:          row.Samples,
		Fault:            dedupeFaults(row.Fault),
	}
	if withID {
		id := row.ID
		log.ID = &id
	}
	return log
}

// DeleteSensorLogs deletes the selected rows or the whole log.
func (s service) DeleteSensorLogs(ctx context.Context, req sensorEntity.DeleteSensorLogsRequest) (sensorEntity.DeleteSensorLogsResponse, error) {
	if err := validateDeleteRequest(req); err != nil {
		return sensorEntity.DeleteSensorLogsResponse{}, err
	}

	var (
		deleted int64
		err     error
	)
	if req.All {
		deleted, err = s.Outbound.Repository.Sensor.DeleteAllReadings(ctx)
	} else {
		deleted, err = s.Outbound.Repository.Sensor.DeleteReadings(ctx, req.IDs)
	}
	if err != nil {
		return sensorEntity.DeleteSensorLogsResponse{}, err
	}

	return sensorEntity.DeleteSensorLogsResponse{Deleted: deleted}, nil
}

type logsQuery struct {
	filter   outboundEntity.SensorReadingFilter
	interval time.Duration
	sort     pagination.Sort
	page     pagination.Page
}

func parseLogsQuery(req sensorEntity.GetSensorLogsRequest, now time.Time) (logsQuery, error) {
	q := logsQuery{
		filter: outboundEntity.SensorReadingFilter{
			From:           req.From,
			To:             req.To,
			HasFault:       req.HasFault,
			TemperatureMin: req.TemperatureMin,
			TemperatureMax: req.TemperatureMax,
			HumidityMin:    req.HumidityMin,
			HumidityMax:    req.HumidityMax,
		},
		interval: req.Interval,
	}

	if q.filter.To.IsZero() {
		q.filter.To = now
	}
	if q.filter.From.IsZero() {
		q.filter.From = q.filter.To.Add(-sensorEntity.DefaultLogRange)
	}
	if !q.filter.From.Before(q.filter.To) {
		return q, invalid("from must be before to")
	}
	if outOfOrder(req.TemperatureMin, req.TemperatureMax) {
		return q, invalid("temperature_min must not be above temperature_max")
	}
	if outOfOrder(req.HumidityMin, req.HumidityMax) {
		return q, invalid("humidity_min must not be above humidity_max")
	}

	if q.interval != 0 {
		if q.interval < sensorEntity.MinLogInterval {
			return q, invalid("interval must be at least %s", sensorEntity.MinLogInterval)
		}
		if q.interval%time.Second != 0 {
			return q, invalid("interval must be a whole number of seconds")
		}
	}

	var err error
	if q.sort, err = pagination.NewSort(req.Sort, req.Order, sensorEntity.LogSortFields, "recorded_at", true); err != nil {
		return q, invalid("%s", err)
	}
	if q.page, err = pagination.NewPage(req.Page, req.PageSize); err != nil {
		return q, invalid("%s", err)
	}

	return q, nil
}

func outOfOrder(min, max *float64) bool {
	return min != nil && max != nil && *min > *max
}

func validateDeleteRequest(req sensorEntity.DeleteSensorLogsRequest) error {
	switch {
	case req.All && len(req.IDs) > 0:
		return invalid(`send either "ids" or "all", not both`)
	case !req.All && len(req.IDs) == 0:
		return invalid(`send "ids" with the rows to delete, or "all": true to delete every row`)
	case len(req.IDs) > sensorEntity.MaxDeleteIDs:
		return invalid("at most %d ids per request", sensorEntity.MaxDeleteIDs)
	}
	for _, id := range req.IDs {
		if id <= 0 {
			return invalid("ids must be positive, got %d", id)
		}
	}
	return nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", sensorEntity.ErrInvalidRequest, fmt.Sprintf(format, args...))
}

// dedupeFaults removes repeats from a bucket's faults, which are joined from
// rows that may each list several faults.
func dedupeFaults(fault *string) *string {
	if fault == nil {
		return nil
	}
	var unique []string
	for _, f := range strings.Split(*fault, "; ") {
		if f != "" && !slices.Contains(unique, f) {
			unique = append(unique, f)
		}
	}
	joined := strings.Join(unique, "; ")
	return &joined
}

func round2(v *float64) *float64 {
	if v == nil {
		return nil
	}
	r := math.Round(*v*100) / 100
	return &r
}

type ISensorLogs interface {
	GetSensorLogs(ctx context.Context, req sensorEntity.GetSensorLogsRequest) (sensorEntity.GetSensorLogsResponse, error)
	GetSensorLog(ctx context.Context, id int64) (sensorEntity.SensorLog, error)
	DeleteSensorLogs(ctx context.Context, req sensorEntity.DeleteSensorLogsRequest) (sensorEntity.DeleteSensorLogsResponse, error)
}
