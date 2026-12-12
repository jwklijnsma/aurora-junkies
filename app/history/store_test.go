package history

import (
	"testing"
	"time"

	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
)

func TestAddCompactSave(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	s, err := Open(dir, 30)
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }
	in := sw.Samples{}
	for m := 0; m < 10*24*60; m++ { // 10 days of minutes
		in.Add("bt", now.Add(-time.Duration(m)*time.Minute), 5)
	}
	in.Add("bt", now.Add(-40*24*time.Hour), 1) // beyond keep
	s.Add(in)
	pts := s.series["bt"]
	fine := 3*24*60 + 1
	coarse := 7 * 24 * 6
	if len(pts) < fine+coarse-2 || len(pts) > fine+coarse+2 {
		t.Fatalf("points: %d, want about %d", len(pts), fine+coarse)
	}
	if s.Oldest().Before(now.Add(-31 * 24 * time.Hour)) {
		t.Fatal("old point kept")
	}
	// a revised value replaces the old one
	s.Add(sw.Samples{"bt": {{T: now.Unix(), V: 9}}})
	if p, _ := s.Latest("bt"); p.V != 9 {
		t.Fatal(p)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(dir, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.series["bt"]) != len(s.series["bt"]) {
		t.Fatal("reload lost points")
	}
	got, st := s2.Range("bt", now.Add(-24*time.Hour), now, 100)
	if len(got) > 100 || st.Max != 9 || st.Min != 5 || st.Last != 9 {
		t.Fatalf("%d %+v", len(got), st)
	}
}

func TestDownsample(t *testing.T) {
	from := time.Unix(0, 0)
	var pts []sw.Point
	for i := int64(0); i < 1000; i++ {
		pts = append(pts, sw.Point{T: i, V: float64(i % 2)})
	}
	out := Downsample(pts, from, from.Add(1000*time.Second), 10)
	if len(out) != 10 || out[0].V != 0.5 {
		t.Fatalf("%+v", out)
	}
	if len(Downsample(pts[:5], from, from.Add(5*time.Second), 10)) != 5 {
		t.Fatal("short series changed")
	}
}

func TestBrokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(dir+"/"+fileName, "not gzip"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, 30); err != nil {
		t.Fatal("broken history should start over, got", err)
	}
}
