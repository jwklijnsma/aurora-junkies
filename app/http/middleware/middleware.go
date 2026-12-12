// Package middleware wraps every request: logging, panic recovery and
// security headers.
package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// Chain applies the middlewares; the first one runs first.
func Chain(h http.Handler, ms ...func(http.Handler) http.Handler) http.Handler {
	for i := len(ms) - 1; i >= 0; i-- {
		h = ms[i](h)
	}
	return h
}

type recorder struct {
	http.ResponseWriter
	code int
}

func (r *recorder) WriteHeader(c int) {
	r.code = c
	r.ResponseWriter.WriteHeader(c)
}

// Logger logs API requests (not static files, health checks or images).
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &recorder{ResponseWriter: w, code: 200}
			next.ServeHTTP(rec, r)
			p := r.URL.Path
			if len(p) >= 8 && p[:8] == "/api/v1/" && (len(p) < 15 || p[:15] != "/api/v1/images/") || rec.code >= 500 {
				log.Info("request", "method", r.Method, "path", p, "status", rec.code,
					"ms", time.Since(start).Milliseconds())
			}
		})
	}
}

// Recover turns a panic into a 500.
func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error("panic", "path", r.URL.Path, "err", v)
					http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders: the UI loads map tiles from OpenStreetMap and CARTO and
// everything else from itself.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https://*.basemaps.cartocdn.com https://*.tile.openstreetmap.org; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}
