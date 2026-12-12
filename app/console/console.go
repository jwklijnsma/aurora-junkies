// Package console is the command line, in the spirit of Laravel's artisan:
//
//	aurora serve         start the web UI, API and data collector (default)
//	aurora fetch         fetch every source once and print what came back
//	aurora healthcheck   exit 0 when the local server answers (container health)
//	aurora version       print the version
package console

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/jwklijnsma/aurora-junkies/app/locations"
	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/bootstrap"
	"github.com/jwklijnsma/aurora-junkies/config"
	"github.com/jwklijnsma/aurora-junkies/config/defaults"
	"github.com/jwklijnsma/aurora-junkies/public"
)

const usage = `aurora - a self-hosted aurora dashboard

Usage:
  aurora [command]

Commands:
  serve         start the web UI, API and data collector (default)
  fetch         fetch every data source once and print a summary
  healthcheck   exit 0 when the server on AURORA_ADDR answers /healthz
  version       print the version
  help          show this help

Settings come from AURORA_* environment variables; see the docs.
`

// Run executes one command and returns the exit code.
func Run(args []string, version string, stdout, stderr io.Writer) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "aurora-junkies", version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	case "serve", "fetch", "healthcheck":
	default:
		fmt.Fprintf(stderr, "aurora: unknown command %q\n\n%s", cmd, usage)
		return 2
	}
	cfg, err := config.Load(version)
	if err != nil {
		fmt.Fprintln(stderr, "aurora:", err)
		return 2
	}
	switch cmd {
	case "healthcheck":
		return healthcheck(cfg.Addr, stderr)
	case "fetch":
		return fetch(cfg, stdout, stderr)
	}
	log := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	app, err := bootstrap.New(cfg, log, bootstrap.Options{Web: public.FS()})
	if err != nil {
		fmt.Fprintln(stderr, "aurora:", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Serve(ctx); err != nil {
		fmt.Fprintln(stderr, "aurora:", err)
		return 1
	}
	return 0
}

func healthcheck(addr string, stderr io.Writer) int {
	host := addr
	if len(host) > 0 && host[0] == ':' {
		host = "127.0.0.1" + host
	}
	c := &http.Client{Timeout: 4 * time.Second}
	resp, err := c.Get("http://" + host + "/healthz")
	if err != nil {
		fmt.Fprintln(stderr, "aurora:", err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(stderr, "aurora: /healthz returned", resp.StatusCode)
		return 1
	}
	return 0
}

// fetch is a quick connectivity check for a new install.
func fetch(cfg *config.Config, stdout, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	r := (&sw.Client{Base: cfg.SWPCBase}).Fetch(ctx, false)
	names := make([]string, 0, len(r.Samples))
	for k := range r.Samples {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		p := r.Samples[k][len(r.Samples[k])-1]
		fmt.Fprintf(stdout, "%-14s %10.3f  at %s  (%d points)\n", k, p.V, time.Unix(p.T, 0).UTC().Format(time.RFC3339), len(r.Samples[k]))
	}
	if r.Ovation != nil {
		fmt.Fprintf(stdout, "%-14s %10d  %% max north, observed %s\n", "ovation", r.Ovation.Max(true), r.Ovation.Observed.Format(time.RFC3339))
	}
	locs, _ := locations.Load(cfg.LocationsFile, defaults.Locations)
	ua := "aurora-junkies/" + cfg.Version + " (+https://github.com/jwklijnsma/aurora-junkies)"
	ws, werr := (&locations.WeatherClient{Base: cfg.WeatherBase, MetBase: cfg.MetNoBase, Source: cfg.WeatherSource, UserAgent: ua}).Fetch(ctx, locs)
	ok := 0
	for _, w := range ws {
		if w != nil {
			ok++
		}
	}
	fmt.Fprintf(stdout, "%-14s %10d  of %d locations\n", "weather", ok, len(locs))
	failed := len(r.Errors)
	for k, v := range r.Errors {
		fmt.Fprintf(stderr, "FAILED %s: %s\n", k, v)
	}
	if werr != nil {
		fmt.Fprintf(stderr, "FAILED weather: %s\n", werr)
		failed++
	}
	if failed > 0 {
		return 1
	}
	return 0
}
