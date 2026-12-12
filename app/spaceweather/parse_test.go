package spaceweather

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const fixtures = "../../tests/fixtures/swpc"

func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, p))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func last(s Samples, k string) Point {
	v := s[k]
	if len(v) == 0 {
		return Point{T: -1, V: math.NaN()}
	}
	return v[len(v)-1]
}

func TestRTSW(t *testing.T) {
	m, err := ParseRTSWMag(read(t, PathRTSWMag))
	if err != nil {
		t.Fatal(err)
	}
	if len(m[Bt]) != 2 || last(m, Bt).V != 2.29 || last(m, Bz).V != -1.61 {
		t.Fatalf("mag: %+v", m)
	}
	w, err := ParseRTSWWind(read(t, PathRTSWWind))
	if err != nil {
		t.Fatal(err)
	}
	if len(w[Speed]) != 2 || last(w, Speed).V != 385 || last(w, Density).V != 0.85 {
		t.Fatalf("wind: %+v", w)
	}
	if p := last(w, DynPressure).V; math.Abs(p-0.2107) > 0.001 {
		t.Fatalf("pressure %v", p)
	}
}

func TestProducts(t *testing.T) {
	m, err := ParseProductMag(read(t, PathMag7d))
	if err != nil {
		t.Fatal(err)
	}
	if len(m[Bt]) != 2 || len(m[Bz]) != 1 || m[Bz][0].V != -3.1 {
		t.Fatalf("%+v", m)
	}
	p, err := ParseProductPlasma(read(t, PathPlasma7d))
	if err != nil {
		t.Fatal(err)
	}
	if len(p[Speed]) != 2 || len(p[Density]) != 1 || len(p[DynPressure]) != 1 {
		t.Fatalf("%+v", p)
	}
	want := time.Date(2026, 12, 5, 17, 0, 0, 0, time.UTC).Unix()
	if p[Speed][0].T != want {
		t.Fatalf("time %d", p[Speed][0].T)
	}
}

func TestIndices(t *testing.T) {
	k, err := ParseKp1m(read(t, PathKp1m))
	if err != nil || len(k[Kp]) != 2 || k[Kp][0].V != 0.33 {
		t.Fatalf("kp %v %+v", err, k)
	}
	x, err := ParseXRay(read(t, PathXRay1d))
	if err != nil || len(x[XRay]) != 2 || last(x, XRay).V != -6 {
		t.Fatalf("xray %v %+v", err, x)
	}
	d, err := ParseDst(read(t, PathDst))
	if err != nil || last(d, Dst).V != -16 {
		t.Fatalf("dst %v %+v", err, d)
	}
	h, err := ParseHemiPower(read(t, PathHemiPower))
	if err != nil || last(h, HPINorth).V != 26 || last(h, HPISouth).V != 22 {
		t.Fatalf("hpi %v %+v", err, h)
	}
	e, err := ParseEnlil(read(t, PathEnlil))
	if err != nil || len(e[SpeedAhead]) != 3 || e[SpeedAhead][0].V != 401 {
		t.Fatalf("enlil sorted ascending: %v %+v", err, e)
	}
}

func TestOvation(t *testing.T) {
	o, err := ParseOvation(read(t, PathOvation))
	if err != nil {
		t.Fatal(err)
	}
	if o.At(69, 19) != 30 || o.At(69.3, 18.2) != 25 || o.At(52, 5) != 0 {
		t.Fatalf("at: %d %d %d", o.At(69, 19), o.At(69.3, 18.2), o.At(52, 5))
	}
	if o.At(68, -10) != 12 { // negative longitudes wrap to 350
		t.Fatal(o.At(68, -10))
	}
	if o.Max(true) != 30 || o.Max(false) != 5 {
		t.Fatal(o.Max(true), o.Max(false))
	}
	if len(o.Cells(20)) != 2 {
		t.Fatal(len(o.Cells(20)))
	}
	if !o.Observed.Equal(time.Date(2026, 12, 12, 16, 48, 0, 0, time.UTC)) {
		t.Fatal(o.Observed)
	}
}

func TestBadInput(t *testing.T) {
	for name, f := range map[string]func([]byte) (Samples, error){
		"mag": ParseRTSWMag, "wind": ParseRTSWWind, "kp": ParseKp1m, "xray": ParseXRay, "enlil": ParseEnlil,
	} {
		if _, err := f([]byte("<html>")); err == nil {
			t.Errorf("%s accepted html", name)
		}
	}
	if _, err := ParseOvation([]byte(`{"coordinates":[]}`)); err == nil {
		t.Error("empty ovation accepted")
	}
}

func TestClientFetch(t *testing.T) {
	srv := httptest.NewServer(http.FileServer(http.Dir(fixtures)))
	defer srv.Close()
	c := &Client{Base: srv.URL}
	r := c.Fetch(context.Background(), true)
	if len(r.Errors) != 0 {
		t.Fatalf("errors: %v", r.Errors)
	}
	for _, k := range []string{Bt, Bz, Speed, Density, DynPressure, Kp, XRay, Dst, HPINorth, HPISouth} {
		if len(r.Samples[k]) == 0 {
			t.Errorf("no %s", k)
		}
	}
	if len(r.Forecast[SpeedAhead]) == 0 || r.Ovation == nil {
		t.Fatal("forecast or ovation missing")
	}
	// one product missing does not hide the rest
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == PathKp1m {
			http.Error(w, "gone", 500)
			return
		}
		http.FileServer(http.Dir(fixtures)).ServeHTTP(w, req)
	}))
	defer srv2.Close()
	r = (&Client{Base: srv2.URL}).Fetch(context.Background(), false)
	if _, ok := r.Errors[PathKp1m]; !ok || len(r.Samples[Bt]) == 0 {
		t.Fatalf("%v", r.Errors)
	}
}

func TestDemo(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	r := Demo(now)
	if len(r.Samples[Bt]) < 7*24*60 || r.Ovation.Max(true) < 20 || len(r.Forecast[SpeedAhead]) == 0 {
		t.Fatalf("demo too thin: %d %d", len(r.Samples[Bt]), r.Ovation.Max(true))
	}
}
