package spaceweather

import (
	"math"
	"math/rand"
	"time"
)

// Demo builds a believable week of synthetic data ending at now, with a moderate
// storm two days ago and an aurora oval to match. For screenshots, the docs and
// tests; nothing here is real.
func Demo(now time.Time) *Result {
	now = now.UTC()
	rng := rand.New(rand.NewSource(42))
	r := &Result{Samples: Samples{}, Forecast: Samples{}, Errors: map[string]string{}}
	start := now.Add(-7 * 24 * time.Hour).Truncate(time.Minute)
	storm := now.Add(-50 * time.Hour)
	for t := start; !t.After(now); t = t.Add(time.Minute) {
		h := t.Sub(storm).Hours()
		bump := math.Exp(-(h * h) / 60) // a few hours wide
		day := float64(t.Unix()) / 86400
		bt := 4 + 14*bump + 1.2*math.Sin(day*9) + rng.NormFloat64()*0.6
		bz := -11*bump + 2.5*math.Sin(day*13) + rng.NormFloat64()*1.4
		v := 380 + 260*bump + 30*math.Sin(day*2) + rng.NormFloat64()*8
		n := 4 + 16*math.Exp(-((h+3)*(h+3))/20) + math.Abs(rng.NormFloat64())
		r.Samples.Add(Bt, t, round(math.Abs(bt), 2))
		r.Samples.Add(Bz, t, round(bz, 2))
		r.Samples.Add(Speed, t, round(v, 1))
		r.Samples.Add(Density, t, round(n, 2))
		r.Samples.Add(DynPressure, t, round(pressure(n, v), 2))
		r.Samples.Add(Kp, t, round(math.Min(9, math.Max(0, 1.3+5.2*bump+0.6*math.Sin(day*5))), 2))
		r.Samples.Add(XRay, t, round(-6.6+0.5*math.Sin(day*3)+1.4*math.Exp(-math.Pow(t.Sub(now.Add(-80*time.Hour)).Hours(), 2)/2), 3))
		if t.Minute()%5 == 0 {
			r.Samples.Add(HPINorth, t, round(18+95*bump+6*math.Sin(day*7)+rng.Float64()*4, 0))
			r.Samples.Add(HPISouth, t, round(15+80*bump+5*math.Sin(day*6)+rng.Float64()*4, 0))
		}
		if t.Minute() == 0 {
			r.Samples.Add(Dst, t, round(-12-85*math.Exp(-math.Pow(h-4, 2)/120)*float64(boolf(h > -2)), 0))
		}
	}
	for t := now.Truncate(time.Hour).Add(-24 * time.Hour); t.Before(now.Add(4 * 24 * time.Hour)); t = t.Add(30 * time.Minute) {
		d := float64(t.Unix()) / 86400
		h := t.Sub(now.Add(52 * time.Hour)).Hours() // a CME arriving in two days
		r.Forecast.Add(SpeedAhead, t, round(360+20*math.Sin(d*2)+320*math.Exp(-h*h/40)*float64(boolf(h > -6)), 1))
		r.Forecast.Add(DensityAhead, t, round(5+2*math.Sin(d*3)+14*math.Exp(-(h+2)*(h+2)/10), 2))
	}
	o := &Ovation{Observed: now.Add(-5 * time.Minute), Forecast: now.Add(30 * time.Minute)}
	for lon := -180; lon < 180; lon++ {
		// the oval sits further from the pole on the night side (around local midnight)
		nightLon := float64(lon) + float64(now.UTC().Hour())*15
		shift := 4 * math.Cos(nightLon*math.Pi/180)
		for _, south := range []bool{false, true} {
			centre := 67 - shift
			if south {
				centre = -(68 - shift)
			}
			for lat := -90; lat <= 90; lat++ {
				d := float64(lat) - centre
				v := 38 * math.Exp(-d*d/10) * (0.75 + 0.25*math.Cos(nightLon*math.Pi/180))
				if v >= 1 {
					o.Set(lat, lon, uint8(v))
				}
			}
		}
	}
	r.Ovation = o
	r.Samples.Add(AuroraMax, now, float64(o.Max(true)))
	return r
}

func round(v float64, d int) float64 {
	p := math.Pow(10, float64(d))
	return math.Round(v*p) / p
}

func boolf(b bool) int {
	if b {
		return 1
	}
	return 0
}
