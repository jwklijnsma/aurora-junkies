// Package locations rates places for aurora watching right now: the OVATION
// probability over the place, how dark it is, and how clear the sky is.
package locations

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/app/sun"
)

// Place is somewhere to watch from (a location or a webcam).
type Place struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

// Weather at a place, from Open-Meteo.
type Weather struct {
	CloudCover float64 `json:"cloud_cover"` // %
	Temp       float64 `json:"temp"`        // °C
	FeelsLike  float64 `json:"feels_like"`  // °C
	Wind       float64 `json:"wind"`        // m/s
	Rain       float64 `json:"rain"`        // mm in the last interval
	At         int64   `json:"at"`          // unix seconds of the observation
}

// Conditions combine everything for one place.
type Conditions struct {
	Probability int      `json:"probability"` // OVATION, %
	Daylight    float64  `json:"daylight"`    // %, 0 = dark enough
	Visibility  *float64 `json:"visibility"`  // % clear sky; nil without weather
	Score       float64  `json:"score"`       // 0..100
	Weather     *Weather `json:"weather,omitempty"`
}

var slugRE = regexp.MustCompile(`[^a-z0-9]+`)

// Slug makes an id from a name.
func Slug(s string) string {
	r := strings.NewReplacer("ø", "o", "æ", "ae", "å", "a", "ä", "a", "ö", "o", "ü", "u", "é", "e", "í", "i", "ð", "d", "þ", "th")
	return strings.Trim(slugRE.ReplaceAllString(r.Replace(strings.ToLower(s)), "-"), "-")
}

// Load reads a JSON list of places from file, or from def when file is empty.
func Load(file string, def []byte) ([]Place, error) {
	b := def
	if file != "" {
		var err error
		if b, err = os.ReadFile(file); err != nil {
			return nil, err
		}
	}
	var ps []Place
	if err := json.Unmarshal(b, &ps); err != nil {
		return nil, fmt.Errorf("locations: %w", err)
	}
	seen := map[string]bool{}
	for i := range ps {
		p := &ps[i]
		if p.Name == "" || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
			return nil, fmt.Errorf("locations: entry %d (%q) needs a name and a valid lat/lon", i+1, p.Name)
		}
		if p.ID == "" {
			p.ID = Slug(p.Name)
		}
		if seen[p.ID] {
			return nil, fmt.Errorf("locations: duplicate id %q", p.ID)
		}
		seen[p.ID] = true
	}
	return ps, nil
}

// Rate works out the conditions at p.
func Rate(p Place, o *sw.Ovation, w *Weather, now time.Time) Conditions {
	c := Conditions{
		Probability: o.At(p.Lat, p.Lon),
		Daylight:    sun.Daylight(now, p.Lat, p.Lon),
		Weather:     w,
	}
	clear := 1.0
	if w != nil {
		v := math.Max(0, 100-w.CloudCover)
		c.Visibility = &v
		clear = v / 100
	}
	c.Score = math.Round(float64(c.Probability)*(1-c.Daylight/100)*clear*10) / 10
	return c
}

// WeatherClient reads current weather from the Open-Meteo forecast API
// (no key needed); many places in one request.
type WeatherClient struct {
	Base string
	HTTP *http.Client
}

// Fetch returns the weather per place, in the same order.
func (c *WeatherClient) Fetch(ctx context.Context, ps []Place) ([]*Weather, error) {
	out := make([]*Weather, len(ps))
	for start := 0; start < len(ps); start += 50 {
		end := min(start+50, len(ps))
		ws, err := c.fetch(ctx, ps[start:end])
		if err != nil {
			return out, err
		}
		copy(out[start:], ws)
	}
	return out, nil
}

func (c *WeatherClient) fetch(ctx context.Context, ps []Place) ([]*Weather, error) {
	lats := make([]string, len(ps))
	lons := make([]string, len(ps))
	for i, p := range ps {
		lats[i] = fmt.Sprintf("%.3f", p.Lat)
		lons[i] = fmt.Sprintf("%.3f", p.Lon)
	}
	q := url.Values{}
	q.Set("latitude", strings.Join(lats, ","))
	q.Set("longitude", strings.Join(lons, ","))
	q.Set("current", "cloud_cover,temperature_2m,apparent_temperature,wind_speed_10m,precipitation")
	q.Set("wind_speed_unit", "ms")
	q.Set("timezone", "GMT")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/v1/forecast?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo: HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	type cur struct {
		Current struct {
			Time   string   `json:"time"`
			Cloud  *float64 `json:"cloud_cover"`
			Temp   *float64 `json:"temperature_2m"`
			Feels  *float64 `json:"apparent_temperature"`
			Wind   *float64 `json:"wind_speed_10m"`
			Precip *float64 `json:"precipitation"`
		} `json:"current"`
	}
	var many []cur
	if len(ps) == 1 { // one place: an object, not a list
		var one cur
		if err := json.Unmarshal(b, &one); err != nil {
			return nil, fmt.Errorf("open-meteo: %w", err)
		}
		many = []cur{one}
	} else if err := json.Unmarshal(b, &many); err != nil {
		return nil, fmt.Errorf("open-meteo: %w", err)
	}
	out := make([]*Weather, len(ps))
	for i := range out {
		if i >= len(many) || many[i].Current.Cloud == nil {
			continue
		}
		c := many[i].Current
		w := &Weather{CloudCover: *c.Cloud}
		if c.Temp != nil {
			w.Temp = *c.Temp
		}
		if c.Feels != nil {
			w.FeelsLike = *c.Feels
		}
		if c.Wind != nil {
			w.Wind = *c.Wind
		}
		if c.Precip != nil {
			w.Rain = *c.Precip
		}
		if t, err := time.ParseInLocation("2006-01-02T15:04", c.Time, time.UTC); err == nil {
			w.At = t.Unix()
		}
		out[i] = w
	}
	return out, nil
}

// DemoWeather is made-up weather for demo mode: some clear, some cloudy.
func DemoWeather(ps []Place, now time.Time) []*Weather {
	out := make([]*Weather, len(ps))
	for i, p := range ps {
		h := math.Abs(math.Sin(p.Lat*12.9898+p.Lon*78.233) * 43758.5453)
		f := h - math.Floor(h)
		out[i] = &Weather{
			CloudCover: math.Round(math.Pow(f, 1.6) * 100),
			Temp:       math.Round((12-math.Abs(p.Lat)*0.35-f*6)*10) / 10,
			Wind:       math.Round(f*90) / 10,
			At:         now.Truncate(15 * time.Minute).Unix(),
		}
		out[i].FeelsLike = math.Round((out[i].Temp-out[i].Wind*0.7)*10) / 10
		if f > 0.85 {
			out[i].Rain = math.Round((f-0.85)*40) / 10
		}
	}
	return out
}
