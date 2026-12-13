package imagecache

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// smallest valid PNG header bytes are enough for content sniffing
var png = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")

func TestCache(t *testing.T) {
	var hits atomic.Int32
	fail := atomic.Bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case r.URL.Path == "/html":
			w.Write([]byte("<html>nope</html>"))
		case fail.Load():
			http.Error(w, "down", 503)
		default:
			w.Write(png)
		}
	}))
	defer srv.Close()

	c := New(time.Hour)
	c.Register("cam", Source{URL: srv.URL + "/cam.png"})
	c.Register("html", Source{URL: srv.URL + "/html"})
	ctx := context.Background()

	img, err := c.Get(ctx, "cam")
	if err != nil || img.ContentType != "image/png" {
		t.Fatalf("%v %q", err, img.ContentType)
	}
	c.Get(ctx, "cam")
	if hits.Load() != 1 {
		t.Fatalf("cached copy not used: %d fetches", hits.Load())
	}
	if c.Broken("html") {
		t.Fatal("broken before the first fetch")
	}
	if _, err := c.Get(ctx, "html"); err == nil {
		t.Fatal("html accepted as an image")
	}
	if !c.Broken("html") || c.Broken("cam") {
		t.Fatal("broken flags")
	}
	if _, err := c.Get(ctx, "nope"); !errors.Is(err, ErrUnknown) {
		t.Fatal(err)
	}

	// a failed refresh keeps the last good copy
	c.TTL = 0
	fail.Store(true)
	img, err = c.Get(ctx, "cam")
	if err != nil || len(img.Data) == 0 || img.Err == "" {
		t.Fatalf("%v %+v", err, img.Err)
	}
	if c.Broken("cam") {
		t.Fatal("a stale copy is not broken")
	}
}

func TestResolveAndFake(t *testing.T) {
	c := New(time.Hour)
	c.Register("x", Source{Resolve: func(context.Context) (string, error) { return "", errors.New("no frames") }})
	if _, err := c.Get(context.Background(), "x"); err == nil {
		t.Fatal("resolve error lost")
	}
	c.Fake = func(id string) Image { return Placeholder(id, 140) }
	img, err := c.Get(context.Background(), "x")
	if err != nil || img.ContentType != "image/svg+xml" {
		t.Fatal(err, img.ContentType)
	}
}
