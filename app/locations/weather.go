package locations

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// WeatherClient gets the current weather for many places. MET Norway
// (api.met.no, the yr.no model) comes first: it is the best model for the
// Nordics and has no daily quota. Places it cannot answer for fall back to
// Open-Meteo, which also gives visibility (fog). With Source "openmeteo" only
// Open-Meteo is used.
type WeatherClient struct {
	Base      string // Open-Meteo, e.g. https://api.open-meteo.com
	MetBase   string // MET Norway, e.g. https://api.met.no; empty = Open-Meteo only
	Source    string // "metno" (default) or "openmeteo"
	UserAgent string // MET Norway requires one that identifies the app
	HTTP      *http.Client

	mu    sync.Mutex
	cache map[string]metEntry // MET Norway answers, kept until their Expires
}

type metEntry struct {
	w       *Weather
	expires time.Time
}

func (c *WeatherClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// Fetch returns the weather per place, in the same order. The error is only
// set when places are left without weather.
func (c *WeatherClient) Fetch(ctx context.Context, ps []Place) ([]*Weather, error) {
	out := make([]*Weather, len(ps))
	var metErr error
	if c.MetBase != "" && c.Source != "openmeteo" {
		metErr = c.fetchMet(ctx, ps, out)
	}
	var missing []int
	for i := range out {
		if out[i] == nil {
			missing = append(missing, i)
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	sub := make([]Place, len(missing))
	for j, i := range missing {
		sub[j] = ps[i]
	}
	ws, err := c.OpenMeteo(ctx, sub)
	for j, i := range missing {
		if j < len(ws) && ws[j] != nil {
			out[i] = ws[j]
		}
	}
	if err != nil {
		if metErr != nil {
			return out, fmt.Errorf("%v; fallback: %w", metErr, err)
		}
		return out, err
	}
	return out, nil
}

// fetchMet asks MET Norway for each place (4 at a time), reusing answers until
// they expire, as their terms ask.
func (c *WeatherClient) fetchMet(ctx context.Context, ps []Place, out []*Weather) error {
	now := time.Now()
	c.mu.Lock()
	if c.cache == nil {
		c.cache = map[string]metEntry{}
	}
	c.mu.Unlock()
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	failed := 0
	for i, p := range ps {
		key := fmt.Sprintf("%.4f,%.4f", p.Lat, p.Lon)
		c.mu.Lock()
		e, ok := c.cache[key]
		c.mu.Unlock()
		if ok && now.Before(e.expires) {
			out[i] = e.w
			continue
		}
		wg.Add(1)
		go func(i int, p Place, key string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			w, exp, err := c.met(ctx, p)
			if err != nil {
				errMu.Lock()
				failed++
				if firstErr == nil {
					firstErr = err
				}
				errMu.Unlock()
				return
			}
			out[i] = w
			c.mu.Lock()
			c.cache[key] = metEntry{w: w, expires: exp}
			c.mu.Unlock()
		}(i, p, key)
	}
	wg.Wait()
	if firstErr != nil {
		return fmt.Errorf("met.no: %d of %d places failed, first: %w", failed, len(ps), firstErr)
	}
	return nil
}

func (c *WeatherClient) met(ctx context.Context, p Place) (*Weather, time.Time, error) {
	u := fmt.Sprintf("%s/weatherapi/locationforecast/2.0/compact?lat=%.4f&lon=%.4f", c.MetBase, p.Lat, p.Lon)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, time.Time{}, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		head, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return nil, time.Time{}, fmt.Errorf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(head)))
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, time.Time{}, err
	}
	w, err := ParseMetNo(b, time.Now())
	if err != nil {
		return nil, time.Time{}, err
	}
	exp := time.Now().Add(30 * time.Minute)
	if t, err := http.ParseTime(resp.Header.Get("Expires")); err == nil && t.After(time.Now()) {
		exp = t
	}
	return w, exp, nil
}

// ParseMetNo reads a locationforecast/2.0/compact answer and returns the
// weather of the time step closest to now.
func ParseMetNo(b []byte, now time.Time) (*Weather, error) {
	var doc struct {
		Properties struct {
			Timeseries []struct {
				Time string `json:"time"`
				Data struct {
					Instant struct {
						Details struct {
							Temp  *float64 `json:"air_temperature"`
							Cloud *float64 `json:"cloud_area_fraction"`
							Wind  *float64 `json:"wind_speed"`
							Hum   *float64 `json:"relative_humidity"`
						} `json:"details"`
					} `json:"instant"`
					Next1h struct {
						Details struct {
							Precip *float64 `json:"precipitation_amount"`
						} `json:"details"`
					} `json:"next_1_hours"`
				} `json:"data"`
			} `json:"timeseries"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("met.no: %w", err)
	}
	best := -1
	var bestDiff time.Duration
	var bestT time.Time
	for i, ts := range doc.Properties.Timeseries {
		t, err := time.Parse(time.RFC3339, ts.Time)
		if err != nil || ts.Data.Instant.Details.Cloud == nil || ts.Data.Instant.Details.Temp == nil {
			continue
		}
		d := t.Sub(now)
		if d < 0 {
			d = -d
		}
		if best < 0 || d < bestDiff {
			best, bestDiff, bestT = i, d, t
		}
	}
	if best < 0 {
		return nil, fmt.Errorf("met.no: no usable time step")
	}
	d := doc.Properties.Timeseries[best].Data
	w := &Weather{CloudCover: *d.Instant.Details.Cloud, Temp: *d.Instant.Details.Temp, At: bestT.Unix(), Source: "metno"}
	if d.Instant.Details.Wind != nil {
		w.Wind = *d.Instant.Details.Wind
	}
	if d.Next1h.Details.Precip != nil {
		w.Rain = *d.Next1h.Details.Precip
	}
	w.FeelsLike = math.Round(WindChill(w.Temp, w.Wind)*10) / 10
	return w, nil
}

// WindChill is the apparent temperature (°C) for wind in m/s (North American /
// UK formula; it only applies at or below 10 °C and above 4.8 km/h).
func WindChill(t, ms float64) float64 {
	kmh := ms * 3.6
	if t > 10 || kmh <= 4.8 {
		return t
	}
	v := math.Pow(kmh, 0.16)
	return 13.12 + 0.6215*t - 11.37*v + 0.3965*t*v
}

// HazePercent turns visibility in metres into a 0..100 % haze value: 20 km or
// more is clear, 0 m is fully hazy.
func HazePercent(visibility float64) float64 {
	if math.IsNaN(visibility) || visibility < 0 {
		return 0
	}
	return math.Round(100 * (1 - math.Min(1, visibility/20000)))
}

// OpenMeteo reads current weather from the Open-Meteo forecast API (no key
// needed), up to 50 places per request.
func (c *WeatherClient) OpenMeteo(ctx context.Context, ps []Place) ([]*Weather, error) {
	out := make([]*Weather, len(ps))
	for start := 0; start < len(ps); start += 50 {
		end := min(start+50, len(ps))
		ws, err := c.openMeteo(ctx, ps[start:end])
		if err != nil {
			return out, fmt.Errorf("open-meteo: %w", err)
		}
		copy(out[start:], ws)
	}
	return out, nil
}

func (c *WeatherClient) openMeteo(ctx context.Context, ps []Place) ([]*Weather, error) {
	lats := make([]string, len(ps))
	lons := make([]string, len(ps))
	for i, p := range ps {
		lats[i] = fmt.Sprintf("%.3f", p.Lat)
		lons[i] = fmt.Sprintf("%.3f", p.Lon)
	}
	q := url.Values{}
	q.Set("latitude", strings.Join(lats, ","))
	q.Set("longitude", strings.Join(lons, ","))
	q.Set("current", "cloud_cover,temperature_2m,apparent_temperature,wind_speed_10m,precipitation,visibility")
	q.Set("wind_speed_unit", "ms")
	q.Set("timezone", "GMT")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/v1/forecast?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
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
			Vis    *float64 `json:"visibility"`
		} `json:"current"`
	}
	var many []cur
	if len(ps) == 1 { // one place: an object, not a list
		var one cur
		if err := json.Unmarshal(b, &one); err != nil {
			return nil, err
		}
		many = []cur{one}
	} else if err := json.Unmarshal(b, &many); err != nil {
		return nil, err
	}
	out := make([]*Weather, len(ps))
	for i := range out {
		if i >= len(many) || many[i].Current.Cloud == nil {
			continue
		}
		c := many[i].Current
		w := &Weather{CloudCover: *c.Cloud, Source: "openmeteo"}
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
		if c.Vis != nil {
			w.Fog = HazePercent(*c.Vis)
		}
		if t, err := time.ParseInLocation("2006-01-02T15:04", c.Time, time.UTC); err == nil {
			w.At = t.Unix()
		}
		out[i] = w
	}
	return out, nil
}
