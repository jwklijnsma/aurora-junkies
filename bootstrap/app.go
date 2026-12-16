// Package bootstrap wires the app together: config, history store, data
// sources, collector, controllers and routes. main.go and the tests start here.
package bootstrap

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"github.com/jwklijnsma/aurora-junkies/app/collector"
	"github.com/jwklijnsma/aurora-junkies/app/history"
	"github.com/jwklijnsma/aurora-junkies/app/http/controllers"
	"github.com/jwklijnsma/aurora-junkies/app/http/middleware"
	"github.com/jwklijnsma/aurora-junkies/app/imagecache"
	"github.com/jwklijnsma/aurora-junkies/app/locations"
	sw "github.com/jwklijnsma/aurora-junkies/app/spaceweather"
	"github.com/jwklijnsma/aurora-junkies/app/stormwatch"
	"github.com/jwklijnsma/aurora-junkies/app/webcams"
	"github.com/jwklijnsma/aurora-junkies/config"
	"github.com/jwklijnsma/aurora-junkies/config/defaults"
	"github.com/jwklijnsma/aurora-junkies/routes"
)

// App is a configured instance.
type App struct {
	Config    *config.Config
	Log       *slog.Logger
	Store     *history.Store
	Collector *collector.Collector
	Handler   http.Handler
}

// Options let tests swap parts.
type Options struct {
	Web fs.FS            // built UI; nil = API only
	Now func() time.Time // fixed clock in tests
}

// New builds the app; Serve starts it.
func New(cfg *config.Config, log *slog.Logger, o Options) (*App, error) {
	locs, err := locations.Load(cfg.LocationsFile, defaults.Locations)
	if err != nil {
		return nil, err
	}
	cams, err := webcams.Load(cfg.WebcamsFile, defaults.Webcams)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cfg.DataDir)
	if cfg.Demo {
		dir = "" // demo data never touches the real history
	}
	store, err := history.Open(dir, cfg.KeepDays)
	if err != nil {
		return nil, err
	}
	if o.Now != nil {
		store.SetClock(o.Now)
	}
	ua := "aurora-junkies/" + cfg.Version + " (+https://github.com/jwklijnsma/aurora-junkies)"
	images := imagecache.New(2 * time.Minute)
	images.UserAgent = ua
	var alerts *stormwatch.Telegram
	if cfg.TelegramToken != "" {
		alerts = &stormwatch.Telegram{Token: cfg.TelegramToken, Chat: cfg.TelegramChat}
	}
	col := collector.New(collector.Options{
		Alerts:    alerts,
		SW:        &sw.Client{Base: cfg.SWPCBase, UserAgent: ua},
		Weather:   &locations.WeatherClient{Base: cfg.WeatherBase, MetBase: cfg.MetNoBase, Source: cfg.WeatherSource, UserAgent: ua},
		Store:     store,
		Images:    images,
		Locations: locs,
		Webcams:   cams,
		Refresh:   cfg.Refresh,
		WeatherEv: cfg.WeatherRefresh,
		Demo:      cfg.Demo,
		Offline:   cfg.Offline,
		Log:       log,
		Now:       o.Now,
	})
	deps := &controllers.Deps{Config: cfg, Store: store, Collector: col, Images: images, Clock: o.Now}
	mux := http.NewServeMux()
	routes.Register(mux, deps, o.Web)
	return &App{
		Config: cfg, Log: log, Store: store, Collector: col,
		Handler: middleware.Chain(mux, middleware.Recover(log), middleware.Logger(log), middleware.SecurityHeaders),
	}, nil
}

// Serve runs the collector and the HTTP server until ctx ends.
func (a *App) Serve(ctx context.Context) error {
	srv := &http.Server{
		Addr:              a.Config.Addr,
		Handler:           a.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go a.Collector.Run(cctx)

	errc := make(chan error, 1)
	go func() {
		a.Log.Info("aurora-junkies listening", "addr", a.Config.Addr, "version", a.Config.Version,
			"demo", a.Config.Demo, "refresh", a.Config.Refresh.String())
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	a.Log.Info("shutting down")
	sctx, scancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer scancel()
	_ = srv.Shutdown(sctx)
	if err := a.Store.Save(); err != nil {
		a.Log.Warn("saving history failed", "err", err)
	}
	return nil
}
