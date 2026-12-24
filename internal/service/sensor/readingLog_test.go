package sensor

import (
	"sync"
	"testing"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
)

func TestReadingWindowAverages(t *testing.T) {
	var w readingWindow
	start := time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)

	w.add(outboundEntity.Sensor{Temperature: ptr(21.4), Humidity: ptr(60), AirQualityPPM: ptr(400)}, nil)
	w.add(outboundEntity.Sensor{Temperature: ptr(21.6), Humidity: nil, AirQualityPPM: ptr(410)}, []string{"humidity reading missing"})
	w.add(outboundEntity.Sensor{Temperature: ptr(21.5), Humidity: nil, AirQualityPPM: ptr(420)}, []string{"humidity reading missing"})

	row, ok := w.flush(start)
	if !ok {
		t.Fatal("flush returned no row after 3 readings")
	}
	if !row.RecordedAt.Equal(start) || row.Samples != 3 {
		t.Errorf("recorded_at=%v samples=%d, want %v and 3", row.RecordedAt, row.Samples, start)
	}
	assertNear(t, "temperature", row.Temperature, 21.5)
	// only the one valid humidity counts, the nulls do not pull it toward 0
	assertNear(t, "humidity", row.Humidity, 60)
	assertNear(t, "air quality", row.AirQualityPPM, 410)
	if row.Fault == nil || *row.Fault != "humidity reading missing" {
		t.Errorf("fault = %v, want the repeated fault once", deref2(row.Fault))
	}

	if _, ok := w.flush(start.Add(30 * time.Second)); ok {
		t.Error("flush should reset the window: second flush returned a row")
	}
}

func TestReadingWindowAllInvalid(t *testing.T) {
	var w readingWindow
	w.add(outboundEntity.Sensor{}, []string{"temperature reading missing", "humidity reading missing"})

	row, ok := w.flush(time.Now())
	if !ok {
		t.Fatal("a window with only faulty messages should still be logged")
	}
	if row.Temperature != nil || row.Humidity != nil || row.AirQualityPPM != nil {
		t.Error("values should be nil when no reading in the window was valid")
	}
	if row.Fault == nil || *row.Fault != "temperature reading missing; humidity reading missing" {
		t.Errorf("fault = %v", deref2(row.Fault))
	}
}

func TestReadingWindowConcurrent(t *testing.T) {
	var w readingWindow
	var wg sync.WaitGroup
	total := 0
	var mu sync.Mutex

	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				w.add(outboundEntity.Sensor{Temperature: ptr(20)}, nil)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				if row, ok := w.flush(time.Now()); ok {
					mu.Lock()
					total += row.Samples
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	if row, ok := w.flush(time.Now()); ok {
		total += row.Samples
	}

	if total != 800 {
		t.Errorf("samples across all flushes = %d, want 800 (none lost or counted twice)", total)
	}
}

func assertNear(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil || *got < want-1e-9 || *got > want+1e-9 {
		t.Errorf("%s = %v, want %g", name, deref(got), want)
	}
}

func deref2(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
