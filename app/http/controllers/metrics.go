package controllers

import (
	"fmt"
	"net/http"
	"strings"
)

// Metrics serves the current values in the Prometheus text format, so the
// homelab Grafana can graph them and Alertmanager can wake you for a storm.
func (d *Deps) Metrics(w http.ResponseWriter, _ *http.Request) {
	var b strings.Builder
	b.WriteString("# HELP aurora_value Latest value of a space weather series (see the docs for units).\n")
	b.WriteString("# TYPE aurora_value gauge\n")
	for _, k := range Observed {
		if p, ok := d.Store.Latest(k); ok {
			fmt.Fprintf(&b, "aurora_value{series=%q} %g\n", k, p.V)
		}
	}
	b.WriteString("# HELP aurora_value_timestamp_seconds Time of the latest value of a series.\n")
	b.WriteString("# TYPE aurora_value_timestamp_seconds gauge\n")
	for _, k := range Observed {
		if p, ok := d.Store.Latest(k); ok {
			fmt.Fprintf(&b, "aurora_value_timestamp_seconds{series=%q} %d\n", k, p.T)
		}
	}
	if o := d.Collector.Ovation(); o != nil {
		b.WriteString("# HELP aurora_ovation_max_percent Highest OVATION aurora probability per hemisphere.\n")
		b.WriteString("# TYPE aurora_ovation_max_percent gauge\n")
		fmt.Fprintf(&b, "aurora_ovation_max_percent{hemisphere=\"north\"} %d\n", o.Max(true))
		fmt.Fprintf(&b, "aurora_ovation_max_percent{hemisphere=\"south\"} %d\n", o.Max(false))
	}
	b.WriteString("# HELP aurora_location_score Aurora viewing score per location, 0-100.\n")
	b.WriteString("# TYPE aurora_location_score gauge\n")
	b.WriteString("# HELP aurora_location_probability_percent OVATION probability over a location.\n")
	b.WriteString("# TYPE aurora_location_probability_percent gauge\n")
	for _, l := range d.Collector.Locations() {
		fmt.Fprintf(&b, "aurora_location_score{location=%q,country=%q} %g\n", l.ID, l.Country, l.Score)
		fmt.Fprintf(&b, "aurora_location_probability_percent{location=%q,country=%q} %d\n", l.ID, l.Country, l.Probability)
	}
	storm, _ := d.Collector.Storm()
	b.WriteString("# HELP aurora_storm_level Storm level: 0 quiet, 1 active, 2 storm watch, 3-7 G1-G5.\n")
	b.WriteString("# TYPE aurora_storm_level gauge\n")
	fmt.Fprintf(&b, "aurora_storm_level %d\n", storm.Level)
	b.WriteString("# HELP aurora_storm_score Storm score behind the level.\n")
	b.WriteString("# TYPE aurora_storm_score gauge\n")
	fmt.Fprintf(&b, "aurora_storm_score %d\n", storm.Score)
	st := d.Collector.Status()
	b.WriteString("# HELP aurora_source_errors Data sources that failed on the last refresh.\n")
	b.WriteString("# TYPE aurora_source_errors gauge\n")
	fmt.Fprintf(&b, "aurora_source_errors %d\n", len(st.Errors))
	if st.LastSpaceWeather != nil {
		b.WriteString("# HELP aurora_last_refresh_timestamp_seconds Time of the last successful space weather refresh.\n")
		b.WriteString("# TYPE aurora_last_refresh_timestamp_seconds gauge\n")
		fmt.Fprintf(&b, "aurora_last_refresh_timestamp_seconds %d\n", st.LastSpaceWeather.Unix())
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Write([]byte(b.String()))
}
