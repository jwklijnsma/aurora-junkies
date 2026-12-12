// Package spaceweather fetches and parses the NOAA SWPC products the dashboard
// shows: solar wind (RTSW and the 7-day products), estimated Kp, GOES X-ray flux,
// hemispheric power, Dst, the ENLIL forecast and the OVATION aurora grid.
//
// The parsers take raw bytes, so tests feed them fixtures without a network.
package spaceweather

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Series names, shared by the store, the API and the UI.
const (
	Bt           = "bt"
	Bz           = "bz"
	Speed        = "speed"
	Density      = "density"
	DynPressure  = "pressure"
	XRay         = "xray"
	HPINorth     = "hpi_north"
	HPISouth     = "hpi_south"
	Dst          = "dst"
	Kp           = "kp"
	SpeedAhead   = "speed_ahead"
	DensityAhead = "density_ahead"
	AuroraMax    = "aurora_max"
)

// Point is one sample: unix seconds and a value.
type Point struct {
	T int64   `json:"t"`
	V float64 `json:"v"`
}

// Samples maps a series name to its points.
type Samples map[string][]Point

// Add appends one point when v is a real number.
func (s Samples) Add(name string, t time.Time, v float64) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	s[name] = append(s[name], Point{T: t.Unix(), V: v})
}

// Merge copies every series of o into s.
func (s Samples) Merge(o Samples) {
	for k, v := range o {
		s[k] = append(s[k], v...)
	}
}

// Sort orders every series by time.
func (s Samples) Sort() {
	for _, v := range s {
		sort.Slice(v, func(i, j int) bool { return v[i].T < v[j].T })
	}
}

// parseTime reads the time formats SWPC uses.
func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05.000", "2006-01-02 15:04:05",
		"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02_15:04",
	} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unknown time %q", s)
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

// pressure is the solar wind dynamic pressure in nPa: m_p * n * v^2.
func pressure(density, speed float64) float64 {
	return 1.6726e-6 * density * speed * speed
}

// ParseRTSWMag reads json/rtsw/rtsw_mag_1m.json (newest first, several sources;
// only the active one counts).
func ParseRTSWMag(b []byte) (Samples, error) {
	var rows []struct {
		TimeTag string   `json:"time_tag"`
		Active  bool     `json:"active"`
		Bt      *float64 `json:"bt"`
		BzGSM   *float64 `json:"bz_gsm"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("rtsw mag: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		if !r.Active {
			continue
		}
		t, err := parseTime(r.TimeTag)
		if err != nil {
			continue
		}
		if r.Bt != nil {
			s.Add(Bt, t, *r.Bt)
		}
		if r.BzGSM != nil {
			s.Add(Bz, t, *r.BzGSM)
		}
	}
	s.Sort()
	return s, nil
}

// ParseRTSWWind reads json/rtsw/rtsw_wind_1m.json.
func ParseRTSWWind(b []byte) (Samples, error) {
	var rows []struct {
		TimeTag string   `json:"time_tag"`
		Active  bool     `json:"active"`
		Speed   *float64 `json:"proton_speed"`
		Density *float64 `json:"proton_density"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("rtsw wind: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		if !r.Active {
			continue
		}
		t, err := parseTime(r.TimeTag)
		if err != nil {
			continue
		}
		if r.Speed != nil {
			s.Add(Speed, t, *r.Speed)
		}
		if r.Density != nil {
			s.Add(Density, t, *r.Density)
		}
		if r.Speed != nil && r.Density != nil {
			s.Add(DynPressure, t, pressure(*r.Density, *r.Speed))
		}
	}
	s.Sort()
	return s, nil
}

// table reads the products/*.json format: an array of arrays whose first row
// holds the column names.
func table(b []byte) ([]map[string]any, error) {
	var rows [][]any
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	head := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		head[i], _ = h.(string)
	}
	out := make([]map[string]any, 0, len(rows)-1)
	for _, r := range rows[1:] {
		m := map[string]any{}
		for i, v := range r {
			if i < len(head) {
				m[head[i]] = v
			}
		}
		out = append(out, m)
	}
	return out, nil
}

// ParseProductMag reads products/solar-wind/mag-7-day.json (history backfill).
func ParseProductMag(b []byte) (Samples, error) {
	rows, err := table(b)
	if err != nil {
		return nil, fmt.Errorf("mag product: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		ts, _ := r["time_tag"].(string)
		t, err := parseTime(ts)
		if err != nil {
			continue
		}
		if v, ok := num(r["bt"]); ok {
			s.Add(Bt, t, v)
		}
		if v, ok := num(r["bz_gsm"]); ok {
			s.Add(Bz, t, v)
		}
	}
	s.Sort()
	return s, nil
}

// ParseProductPlasma reads products/solar-wind/plasma-7-day.json.
func ParseProductPlasma(b []byte) (Samples, error) {
	rows, err := table(b)
	if err != nil {
		return nil, fmt.Errorf("plasma product: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		ts, _ := r["time_tag"].(string)
		t, err := parseTime(ts)
		if err != nil {
			continue
		}
		d, dok := num(r["density"])
		v, vok := num(r["speed"])
		if dok {
			s.Add(Density, t, d)
		}
		if vok {
			s.Add(Speed, t, v)
		}
		if dok && vok {
			s.Add(DynPressure, t, pressure(d, v))
		}
	}
	s.Sort()
	return s, nil
}

// ParseKp1m reads json/planetary_k_index_1m.json (estimated Kp per minute).
func ParseKp1m(b []byte) (Samples, error) {
	var rows []struct {
		TimeTag string   `json:"time_tag"`
		Est     *float64 `json:"estimated_kp"`
		Kp      *float64 `json:"kp_index"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("kp: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		t, err := parseTime(r.TimeTag)
		if err != nil {
			continue
		}
		switch {
		case r.Est != nil:
			s.Add(Kp, t, *r.Est)
		case r.Kp != nil:
			s.Add(Kp, t, *r.Kp)
		}
	}
	s.Sort()
	return s, nil
}

// ParseXRay reads json/goes/primary/xrays-*.json and keeps the long band
// (0.1-0.8 nm, the one flare classes use) as log10(W/m²).
func ParseXRay(b []byte) (Samples, error) {
	var rows []struct {
		TimeTag string   `json:"time_tag"`
		Flux    *float64 `json:"flux"`
		Energy  string   `json:"energy"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("xray: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		if r.Energy != "0.1-0.8nm" || r.Flux == nil || *r.Flux <= 0 {
			continue
		}
		t, err := parseTime(r.TimeTag)
		if err != nil {
			continue
		}
		s.Add(XRay, t, math.Log10(*r.Flux))
	}
	s.Sort()
	return s, nil
}

// ParseDst reads products/kyoto-dst.json ([{time_tag, dst}] or the table form).
func ParseDst(b []byte) (Samples, error) {
	s := Samples{}
	var rows []map[string]any
	if err := json.Unmarshal(b, &rows); err != nil {
		if rows, err = table(b); err != nil {
			return nil, fmt.Errorf("dst: %w", err)
		}
	}
	for _, r := range rows {
		ts, _ := r["time_tag"].(string)
		t, err := parseTime(ts)
		if err != nil {
			continue
		}
		if v, ok := num(r["dst"]); ok {
			s.Add(Dst, t, v)
		}
	}
	s.Sort()
	return s, nil
}

// ParseHemiPower reads text/aurora-nowcast-hemi-power.txt: observation time,
// forecast time, north GW, south GW. The observation time is used.
func ParseHemiPower(b []byte) (Samples, error) {
	s := Samples{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		t, err := parseTime(f[0])
		if err != nil {
			continue
		}
		if v, err := strconv.ParseFloat(f[2], 64); err == nil {
			s.Add(HPINorth, t, v)
		}
		if v, err := strconv.ParseFloat(f[3], 64); err == nil {
			s.Add(HPISouth, t, v)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	s.Sort()
	return s, nil
}

// ParseEnlil reads json/enlil_time_series.json: the WSA-ENLIL model at Earth,
// a few days back and ahead. Only the forecast part is interesting.
func ParseEnlil(b []byte) (Samples, error) {
	var rows []struct {
		TimeTag string   `json:"time_tag"`
		N       *float64 `json:"earth_particles_per_cm3"`
		V       *float64 `json:"v_r"`
	}
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, fmt.Errorf("enlil: %w", err)
	}
	s := Samples{}
	for _, r := range rows {
		t, err := parseTime(r.TimeTag)
		if err != nil {
			continue
		}
		if r.V != nil {
			s.Add(SpeedAhead, t, *r.V)
		}
		if r.N != nil {
			s.Add(DensityAhead, t, *r.N)
		}
	}
	s.Sort()
	return s, nil
}

// Ovation is the OVATION Prime short-term aurora forecast on a 1°x1° grid.
type Ovation struct {
	Observed time.Time `json:"observed"`
	Forecast time.Time `json:"forecast"`
	// grid[lon][lat+90], 0..100 (%)
	grid [360][181]uint8
}

// ParseOvation reads json/ovation_aurora_latest.json.
func ParseOvation(b []byte) (*Ovation, error) {
	var raw struct {
		Observed string      `json:"Observation Time"`
		Forecast string      `json:"Forecast Time"`
		Coords   [][]float64 `json:"coordinates"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("ovation: %w", err)
	}
	if len(raw.Coords) == 0 {
		return nil, fmt.Errorf("ovation: no coordinates")
	}
	o := &Ovation{}
	o.Observed, _ = parseTime(raw.Observed)
	o.Forecast, _ = parseTime(raw.Forecast)
	for _, c := range raw.Coords {
		if len(c) < 3 {
			continue
		}
		lon := int(math.Round(c[0]))
		lat := int(math.Round(c[1]))
		if lon < 0 || lon > 359 || lat < -90 || lat > 90 {
			continue
		}
		o.grid[lon][lat+90] = uint8(math.Max(0, math.Min(100, c[2])))
	}
	return o, nil
}

// At returns the aurora probability (%) at a place, from the nearest grid cell.
func (o *Ovation) At(lat, lon float64) int {
	if o == nil {
		return 0
	}
	la := int(math.Round(lat))
	lo := int(math.Round(math.Mod(lon+360, 360))) % 360
	if la < -90 || la > 90 {
		return 0
	}
	return int(o.grid[lo][la+90])
}

// Max returns the highest value in a hemisphere (north = true).
func (o *Ovation) Max(north bool) int {
	if o == nil {
		return 0
	}
	m := uint8(0)
	from, to := 0, 90
	if north {
		from, to = 91, 181
	}
	for lon := 0; lon < 360; lon++ {
		for i := from; i < to; i++ {
			if o.grid[lon][i] > m {
				m = o.grid[lon][i]
			}
		}
	}
	return int(m)
}

// Cells returns the non-zero cells as [lon(-180..179), lat, value], for the map.
func (o *Ovation) Cells(min int) [][3]int {
	if o == nil {
		return nil
	}
	var out [][3]int
	for lon := 0; lon < 360; lon++ {
		for i := 0; i < 181; i++ {
			v := int(o.grid[lon][i])
			if v >= min && v > 0 {
				l := lon
				if l >= 180 {
					l -= 360
				}
				out = append(out, [3]int{l, i - 90, v})
			}
		}
	}
	return out
}

// Set stores one cell (used by the demo generator).
func (o *Ovation) Set(lat, lon int, v uint8) {
	lo := ((lon % 360) + 360) % 360
	if lat < -90 || lat > 90 {
		return
	}
	o.grid[lo][lat+90] = v
}
