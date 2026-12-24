package sensor

import (
	"errors"
	"testing"
	"time"

	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"
	"go-projects/envi-monitor/pkg/pagination"
)

func TestParseLogsQueryDefaults(t *testing.T) {
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)
	q, err := parseLogsQuery(sensorEntity.GetSensorLogsRequest{}, now)
	if err != nil {
		t.Fatal(err)
	}
	if !q.filter.To.Equal(now) || !q.filter.From.Equal(now.Add(-24*time.Hour)) {
		t.Errorf("range = %v..%v, want the last 24h", q.filter.From, q.filter.To)
	}
	if q.sort.Column != "recorded_at" || !q.sort.Desc {
		t.Errorf("sort = %+v, want recorded_at desc", q.sort)
	}
	if q.page.Number != 1 || q.page.Size != pagination.DefaultPageSize {
		t.Errorf("page = %+v", q.page)
	}
}

func TestParseLogsQueryInvalid(t *testing.T) {
	now := time.Now()
	tests := map[string]sensorEntity.GetSensorLogsRequest{
		"from after to":          {From: now, To: now.Add(-time.Hour)},
		"interval below 1s":      {Interval: 500 * time.Millisecond},
		"fractional interval":    {Interval: 1500 * time.Millisecond},
		"humidity min above max": {HumidityMin: ptr(80), HumidityMax: ptr(60)},
		"temp min above max":     {TemperatureMin: ptr(30), TemperatureMax: ptr(20)},
		"unknown sort":           {Sort: "fault"},
		"bad order":              {Order: "up"},
		"page size too big":      {PageSize: pagination.MaxPageSize + 1},
	}
	for name, req := range tests {
		if _, err := parseLogsQuery(req, now); !errors.Is(err, sensorEntity.ErrInvalidRequest) {
			t.Errorf("%s: err = %v, want ErrInvalidRequest", name, err)
		}
	}
}

func TestValidateDeleteRequest(t *testing.T) {
	ok := []sensorEntity.DeleteSensorLogsRequest{{IDs: []int64{1, 2}}, {All: true}}
	for _, req := range ok {
		if err := validateDeleteRequest(req); err != nil {
			t.Errorf("%+v: %v", req, err)
		}
	}
	bad := []sensorEntity.DeleteSensorLogsRequest{{}, {All: true, IDs: []int64{1}}, {IDs: []int64{0}}, {IDs: make([]int64, sensorEntity.MaxDeleteIDs+1)}}
	for _, req := range bad {
		if err := validateDeleteRequest(req); !errors.Is(err, sensorEntity.ErrInvalidRequest) {
			t.Errorf("ids=%d all=%v: err = %v, want ErrInvalidRequest", len(req.IDs), req.All, err)
		}
	}
}

func TestDedupeFaults(t *testing.T) {
	in := "humidity reading missing; temperature reading missing; humidity reading missing"
	if got := dedupeFaults(&in); *got != "humidity reading missing; temperature reading missing" {
		t.Errorf("dedupeFaults = %q", *got)
	}
}
