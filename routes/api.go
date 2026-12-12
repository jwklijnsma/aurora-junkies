// Package routes maps URLs to controllers, like routes/api.php in Laravel.
package routes

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/jwklijnsma/aurora-junkies/app/http/controllers"
)

// Register adds every route to mux. web is the built UI (may be nil in tests).
func Register(mux *http.ServeMux, c *controllers.Deps, web fs.FS) {
	mux.HandleFunc("GET /healthz", c.Healthz)
	mux.HandleFunc("GET /readyz", c.Readyz)
	mux.HandleFunc("GET /metrics", c.Metrics)

	mux.HandleFunc("GET /api/v1/info", c.Info)
	mux.HandleFunc("GET /api/v1/now", c.Now)
	mux.HandleFunc("GET /api/v1/series", c.Series)
	mux.HandleFunc("GET /api/v1/ovation", c.Ovation)
	mux.HandleFunc("GET /api/v1/locations", c.Locations)
	mux.HandleFunc("GET /api/v1/webcams", c.Webcams)
	mux.HandleFunc("GET /api/v1/images/{kind}/{id}", c.Image)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	})

	if web != nil {
		mux.Handle("/", spa(web))
	}
}

// spa serves the built React app; unknown paths get index.html.
func spa(web fs.FS) http.Handler {
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" {
			if st, err := fs.Stat(web, p); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") { // file names carry a content hash
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, web, "index.html")
	})
}
