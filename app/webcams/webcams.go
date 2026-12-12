// Package webcams lists the public all-sky and sky cameras the dashboard shows.
package webcams

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/jwklijnsma/aurora-junkies/app/locations"
)

// Webcam is a public camera with a still image that is refreshed regularly.
type Webcam struct {
	locations.Place
	URL    string `json:"-"`      // fetched by the server only
	Source string `json:"source"` // page of the camera's owner, for credit
	AllSky bool   `json:"allsky"` // fish-eye all-sky camera
}

// Load reads a JSON list of webcams from file, or from def when file is empty.
func Load(file string, def []byte) ([]Webcam, error) {
	b := def
	if file != "" {
		var err error
		if b, err = os.ReadFile(file); err != nil {
			return nil, err
		}
	}
	var raw []struct {
		locations.Place
		URL    string `json:"url"`
		Source string `json:"source"`
		AllSky bool   `json:"allsky"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("webcams: %w", err)
	}
	places := make([]locations.Place, len(raw))
	for i, r := range raw {
		places[i] = r.Place
	}
	b2, _ := json.Marshal(places)
	places, err := locations.Load("", b2) // same checks: name, lat/lon, unique id
	if err != nil {
		return nil, fmt.Errorf("webcams: %w", err)
	}
	out := make([]Webcam, len(raw))
	for i, r := range raw {
		u, err := url.Parse(r.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("webcams: %q needs an http(s) image url", r.Name)
		}
		out[i] = Webcam{Place: places[i], URL: r.URL, Source: r.Source, AllSky: r.AllSky}
	}
	return out, nil
}
