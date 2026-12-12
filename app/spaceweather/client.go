package spaceweather

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Paths of the SWPC products, relative to the base URL.
var (
	PathRTSWMag   = "/json/rtsw/rtsw_mag_1m.json"
	PathRTSWWind  = "/json/rtsw/rtsw_wind_1m.json"
	PathKp3h      = "/products/noaa-planetary-k-index.json"
	PathKp1m      = "/json/planetary_k_index_1m.json"
	PathXRay1d    = "/json/goes/primary/xrays-1-day.json"
	PathXRay7d    = "/json/goes/primary/xrays-7-day.json"
	PathDst       = "/products/kyoto-dst.json"
	PathHemiPower = "/text/aurora-nowcast-hemi-power.txt"
	PathEnlil     = "/json/enlil_time_series.json"
	PathOvation   = "/json/ovation_aurora_latest.json"
)

// Client fetches SWPC products.
type Client struct {
	Base      string
	HTTP      *http.Client
	UserAgent string
}

// Result of one refresh. Errors are per source: one broken product does not
// hide the others.
type Result struct {
	Samples  Samples           // observed data
	Forecast Samples           // ENLIL, ahead of now
	Ovation  *Ovation          // nil when it could not be fetched
	Errors   map[string]string // source path -> error
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+path, nil)
	if err != nil {
		return nil, err
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 45 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

type job struct {
	path  string
	parse func([]byte) (Samples, error)
	into  *Samples
}

// Fetch gets the recent data. With backfill it also reads the longer products.
func (c *Client) Fetch(ctx context.Context, backfill bool) *Result {
	r := &Result{Samples: Samples{}, Forecast: Samples{}, Errors: map[string]string{}}
	jobs := []job{
		{PathRTSWMag, ParseRTSWMag, &r.Samples},
		{PathRTSWWind, ParseRTSWWind, &r.Samples},
		{PathKp1m, ParseKp1m, &r.Samples},
		{PathXRay1d, ParseXRay, &r.Samples},
		{PathDst, ParseDst, &r.Samples},
		{PathHemiPower, ParseHemiPower, &r.Samples},
		{PathEnlil, ParseEnlil, &r.Forecast},
	}
	// A fresh install starts with a week of X-rays and 3-hourly Kp. NOAA retired
	// the 7-day solar wind products; Bt, Bz, speed and density history starts
	// with the real-time data (about a day) and grows from there.
	if backfill {
		jobs = append(jobs,
			job{PathXRay7d, ParseXRay, &r.Samples},
			job{PathKp3h, ParseKp3h, &r.Samples},
		)
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			b, err := c.get(ctx, j.path)
			var s Samples
			if err == nil {
				s, err = j.parse(b)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				r.Errors[j.path] = err.Error()
				return
			}
			j.into.Merge(s)
		}(j)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		b, err := c.get(ctx, PathOvation)
		var o *Ovation
		if err == nil {
			o, err = ParseOvation(b)
		}
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			r.Errors[PathOvation] = err.Error()
			return
		}
		r.Ovation = o
	}()
	wg.Wait()
	r.Samples.Sort()
	r.Forecast.Sort()
	return r
}
