package locations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	if len(ps) < 20 || ps[0].ID != "tromso" {
		t.Fatalf("%d %+v", len(ps), ps[0])
	}
	cams, err := Load("", defaults.Webcams)
	if err != nil || len(cams) == 0 || cams[0].ID != "kiruna-irf" {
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
	c := &WeatherClient{Base: srv.URL}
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
