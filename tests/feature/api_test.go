// Feature tests: the whole app over HTTP, with NOAA and Open-Meteo replaced by
// a local server that serves the fixtures.
package feature

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jwklijnsma/aurora-junkies/bootstrap"
	"github.com/jwklijnsma/aurora-junkies/config"
)

var clock = time.Date(2026, 12, 12, 17, 0, 0, 0, time.UTC)

func upstream(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/forecast" {
			// as many answers as places asked for
			n := strings.Count(r.URL.Query().Get("latitude"), ",") + 1
			var out []map[string]any
			for i := 0; i < n; i++ {
				out = append(out, map[string]any{"current": map[string]any{
					"time": "2026-12-12T16:45", "cloud_cover": float64(i * 10 % 100), "temperature_2m": -5.0,
					"apparent_temperature": -9.0, "wind_speed_10m": 3.0, "precipitation": 0.0}})
			}
			json.NewEncoder(w).Encode(out)
			return
		}
		http.FileServer(http.Dir("../fixtures/swpc")).ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newApp(t *testing.T, env map[string]string) *bootstrap.App {
	t.Helper()
	for k, v := range env {
		t.Setenv(k, v)
	}
	t.Setenv("AURORA_DATA_DIR", t.TempDir())
	cfg, err := config.Load("test")
	if err != nil {
		t.Fatal(err)
	}
	web := fstest.MapFS{"index.html": {Data: []byte(`<div id="root"></div>`)}}
	app, err := bootstrap.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)),
		bootstrap.Options{Web: web, Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func get(t *testing.T, h http.Handler, path string, want int) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	if rec.Code != want {
		t.Fatalf("GET %s: %d, want %d: %s", path, rec.Code, want, rec.Body.String())
	}
	var m map[string]any
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
	return m
}

func TestLiveSources(t *testing.T) {
	up := upstream(t)
	app := newApp(t, map[string]string{"AURORA_SWPC_URL": up.URL, "AURORA_WEATHER_URL": up.URL, "AURORA_METNO_URL": up.URL})
	h := app.Handler

	get(t, h, "/readyz", 503)
	ctx := context.Background()
	app.Collector.RefreshSpaceWeather(ctx)
	app.Collector.RefreshWeather(ctx)
	get(t, h, "/readyz", 200)
	get(t, h, "/healthz", 200)

	info := get(t, h, "/api/v1/info", 200)
	st := info["status"].(map[string]any)
	if len(st["errors"].(map[string]any)) != 0 {
		t.Fatalf("source errors: %v", st["errors"])
	}

	now := get(t, h, "/api/v1/now", 200)
	vals := now["values"].(map[string]any)
	for k, want := range map[string]float64{"bt": 2.29, "bz": -1.61, "speed": 385, "kp": 0, "dst": -16, "hpi_north": 26, "aurora_max": 30} {
		v, ok := vals[k].(map[string]any)
		if !ok || v["v"].(float64) != want {
			t.Errorf("%s = %v, want %v", k, vals[k], want)
		}
	}
	if vals["speed_ahead"].(map[string]any)["v"].(float64) != 330.5 {
		t.Errorf("speed_ahead %v", vals["speed_ahead"])
	}
	if best := now["best_location"].(map[string]any); best["score"].(float64) <= 0 || best["country"] != "NO" {
		t.Errorf("best location %v", now["best_location"])
	}

	// the longer products went into the history on the first fetch
	ser := get(t, h, "/api/v1/series?range=7d&points=50", 200)
	if kp := ser["series"].(map[string]any)["kp"].(map[string]any); len(kp["points"].([]any)) < 3 {
		t.Fatalf("kp backfill: %v", kp)
	}
	bt := ser["series"].(map[string]any)["bt"].(map[string]any)
	if n := len(bt["points"].([]any)); n < 2 {
		t.Fatalf("bt points %d", n)
	}
	if len(ser["forecast"].(map[string]any)["speed_ahead"].(map[string]any)["points"].([]any)) == 0 {
		t.Fatal("no forecast")
	}
	get(t, h, "/api/v1/series?range=1y", 400)
	get(t, h, "/api/v1/series?names=nope", 400)
	get(t, h, "/api/v1/series?points=1", 400)

	ov := get(t, h, "/api/v1/ovation?min=20", 200)
	if len(ov["cells"].([]any)) != 2 || ov["north_max"].(float64) != 30 {
		t.Fatalf("ovation %v", ov)
	}
	get(t, h, "/api/v1/ovation?min=0", 400)

	locs := get(t, h, "/api/v1/locations", 200)["locations"].([]any)
	first := locs[0].(map[string]any)
	if first["probability"].(float64) == 0 || first["weather"] == nil || first["visibility"] == nil {
		t.Fatalf("location %v", first)
	}
	cams := get(t, h, "/api/v1/webcams", 200)["webcams"].([]any)
	cam := cams[0].(map[string]any)
	if !strings.HasPrefix(cam["image"].(string), "/api/v1/images/cam/") || cam["url"] != nil {
		t.Fatalf("webcam %v (the camera's own url stays on the server)", cam)
	}
	get(t, h, "/api/v1/images/cam/does-not-exist", 404)
	get(t, h, "/api/v1/nope", 404)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{`aurora_value{series="bt"} 2.29`, `aurora_ovation_max_percent{hemisphere="north"} 30`, `aurora_location_score{location="tromso"`} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics lack %s", want)
		}
	}

	// the UI is served for client-side routes, with security headers
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/history", nil))
	if !strings.Contains(rec.Body.String(), `id="root"`) || rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("spa or headers missing")
	}
}

func TestBrokenUpstream(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "maintenance", 503)
	}))
	defer down.Close()
	app := newApp(t, map[string]string{"AURORA_SWPC_URL": down.URL, "AURORA_WEATHER_URL": down.URL, "AURORA_METNO_URL": down.URL})
	app.Collector.RefreshSpaceWeather(context.Background())
	app.Collector.RefreshWeather(context.Background())
	info := get(t, app.Handler, "/api/v1/info", 200)
	errs := info["status"].(map[string]any)["errors"].(map[string]any)
	if len(errs) < 8 {
		t.Fatalf("errors not reported: %v", errs)
	}
	get(t, app.Handler, "/api/v1/ovation", 503)
	// still answers, just without data
	get(t, app.Handler, "/api/v1/now", 200)
	get(t, app.Handler, "/api/v1/locations", 200)
}

func TestDemoMode(t *testing.T) {
	app := newApp(t, map[string]string{"AURORA_DEMO": "true"})
	app.Collector.RefreshSpaceWeather(context.Background())
	app.Collector.RefreshWeather(context.Background())
	ser := get(t, app.Handler, "/api/v1/series?range=7d", 200)
	if n := len(ser["series"].(map[string]any)["bz"].(map[string]any)["points"].([]any)); n < 400 {
		t.Fatalf("demo bz points %d", n)
	}
	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/images/space/sun", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" {
		t.Fatalf("demo image %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !get(t, app.Handler, "/api/v1/info", 200)["status"].(map[string]any)["demo"].(bool) {
		t.Fatal("demo flag")
	}
}
