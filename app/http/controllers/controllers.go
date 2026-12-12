// Package controllers holds the HTTP handlers, like app/Http/Controllers in Laravel.
package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jwklijnsma/aurora-junkies/app/collector"
	"github.com/jwklijnsma/aurora-junkies/app/history"
	"github.com/jwklijnsma/aurora-junkies/app/imagecache"
	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/config"
)

// Deps are what the controllers need.
type Deps struct {
	Config    *config.Config
	Store     *history.Store
	Collector *collector.Collector
	Images    *imagecache.Cache
	Clock     func() time.Time
}

// Observed are the measured series, in dashboard order.
var Observed = []string{sw.Bt, sw.Bz, sw.Speed, sw.Density, sw.DynPressure, sw.XRay,
	sw.HPINorth, sw.HPISouth, sw.Dst, sw.Kp, sw.AuroraMax}

// Ahead are the forecast series.
var Ahead = []string{sw.SpeedAhead, sw.DensityAhead}

// Ranges the History page offers.
var Ranges = map[string]time.Duration{
	"6h": 6 * time.Hour, "24h": 24 * time.Hour, "3d": 72 * time.Hour, "7d": 7 * 24 * time.Hour,
	"14d": 14 * 24 * time.Hour, "30d": 30 * 24 * time.Hour, "60d": 60 * 24 * time.Hour,
	"90d": 90 * 24 * time.Hour, "0": 0, "1d": 24 * time.Hour,
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (d *Deps) now() time.Time {
	if d.Clock != nil {
		return d.Clock()
	}
	return time.Now()
}

// Healthz: the process is up.
func (d *Deps) Healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz: data has been loaded.
func (d *Deps) Readyz(w http.ResponseWriter, _ *http.Request) {
	if !d.Collector.Ready() {
		fail(w, http.StatusServiceUnavailable, "no data yet")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// Info: version, settings the UI needs, data status.
func (d *Deps) Info(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":     "aurora-junkies",
		"version":  d.Config.Version,
		"refresh":  d.Config.Refresh.Seconds(),
		"status":   d.Collector.Status(),
		"series":   Observed,
		"forecast": Ahead,
		"images":   collector.SpaceImages,
	})
}

type pt struct {
	T int64   `json:"t"`
	V float64 `json:"v"`
}

// Now returns the latest value of every series.
func (d *Deps) Now(w http.ResponseWriter, _ *http.Request) {
	now := d.now()
	values := map[string]*pt{}
	for _, k := range Observed {
		if p, ok := d.Store.Latest(k); ok {
			values[k] = &pt{p.T, p.V}
		}
	}
	for _, k := range Ahead {
		if p, ok := d.Collector.ForecastAt(k, now); ok {
			values[k] = &pt{p.T, p.V}
		}
	}
	resp := map[string]any{"time": now.UTC(), "values": values}
	if o := d.Collector.Ovation(); o != nil {
		resp["ovation"] = map[string]any{"observed": o.Observed, "forecast": o.Forecast,
			"north_max": o.Max(true), "south_max": o.Max(false)}
	}
	if ls := d.Collector.Locations(); len(ls) > 0 {
		resp["best_location"] = ls[0]
	}
	st, alert := d.Collector.Storm()
	resp["storm"] = map[string]any{"level": st.Level, "name": st.Name, "score": st.Score, "since": st.Since, "last_alert": alert}
	writeJSON(w, http.StatusOK, resp)
}

func duration(q string, def string) (time.Duration, string, error) {
	if q == "" {
		q = def
	}
	dur, ok := Ranges[q]
	if !ok {
		keys := make([]string, 0, len(Ranges))
		for k := range Ranges {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return 0, q, fmt.Errorf("unknown range %q (one of %s)", q, strings.Join(keys, ", "))
	}
	return dur, q, nil
}

// Series returns observed series over ?range= (default 3d) and the forecast
// ?ahead= (default 3d), at most ?points= points per series (default 500).
func (d *Deps) Series(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, rng, err := duration(q.Get("range"), "3d")
	if err != nil || back == 0 {
		fail(w, http.StatusBadRequest, "range: "+errString(err, "must be more than 0"))
		return
	}
	ahead, _, err := duration(q.Get("ahead"), "3d")
	if err != nil {
		fail(w, http.StatusBadRequest, "ahead: "+err.Error())
		return
	}
	points := 500
	if v := q.Get("points"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 10 || n > 5000 {
			fail(w, http.StatusBadRequest, "points: a number from 10 to 5000")
			return
		}
		points = n
	}
	names := Observed
	if v := q.Get("names"); v != "" {
		names = nil
		for _, n := range strings.Split(v, ",") {
			if !contains(Observed, n) {
				fail(w, http.StatusBadRequest, "unknown series "+n)
				return
			}
			names = append(names, n)
		}
	}
	now := d.now()
	from := now.Add(-back)
	series := map[string]any{}
	for _, n := range names {
		pts, st := d.Store.Range(n, from, now, points)
		series[n] = map[string]any{"points": pairs(pts), "stats": st}
	}
	forecast := map[string]any{}
	if ahead > 0 {
		for _, n := range Ahead {
			pts := d.Collector.Forecast(n, now.Add(-back), now.Add(ahead))
			forecast[n] = map[string]any{"points": pairs(history.Downsample(pts, now.Add(-back), now.Add(ahead), points))}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"range": rng, "from": from.Unix(), "now": now.Unix(), "to": now.Add(ahead).Unix(),
		"series": series, "forecast": forecast,
	})
}

func errString(err error, def string) string {
	if err != nil {
		return err.Error()
	}
	return def
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func pairs(pts []sw.Point) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{float64(p.T), p.V}
	}
	return out
}

// Ovation returns the aurora grid cells at or above ?min= (default 1 %).
func (d *Deps) Ovation(w http.ResponseWriter, r *http.Request) {
	min := 1
	if v := r.URL.Query().Get("min"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			fail(w, http.StatusBadRequest, "min: a number from 1 to 100")
			return
		}
		min = n
	}
	o := d.Collector.Ovation()
	if o == nil {
		fail(w, http.StatusServiceUnavailable, "no OVATION data yet")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"observed": o.Observed, "forecast": o.Forecast, "north_max": o.Max(true), "south_max": o.Max(false),
		"cells": o.Cells(min),
	})
}

// Locations returns every location, best first.
func (d *Deps) Locations(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"locations": d.Collector.Locations()})
}

// Webcams returns every webcam, best first.
func (d *Deps) Webcams(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"webcams": d.Collector.Webcams()})
}

// Image serves a cached webcam or space image.
func (d *Deps) Image(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("kind") + "/" + r.PathValue("id")
	img, err := d.Images.Get(r.Context(), id)
	if errors.Is(err, imagecache.ErrUnknown) {
		fail(w, http.StatusNotFound, "unknown image")
		return
	}
	if err != nil || len(img.Data) == 0 {
		fail(w, http.StatusBadGateway, "image not available: "+errString(err, img.Err))
		return
	}
	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("Last-Modified", img.Fetched.UTC().Format(http.TimeFormat))
	if img.Err != "" {
		w.Header().Set("X-Image-Stale", "true")
	}
	w.Write(img.Data)
}
