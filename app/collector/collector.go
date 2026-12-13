// Package collector refreshes everything on a schedule: space weather into the
// history store, the OVATION grid and the ENLIL forecast in memory, and the
// weather for every location and webcam.
package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jwklijnsma/aurora-junkies/app/history"
	"github.com/jwklijnsma/aurora-junkies/app/imagecache"
	"github.com/jwklijnsma/aurora-junkies/app/locations"
	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/app/stormwatch"
	"github.com/jwklijnsma/aurora-junkies/app/webcams"
)

// Space images shown on the dashboard.
var SpaceImages = []struct{ ID, Name, URL string }{
	{"sun", "Sun (SDO AIA 193 Å)", "https://sdo.gsfc.nasa.gov/assets/img/latest/latest_512_0193.jpg"},
	{"coronagraph", "Coronagraph (SOHO LASCO C3)", "https://soho.nascom.nasa.gov/data/realtime/c3/512/latest.jpg"},
	{"enlil", "WSA-ENLIL solar wind model", ""}, // resolved from the SWPC animation list
}

// Options configure a Collector.
type Options struct {
	SW        *sw.Client
	Weather   *locations.WeatherClient
	Store     *history.Store
	Images    *imagecache.Cache
	Locations []locations.Place
	Webcams   []webcams.Webcam
	Refresh   time.Duration
	WeatherEv time.Duration
	Demo      bool
	Offline   bool
	Log       *slog.Logger
	Now       func() time.Time
	Alerts    *stormwatch.Telegram // nil = storm level changes are only logged
}

// Collector holds the live state.
type Collector struct {
	o Options

	mu          sync.RWMutex
	ovation     *sw.Ovation
	forecast    sw.Samples
	weather     map[string]*locations.Weather // place id -> weather
	errors      map[string]string
	lastSW      time.Time
	lastWeather time.Time
	backfilled  bool
	storm       *stormwatch.Machine
	stormAt     time.Time // last minute evaluated
	lastAlert   string
}

// New makes a collector and registers the images it serves.
func New(o Options) *Collector {
	if o.Now == nil {
		o.Now = time.Now
	}
	c := &Collector{o: o, forecast: sw.Samples{}, weather: map[string]*locations.Weather{}, errors: map[string]string{},
		storm: stormwatch.New()}
	for _, s := range SpaceImages {
		src := imagecache.Source{URL: s.URL}
		if s.ID == "enlil" {
			src.Resolve = c.latestEnlilFrame
		}
		o.Images.Register("space/"+s.ID, src)
	}
	for _, w := range o.Webcams {
		o.Images.Register("cam/"+w.ID, imagecache.Source{URL: w.URL})
	}
	if o.Demo {
		hues := map[string]int{"space/sun": 40, "space/coronagraph": 210, "space/enlil": 10}
		o.Images.Fake = func(id string) imagecache.Image {
			h, ok := hues[id]
			if !ok {
				h = 110 + len(id)*7%60
			}
			return imagecache.Placeholder(strings.TrimPrefix(strings.TrimPrefix(id, "cam/"), "space/"), h)
		}
	}
	return c
}

// Run refreshes until ctx ends.
func (c *Collector) Run(ctx context.Context) {
	c.RefreshSpaceWeather(ctx)
	c.RefreshWeather(ctx)
	swT := time.NewTicker(c.o.Refresh)
	wT := time.NewTicker(c.o.WeatherEv)
	defer swT.Stop()
	defer wT.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-swT.C:
			c.RefreshSpaceWeather(ctx)
		case <-wT.C:
			c.RefreshWeather(ctx)
		}
	}
}

// RefreshSpaceWeather fetches SWPC (or makes demo data) and stores it.
func (c *Collector) RefreshSpaceWeather(ctx context.Context) {
	if c.o.Offline {
		return
	}
	now := c.o.Now()
	var r *sw.Result
	if c.o.Demo {
		r = sw.Demo(now)
	} else {
		c.mu.RLock()
		backfill := !c.backfilled
		c.mu.RUnlock()
		r = c.o.SW.Fetch(ctx, backfill)
	}
	if r.Ovation != nil {
		r.Samples.Add(sw.AuroraMax, r.Ovation.Observed.Truncate(time.Minute), float64(r.Ovation.Max(true)))
	}
	c.o.Store.Add(r.Samples)
	if err := c.o.Store.Save(); err != nil {
		c.o.Log.Warn("saving history failed", "err", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if r.Ovation != nil {
		c.ovation = r.Ovation
	}
	if len(r.Forecast) > 0 {
		c.forecast = r.Forecast
	}
	for k := range c.errors {
		if strings.HasPrefix(k, "swpc:") {
			delete(c.errors, k)
		}
	}
	for k, v := range r.Errors {
		c.errors["swpc:"+k] = v
	}
	if len(r.Errors) > 0 {
		c.o.Log.Warn("some SWPC products failed", "errors", r.Errors)
	}
	if len(r.Samples) > 0 {
		c.backfilled = true
		c.lastSW = now
	}
	c.evaluateStormLocked(ctx, now)
}

// valuesAt reads the storm inputs from the history as they were at t.
func (c *Collector) valuesAt(t time.Time) (stormwatch.Values, bool) {
	get := func(name string, maxAge time.Duration) float64 {
		p, ok := c.o.Store.At(name, t, maxAge)
		if !ok {
			return 0
		}
		return p.V
	}
	if _, ok := c.o.Store.At(sw.Speed, t, 30*time.Minute); !ok {
		return stormwatch.Values{}, false
	}
	return stormwatch.Values{
		Speed: get(sw.Speed, 30*time.Minute), Density: get(sw.Density, 30*time.Minute),
		Pressure: get(sw.DynPressure, 30*time.Minute), Bt: get(sw.Bt, 30*time.Minute),
		Bz: get(sw.Bz, 30*time.Minute), HPINorth: get(sw.HPINorth, time.Hour), HPISouth: get(sw.HPISouth, time.Hour),
		Dst: get(sw.Dst, 3*time.Hour), Kp: get(sw.Kp, time.Hour),
	}, true
}

// evaluateStormLocked feeds the storm machine one evaluation per minute since
// the last one (the first time: the last hour, silently, to start in the right
// state). The data is a couple of minutes behind, so it stops 2 minutes ago.
func (c *Collector) evaluateStormLocked(ctx context.Context, now time.Time) {
	end := now.Add(-2 * time.Minute).Truncate(time.Minute)
	start := c.stormAt.Add(time.Minute)
	replay := c.stormAt.IsZero()
	if replay || end.Sub(start) > 3*time.Hour {
		start, replay = end.Add(-time.Hour), true
	}
	var alert string
	for t := start; !t.After(end); t = t.Add(time.Minute) {
		v, ok := c.valuesAt(t)
		if !ok {
			continue
		}
		if a := c.storm.Process(t, v); a != "" && !replay {
			alert = a
		}
		c.stormAt = t
	}
	if alert == "" {
		return
	}
	c.lastAlert = alert
	c.o.Log.Info("storm level changed", "alert", alert)
	if c.o.Alerts != nil && !c.o.Demo {
		go func() {
			sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			if err := c.o.Alerts.Send(sctx, "aurora-junkies: "+alert); err != nil {
				c.o.Log.Warn("sending the storm alert failed", "err", err)
			}
		}()
	}
}

// Storm returns the storm level and the last alert text.
func (c *Collector) Storm() (stormwatch.State, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.storm.State(), c.lastAlert
}

// places returns every location and webcam, for the weather request.
func (c *Collector) places() []locations.Place {
	ps := append([]locations.Place(nil), c.o.Locations...)
	for _, w := range c.o.Webcams {
		ps = append(ps, w.Place)
	}
	return ps
}

// RefreshWeather fetches the current weather for every place.
func (c *Collector) RefreshWeather(ctx context.Context) {
	if c.o.Offline {
		return
	}
	ps := c.places()
	var ws []*locations.Weather
	var err error
	if c.o.Demo {
		ws = locations.DemoWeather(ps, c.o.Now())
	} else {
		ws, err = c.o.Weather.Fetch(ctx, ps)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err != nil {
		c.errors["weather"] = err.Error()
		c.o.Log.Warn("weather refresh failed", "err", err)
	} else {
		delete(c.errors, "weather")
		c.lastWeather = c.o.Now()
	}
	for i, w := range ws {
		if w != nil {
			c.weather[ps[i].ID] = w
		}
	}
}

// latestEnlilFrame picks the ENLIL animation frame closest to now.
func (c *Collector) latestEnlilFrame(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.o.SW.Base+"/products/animations/enlil.json", nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var frames []struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&frames); err != nil {
		return "", err
	}
	return PickEnlilFrame(frames2urls(frames), c.o.Now(), c.o.SW.Base)
}

func frames2urls(f []struct {
	URL string `json:"url"`
}) []string {
	out := make([]string, len(f))
	for i, x := range f {
		out[i] = x.URL
	}
	return out
}

// PickEnlilFrame chooses the frame whose timestamp (…_YYYYMMDDTHHMMSS.jpg) is
// the latest one not after now.
func PickEnlilFrame(urls []string, now time.Time, base string) (string, error) {
	best := ""
	var bestT time.Time
	for _, u := range urls {
		i := strings.LastIndex(u, "_")
		j := strings.LastIndex(u, ".")
		if i < 0 || j <= i {
			continue
		}
		t, err := time.Parse("20060102T150405", u[i+1:j])
		if err != nil || t.After(now) {
			continue
		}
		if best == "" || t.After(bestT) {
			best, bestT = u, t
		}
	}
	if best == "" {
		return "", fmt.Errorf("no ENLIL frame before %s", now.Format(time.RFC3339))
	}
	if strings.HasPrefix(best, "/") {
		best = base + best
	}
	return best, nil
}

// ---- read side, for the controllers ----

// Status is the health of the data.
type Status struct {
	LastSpaceWeather *time.Time        `json:"last_space_weather"`
	LastWeather      *time.Time        `json:"last_weather"`
	OvationObserved  *time.Time        `json:"ovation_observed"`
	HistoryFrom      *time.Time        `json:"history_from"`
	Errors           map[string]string `json:"errors"`
	Demo             bool              `json:"demo"`
}

func tp(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	t = t.UTC()
	return &t
}

// Status reports when data last came in.
func (c *Collector) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	errs := make(map[string]string, len(c.errors))
	for k, v := range c.errors {
		errs[k] = v
	}
	st := Status{LastSpaceWeather: tp(c.lastSW), LastWeather: tp(c.lastWeather), Errors: errs, Demo: c.o.Demo,
		HistoryFrom: tp(c.o.Store.Oldest())}
	if c.ovation != nil {
		st.OvationObserved = tp(c.ovation.Observed)
	}
	return st
}

// Ready is true once space weather has been loaded (or history is on disk).
func (c *Collector) Ready() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return !c.lastSW.IsZero() || !c.o.Store.Oldest().IsZero()
}

// Ovation returns the current grid (may be nil).
func (c *Collector) Ovation() *sw.Ovation {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ovation
}

// Forecast returns the points of a forecast series between from and to.
func (c *Collector) Forecast(name string, from, to time.Time) []sw.Point {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var out []sw.Point
	for _, p := range c.forecast[name] {
		if p.T >= from.Unix() && p.T <= to.Unix() {
			out = append(out, p)
		}
	}
	return out
}

// ForecastAt returns the forecast value closest to t.
func (c *Collector) ForecastAt(name string, t time.Time) (sw.Point, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	pts := c.forecast[name]
	if len(pts) == 0 {
		return sw.Point{}, false
	}
	i := sort.Search(len(pts), func(i int) bool { return pts[i].T >= t.Unix() })
	switch {
	case i == 0:
		return pts[0], true
	case i == len(pts):
		return pts[len(pts)-1], true
	case t.Unix()-pts[i-1].T < pts[i].T-t.Unix():
		return pts[i-1], true
	}
	return pts[i], true
}

// Rated is a place with its current conditions.
type Rated struct {
	locations.Place
	locations.Conditions
}

// RatedCam is a webcam with its current conditions.
type RatedCam struct {
	webcams.Webcam
	locations.Conditions
	Image     string `json:"image"`
	Available bool   `json:"available"` // false: the camera's last image could not be fetched
}

// Locations returns every location rated now, best first.
func (c *Collector) Locations() []Rated {
	c.mu.RLock()
	defer c.mu.RUnlock()
	now := c.o.Now()
	out := make([]Rated, len(c.o.Locations))
	for i, p := range c.o.Locations {
		out[i] = Rated{Place: p, Conditions: locations.Rate(p, c.ovation, c.weather[p.ID], now)}
	}
	sort.SliceStable(out, func(i, j int) bool { return better(out[i].Conditions, out[j].Conditions) })
	return out
}

// Webcams returns every webcam rated now, best first.
func (c *Collector) Webcams() []RatedCam {
	c.mu.RLock()
	defer c.mu.RUnlock()
	now := c.o.Now()
	out := make([]RatedCam, len(c.o.Webcams))
	for i, w := range c.o.Webcams {
		out[i] = RatedCam{Webcam: w, Conditions: locations.Rate(w.Place, c.ovation, c.weather[w.ID], now),
			Image: "/api/v1/images/cam/" + w.ID, Available: !c.o.Images.Broken("cam/" + w.ID)}
	}
	// cameras that are down go last, whatever their score
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Available != out[j].Available {
			return out[i].Available
		}
		return better(out[i].Conditions, out[j].Conditions)
	})
	return out
}

func better(a, b locations.Conditions) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	return a.Probability > b.Probability
}
