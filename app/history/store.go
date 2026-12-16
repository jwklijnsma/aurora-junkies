// Package history keeps the measured series on disk, so the History page can show
// more than the day or week NOAA publishes. Recent data stays at full resolution
// (1 minute); older data is folded into 10-minute averages.
package history

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
)

const (
	fineFor    = 3 * 24 * time.Hour // full resolution this far back
	coarseStep = 600                // seconds per bucket for older data
	fileName   = "history.json.gz"
)

// Store is safe for concurrent use.
type Store struct {
	mu     sync.RWMutex
	dir    string
	keep   time.Duration
	series map[string][]sw.Point // sorted by time, unique timestamps
	now    func() time.Time
}

// Open loads the history file from dir (if there is one).
func Open(dir string, keepDays int) (*Store, error) {
	s := &Store{dir: dir, keep: time.Duration(keepDays) * 24 * time.Hour, series: map[string][]sw.Point{}, now: time.Now}
	if dir == "" {
		return s, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(dir, fileName))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return s, nil // a broken file is not fatal: start over, NOAA refills what it has
	}
	var disk map[string][][2]float64
	if err := json.NewDecoder(zr).Decode(&disk); err != nil {
		return s, nil
	}
	for k, pts := range disk {
		out := make([]sw.Point, 0, len(pts))
		for _, p := range pts {
			out = append(out, sw.Point{T: int64(p[0]), V: p[1]})
		}
		s.series[k] = out
	}
	return s, nil
}

// SetClock replaces the clock used for retention and compaction (tests pin it).
func (s *Store) SetClock(now func() time.Time) {
	s.mu.Lock()
	s.now = now
	s.mu.Unlock()
}

// Add merges new samples. A sample for a timestamp that is already there
// replaces it (NOAA revises recent values).
func (s *Store) Add(in sw.Samples) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, pts := range in {
		if len(pts) == 0 {
			continue
		}
		m := make(map[int64]float64, len(s.series[k])+len(pts))
		for _, p := range s.series[k] {
			m[p.T] = p.V
		}
		for _, p := range pts {
			m[p.T] = p.V
		}
		out := make([]sw.Point, 0, len(m))
		for t, v := range m {
			out = append(out, sw.Point{T: t, V: v})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].T < out[j].T })
		s.series[k] = out
	}
	s.compactLocked()
}

// compactLocked drops data older than keep and folds data older than fineFor
// into coarse buckets.
func (s *Store) compactLocked() {
	now := s.now()
	oldest := now.Add(-s.keep).Unix()
	fineFrom := now.Add(-fineFor).Unix()
	for k, pts := range s.series {
		var out []sw.Point
		var bucket int64 = -1
		var sum float64
		var n int
		flush := func() {
			if n > 0 {
				out = append(out, sw.Point{T: bucket, V: round(sum / float64(n))})
			}
			sum, n = 0, 0
		}
		for _, p := range pts {
			if p.T < oldest {
				continue
			}
			if p.T >= fineFrom {
				flush()
				bucket = -1
				out = append(out, p)
				continue
			}
			b := p.T - p.T%coarseStep
			if b != bucket {
				flush()
				bucket = b
			}
			sum += p.V
			n++
		}
		flush()
		if len(out) == 0 {
			delete(s.series, k)
			continue
		}
		s.series[k] = out
	}
}

// Save writes the history atomically.
func (s *Store) Save() error {
	if s.dir == "" {
		return nil
	}
	s.mu.RLock()
	disk := make(map[string][][2]float64, len(s.series))
	for k, pts := range s.series {
		a := make([][2]float64, len(pts))
		for i, p := range pts {
			a[i] = [2]float64{float64(p.T), p.V}
		}
		disk[k] = a
	}
	s.mu.RUnlock()
	tmp, err := os.CreateTemp(s.dir, fileName+".*")
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(tmp)
	err = json.NewEncoder(zw).Encode(disk)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(s.dir, fileName))
}

// Latest returns the newest point of a series.
func (s *Store) Latest(name string) (sw.Point, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pts := s.series[name]
	if len(pts) == 0 {
		return sw.Point{}, false
	}
	return pts[len(pts)-1], true
}

// At returns the newest point of a series at or before t, if it is at most
// maxAge older than t.
func (s *Store) At(name string, t time.Time, maxAge time.Duration) (sw.Point, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pts := s.series[name]
	i := sort.Search(len(pts), func(i int) bool { return pts[i].T > t.Unix() }) - 1
	if i < 0 || t.Unix()-pts[i].T > int64(maxAge.Seconds()) {
		return sw.Point{}, false
	}
	return pts[i], true
}

// Oldest returns the time of the first point of any series.
func (s *Store) Oldest() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var min int64 = math.MaxInt64
	for _, pts := range s.series {
		if len(pts) > 0 && pts[0].T < min {
			min = pts[0].T
		}
	}
	if min == math.MaxInt64 {
		return time.Time{}
	}
	return time.Unix(min, 0).UTC()
}

// Stats summarise a series over a window.
type Stats struct {
	Min   float64 `json:"min"`
	Avg   float64 `json:"avg"`
	Max   float64 `json:"max"`
	Last  float64 `json:"last"`
	Count int     `json:"count"`
}

// Range returns the points between from and to, averaged into at most max
// buckets, with min/avg/max over the raw points.
func (s *Store) Range(name string, from, to time.Time, max int) ([]sw.Point, Stats) {
	s.mu.RLock()
	pts := s.series[name]
	lo := sort.Search(len(pts), func(i int) bool { return pts[i].T >= from.Unix() })
	hi := sort.Search(len(pts), func(i int) bool { return pts[i].T > to.Unix() })
	win := append([]sw.Point(nil), pts[lo:hi]...)
	s.mu.RUnlock()
	return Downsample(win, from, to, max), Summarise(win)
}

// Summarise computes min/avg/max/last.
func Summarise(pts []sw.Point) Stats {
	if len(pts) == 0 {
		return Stats{}
	}
	st := Stats{Min: math.Inf(1), Max: math.Inf(-1), Count: len(pts)}
	var sum float64
	for _, p := range pts {
		st.Min = math.Min(st.Min, p.V)
		st.Max = math.Max(st.Max, p.V)
		sum += p.V
	}
	st.Avg = round(sum / float64(len(pts)))
	st.Last = pts[len(pts)-1].V
	return st
}

// Downsample averages pts into at most max equal time buckets.
func Downsample(pts []sw.Point, from, to time.Time, max int) []sw.Point {
	if max <= 0 || len(pts) <= max {
		return pts
	}
	span := to.Unix() - from.Unix()
	step := span / int64(max)
	if step < 1 {
		step = 1
	}
	out := make([]sw.Point, 0, max)
	var bucket int64 = -1
	var sum, tsum float64
	var n int
	flush := func() {
		if n > 0 {
			out = append(out, sw.Point{T: int64(tsum / float64(n)), V: round(sum / float64(n))})
		}
		sum, tsum, n = 0, 0, 0
	}
	for _, p := range pts {
		b := (p.T - from.Unix()) / step
		if b >= int64(max) {
			b = int64(max) - 1 // the point exactly at `to`
		}
		if b != bucket {
			flush()
			bucket = b
		}
		sum += p.V
		tsum += float64(p.T)
		n++
	}
	flush()
	return out
}

func round(v float64) float64 { return math.Round(v*1000) / 1000 }
