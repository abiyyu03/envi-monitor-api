package sensor

import "math"

// Magnus coefficients over liquid water (Sonntag 1990), good to about ±0.35 °C
// between -45 and 60 °C. Below 0 °C the result is the dew point, not the frost point.
const (
	magnusA = 17.62
	magnusB = 243.12 // °C
)

// saturationVaporPressure is in hPa for a temperature in °C.
func saturationVaporPressure(tempC float64) float64 {
	return 6.112 * math.Exp(magnusA*tempC/(magnusB+tempC))
}

// dewPoint is the temperature (°C) at which the air would reach 100% RH.
// A surface colder than this collects condensation. It is nil when either
// reading is missing or RH is 0, where the dew point is undefined.
func dewPoint(tempC, rh *float64) *float64 {
	if tempC == nil || rh == nil || *rh <= 0 {
		return nil
	}
	gamma := math.Log(*rh/100) + magnusA**tempC/(magnusB+*tempC)
	return round1(magnusB * gamma / (magnusA - gamma))
}

// absoluteHumidity is the water vapor in the air in g/m³. Unlike RH it does not
// move when only the temperature changes, so a jump means water was actually
// added or removed (a shower, cooking, an open window). It is nil when either
// reading is missing.
func absoluteHumidity(tempC, rh *float64) *float64 {
	if tempC == nil || rh == nil {
		return nil
	}
	vaporPressure := saturationVaporPressure(*tempC) * *rh / 100 // hPa
	// ideal gas law for water vapor: hPa→Pa, R_v = 461.5 J/(kg·K), kg→g
	return round1(vaporPressure * 100 / (461.5 * (*tempC + 273.15)) * 1000)
}

// round1 rounds to one decimal, the DHT22's own resolution, so the API does
// not suggest more precision than the sensor has.
func round1(v float64) *float64 {
	r := math.Round(v*10) / 10
	return &r
}
