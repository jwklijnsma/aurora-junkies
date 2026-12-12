package locations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/config/defaults"
)

func TestDefaultsLoad(t *testing.T) {
	ps, err := Load("", defaults.Locations)
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) < 150 || ps[0].ID != "longyearbyen" {
		t.Fatalf("%d %+v", len(ps), ps[0])
	}
	cams, err := Load("", defaults.Webcams)
	if err != nil || len(cams) < 40 || cams[0].ID != "no-longyearbyen" {
		t.Fatalf("%v %+v", err, cams)
	}
}

func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"bad json":  `{`,
		"no name":   `[{"lat":1,"lon":2}]`,
		"bad lat":   `[{"name":"x","lat":100,"lon":2}]`,
		"duplicate": `[{"name":"A b","lat":1,"lon":2},{"name":"a-b","lat":1,"lon":2}]`,
	} {
		f := filepath.Join(dir, "l.json")
		os.WriteFile(f, []byte(body), 0o644)
		if _, err := Load(f, nil); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestRate(t *testing.T) {
	o := &sw.Ovation{}
	o.Set(70, 19, 40)
	p := Place{Name: "Tromsø", Lat: 69.65, Lon: 18.96}
	night := time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	c := Rate(p, o, &Weather{CloudCover: 25}, night)
	if c.Probability != 40 || c.Daylight != 0 || *c.Visibility != 75 || c.Score != 30 {
		t.Fatalf("%+v", c)
	}
	// no weather: rate on darkness and probability only
	if c := Rate(p, o, nil, night); c.Visibility != nil || c.Score != 40 {
		t.Fatalf("%+v", c)
	}
	// daytime in summer: nothing to see
	if c := Rate(p, o, nil, time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)); c.Score != 0 {
		t.Fatalf("%+v", c)
	}
}

func TestWeatherClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("latitude") != "69.650,52.960" {
			t.Errorf("query %s", r.URL.RawQuery)
		}
		http.ServeFile(w, r, "../../tests/fixtures/weather/v1/forecast.json")
	}))
	defer srv.Close()
	c := &WeatherClient{Base: srv.URL, Source: "openmeteo"}
	ws, err := c.Fetch(context.Background(), []Place{{Lat: 69.65, Lon: 18.96}, {Lat: 52.96, Lon: 5.92}})
	if err != nil {
		t.Fatal(err)
	}
	if ws[0].CloudCover != 20 || ws[1].Rain != 0.4 || ws[0].At == 0 {
		t.Fatalf("%+v %+v", ws[0], ws[1])
	}
}

func TestSlug(t *testing.T) {
	if s := Slug("Svolvær (Lofoten)"); s != "svolvaer-lofoten" {
		t.Fatal(s)
	}
}

func TestMetNoWithFallback(t *testing.T) {
	var metHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/weatherapi/locationforecast/2.0/compact":
			metHits.Add(1)
			if r.Header.Get("User-Agent") == "" {
				http.Error(w, "no UA", 403)
				return
			}
			if r.URL.Query().Get("lat") == "52.9600" { // this place fails at MET Norway
				http.Error(w, "boom", 500)
				return
			}
			w.Header().Set("Expires", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))
			http.ServeFile(w, r, "../../tests/fixtures/metno/compact.json")
		case "/v1/forecast":
			w.Write([]byte(`{"current":{"time":"2026-12-12T16:45","cloud_cover":90,"temperature_2m":5,"visibility":10000}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &WeatherClient{Base: srv.URL, MetBase: srv.URL, UserAgent: "test"}
	ps := []Place{{Lat: 69.65, Lon: 18.96}, {Lat: 52.96, Lon: 5.92}}
	ws, err := c.Fetch(context.Background(), ps)
	if err != nil {
		t.Fatal(err)
	}
	if ws[0].Source != "metno" || ws[1].Source != "openmeteo" || ws[1].Fog != 50 {
		t.Fatalf("%+v %+v", ws[0], ws[1])
	}
	// the MET Norway answer is reused until it expires
	hits := metHits.Load()
	c.Fetch(context.Background(), ps[:1])
	if metHits.Load() != hits {
		t.Fatal("cached answer not reused")
	}
}

func TestParseMetNo(t *testing.T) {
	b, _ := os.ReadFile("../../tests/fixtures/metno/compact.json")
	w, err := ParseMetNo(b, time.Date(2026, 12, 12, 16, 50, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if w.CloudCover != 12.5 || w.Temp != -7.2 || w.Rain != 0.2 || w.FeelsLike >= w.Temp {
		t.Fatalf("%+v", w)
	}
	if _, err := ParseMetNo([]byte(`{"properties":{"timeseries":[]}}`), time.Now()); err == nil {
		t.Fatal("empty accepted")
	}
}

func TestVisibilityWithFog(t *testing.T) {
	o := &sw.Ovation{}
	c := Rate(Place{Lat: 69.65, Lon: 18.96}, o, &Weather{CloudCover: 30, Fog: 50}, time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC))
	if *c.Visibility != 20 {
		t.Fatal(*c.Visibility)
	}
	if HazePercent(25000) != 0 || HazePercent(0) != 100 {
		t.Fatal("haze")
	}
}
