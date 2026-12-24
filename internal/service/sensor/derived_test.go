package sensor

import "testing"

func TestDerivedHumidity(t *testing.T) {
	tests := []struct {
		temp, rh     float64
		wantDewPoint float64
		wantAbsHumid float64
	}{
		// the same air warming up: RH falls, absolute humidity stays put
		{21.4, 60, 13.3, 11.2},
		{22.7, 55.8, 13.4, 11.2},
		{24.0, 54, 14.1, 11.7},
		// saturated air: dew point equals the temperature
		{20, 100, 20, 17.2},
	}

	for _, tt := range tests {
		dp := dewPoint(ptr(tt.temp), ptr(tt.rh))
		ah := absoluteHumidity(ptr(tt.temp), ptr(tt.rh))
		if dp == nil || *dp != tt.wantDewPoint {
			t.Errorf("dewPoint(%g, %g) = %v, want %g", tt.temp, tt.rh, deref(dp), tt.wantDewPoint)
		}
		if ah == nil || *ah != tt.wantAbsHumid {
			t.Errorf("absoluteHumidity(%g, %g) = %v, want %g", tt.temp, tt.rh, deref(ah), tt.wantAbsHumid)
		}
	}
}

func TestDerivedHumidityMissingInput(t *testing.T) {
	if dewPoint(nil, ptr(50)) != nil || dewPoint(ptr(20), nil) != nil {
		t.Error("dewPoint should be nil when a reading is missing")
	}
	if dewPoint(ptr(20), ptr(0)) != nil {
		t.Error("dewPoint should be nil at 0% RH")
	}
	if absoluteHumidity(nil, ptr(50)) != nil || absoluteHumidity(ptr(20), nil) != nil {
		t.Error("absoluteHumidity should be nil when a reading is missing")
	}
	if ah := absoluteHumidity(ptr(20), ptr(0)); ah == nil || *ah != 0 {
		t.Errorf("absoluteHumidity at 0%% RH = %v, want 0", deref(ah))
	}
}

func deref(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}
