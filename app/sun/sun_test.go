package sun

import (
	"math"
	"testing"
	"time"
)

func TestElevation(t *testing.T) {
	cases := []struct {
		name     string
		t        time.Time
		lat, lon float64
		want     float64
	}{
		// equinox noon at the equator / Greenwich: sun almost overhead
		{"equinox noon", time.Date(2026, 3, 20, 12, 7, 0, 0, time.UTC), 0, 0, 90},
		// Tromsø at the winter solstice noon: polar night, sun just below the horizon
		{"tromso solstice", time.Date(2026, 12, 21, 10, 45, 0, 0, time.UTC), 69.65, 18.96, -3},
		// Heerenveen, midsummer noon: about 60°
		{"heerenveen summer", time.Date(2026, 6, 21, 11, 38, 0, 0, time.UTC), 52.96, 5.92, 60.5},
	}
	for _, c := range cases {
		if got := Elevation(c.t, c.lat, c.lon); math.Abs(got-c.want) > 1.5 {
			t.Errorf("%s: %.2f, want about %.1f", c.name, got, c.want)
		}
	}
}

func TestDaylight(t *testing.T) {
	midnight := time.Date(2026, 12, 12, 23, 0, 0, 0, time.UTC)
	if d := Daylight(midnight, 69.65, 18.96); d != 0 {
		t.Fatal(d)
	}
	noon := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	if d := Daylight(noon, 52.96, 5.92); d != 100 {
		t.Fatal(d)
	}
}
