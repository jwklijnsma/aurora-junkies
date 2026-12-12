// Package sun computes the sun's elevation (NOAA solar position algorithm,
// accurate to well under a degree), which decides whether it is dark enough
// to see an aurora.
package sun

import (
	"math"
	"time"
)

const rad = math.Pi / 180

// Elevation returns the sun's elevation in degrees above the horizon.
func Elevation(t time.Time, lat, lon float64) float64 {
	t = t.UTC()
	jd := float64(t.Unix())/86400 + 2440587.5
	jc := (jd - 2451545) / 36525

	l0 := math.Mod(280.46646+jc*(36000.76983+jc*0.0003032), 360)
	m := 357.52911 + jc*(35999.05029-0.0001537*jc)
	e := 0.016708634 - jc*(0.000042037+0.0000001267*jc)
	c := math.Sin(m*rad)*(1.914602-jc*(0.004817+0.000014*jc)) +
		math.Sin(2*m*rad)*(0.019993-0.000101*jc) + math.Sin(3*m*rad)*0.000289
	trueLong := l0 + c
	omega := 125.04 - 1934.136*jc
	appLong := trueLong - 0.00569 - 0.00478*math.Sin(omega*rad)
	obliq0 := 23 + (26+(21.448-jc*(46.815+jc*(0.00059-jc*0.001813)))/60)/60
	obliq := obliq0 + 0.00256*math.Cos(omega*rad)
	decl := math.Asin(math.Sin(obliq*rad)*math.Sin(appLong*rad)) / rad

	y := math.Pow(math.Tan(obliq/2*rad), 2)
	eqTime := 4 / rad * (y*math.Sin(2*l0*rad) - 2*e*math.Sin(m*rad) +
		4*e*y*math.Sin(m*rad)*math.Cos(2*l0*rad) - 0.5*y*y*math.Sin(4*l0*rad) -
		1.25*e*e*math.Sin(2*m*rad))

	minutes := float64(t.Hour()*60+t.Minute()) + float64(t.Second())/60
	tst := math.Mod(minutes+eqTime+4*lon, 1440)
	ha := tst/4 - 180
	if ha < -180 {
		ha += 360
	}
	cosZen := math.Sin(lat*rad)*math.Sin(decl*rad) + math.Cos(lat*rad)*math.Cos(decl*rad)*math.Cos(ha*rad)
	cosZen = math.Max(-1, math.Min(1, cosZen))
	return 90 - math.Acos(cosZen)/rad
}

// Daylight returns how much daylight there is, 0..100 %: 0 below nautical
// twilight (-12°, dark enough for aurora), 100 from sunrise on.
func Daylight(t time.Time, lat, lon float64) float64 {
	e := Elevation(t, lat, lon)
	switch {
	case e <= -12:
		return 0
	case e >= 0:
		return 100
	}
	return math.Round((e + 12) / 12 * 100)
}
