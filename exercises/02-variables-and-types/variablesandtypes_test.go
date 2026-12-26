package variablesandtypes

import "testing"

func TestCelsiusToFahrenheit(t *testing.T) {
	for c, want := range map[float64]float64{0: 32, 100: 212, -40: -40} {
		if got := CelsiusToFahrenheit(c); got != want {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", c, got, want)
		}
	}
}
