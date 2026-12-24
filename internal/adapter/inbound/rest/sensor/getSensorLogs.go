package sensor

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go-projects/envi-monitor/internal/adapter/inbound/rest/sensor/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

	"github.com/gofiber/fiber/v2"
)

// GetSensorLogs handles GET /sensors/logs. Query parameters:
//
//	from, to          RFC3339 time range (default: last 24h); from inclusive, to exclusive
//	interval          duration ("5m", "1h", "1d") to average into buckets; omit for logged rows
//	has_fault         true: only rows with a fault, false: only rows without
//	temperature_min, temperature_max, humidity_min, humidity_max
//	sort              recorded_at (default), temperature, humidity, air_quality_ppm, samples
//	order             asc or desc (default desc)
//	page, page_size   default 1 and 50, page_size at most 500
func (h *Handler) GetSensorLogs(fctx *fiber.Ctx) error {
	var (
		req sensorEntity.GetSensorLogsRequest
		p   = queryParser{fctx: fctx}
	)
	req.From = p.time("from")
	req.To = p.time("to")
	req.Interval = p.duration("interval")
	req.HasFault = p.boolPtr("has_fault")
	req.TemperatureMin = p.floatPtr("temperature_min")
	req.TemperatureMax = p.floatPtr("temperature_max")
	req.HumidityMin = p.floatPtr("humidity_min")
	req.HumidityMax = p.floatPtr("humidity_max")
	req.Sort = fctx.Query("sort")
	req.Order = fctx.Query("order")
	req.Page = p.int("page")
	req.PageSize = p.int("page_size")
	if p.err != nil {
		return fiber.NewError(fiber.StatusBadRequest, p.err.Error())
	}

	result, err := h.Service.Sensor.GetSensorLogs(fctx.UserContext(), req)
	if err != nil {
		return toHTTPError(err)
	}

	var response entity.BaseResponse
	return fctx.Status(fiber.StatusOK).JSON(response.ToResponse(
		"Sensor logs retrieved successfully",
		fiber.StatusOK,
		result,
		nil,
	))
}

// toHTTPError turns validation errors into 400 and missing rows into 404;
// anything else stays a 500.
func toHTTPError(err error) error {
	switch {
	case errors.Is(err, sensorEntity.ErrInvalidRequest):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, sensorEntity.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return err
}

// queryParser reads typed query parameters and keeps the first parse error.
type queryParser struct {
	fctx *fiber.Ctx
	err  error
}

func (p *queryParser) raw(name string) (string, bool) {
	v := p.fctx.Query(name)
	return v, v != "" && p.err == nil
}

func (p *queryParser) fail(name, want, got string) {
	p.err = fmt.Errorf("%s must be %s, got %q", name, want, got)
}

func (p *queryParser) time(name string) time.Time {
	v, ok := p.raw(name)
	if !ok {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		p.fail(name, "an RFC3339 time like 2026-12-24T07:00:00+07:00", v)
	}
	return t
}

func (p *queryParser) duration(name string) time.Duration {
	v, ok := p.raw(name)
	if !ok {
		return 0
	}
	d, err := parseDuration(v)
	if err != nil {
		p.fail(name, `a duration like "5m", "1h" or "1d"`, v)
	}
	return d
}

func (p *queryParser) int(name string) int {
	v, ok := p.raw(name)
	if !ok {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		p.fail(name, "a whole number", v)
	}
	return n
}

func (p *queryParser) floatPtr(name string) *float64 {
	v, ok := p.raw(name)
	if !ok {
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		p.fail(name, "a number", v)
		return nil
	}
	return &f
}

func (p *queryParser) boolPtr(name string) *bool {
	v, ok := p.raw(name)
	if !ok {
		return nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		p.fail(name, "true or false", v)
		return nil
	}
	return &b
}

// parseDuration is time.ParseDuration plus whole days ("1d", "7d").
func parseDuration(v string) (time.Duration, error) {
	if days, ok := strings.CutSuffix(v, "d"); ok {
		n, err := strconv.Atoi(days)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("invalid duration %q", v)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	return time.ParseDuration(v)
}
