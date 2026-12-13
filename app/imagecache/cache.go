// Package imagecache fetches remote images (webcams, the sun, the coronagraph,
// the ENLIL model) on the server and keeps the latest copy. Browsers load them
// from this app: no hotlinking, no mixed content, one fetch per interval no
// matter how many people watch.
package imagecache

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const maxBytes = 12 << 20

// Source says where an image comes from. URL may be resolved at fetch time
// (ENLIL frames have changing names).
type Source struct {
	URL     string
	Resolve func(ctx context.Context) (string, error)
}

// Image is a cached copy.
type Image struct {
	Data        []byte
	ContentType string
	Fetched     time.Time
	Err         string
}

type entry struct {
	mu  sync.Mutex
	img Image
}

// Cache is safe for concurrent use.
type Cache struct {
	TTL       time.Duration
	HTTP      *http.Client
	UserAgent string
	Fake      func(id string) Image // demo mode: no network

	mu      sync.Mutex
	sources map[string]Source
	entries map[string]*entry
}

// New makes a cache that refetches an image when it is older than ttl.
func New(ttl time.Duration) *Cache {
	return &Cache{TTL: ttl, sources: map[string]Source{}, entries: map[string]*entry{}}
}

// Register adds (or replaces) an image source.
func (c *Cache) Register(id string, s Source) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sources[id] = s
	if _, ok := c.entries[id]; !ok {
		c.entries[id] = &entry{}
	}
}

// Broken reports whether the last fetch of an image failed and no copy is
// cached. An image that was never fetched is not broken.
func (c *Cache) Broken(id string) bool {
	if c.Fake != nil {
		return false
	}
	c.mu.Lock()
	e, ok := c.entries[id]
	c.mu.Unlock()
	if !ok {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.img.Err != "" && len(e.img.Data) == 0
}

// ErrUnknown is returned for an id that was never registered.
var ErrUnknown = errors.New("unknown image")

// Get returns the image, fetching it when the copy is stale. When a refresh
// fails, the last good copy is returned with Err set.
func (c *Cache) Get(ctx context.Context, id string) (Image, error) {
	c.mu.Lock()
	src, ok := c.sources[id]
	e := c.entries[id]
	c.mu.Unlock()
	if !ok {
		return Image{}, ErrUnknown
	}
	if c.Fake != nil {
		return c.Fake(id), nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.img.Fetched.IsZero() && time.Since(e.img.Fetched) < c.TTL {
		return e.img, nil
	}
	data, ctype, err := c.fetch(ctx, src)
	if err != nil {
		e.img.Err = err.Error()
		e.img.Fetched = time.Now() // retry after the TTL, not on every request
		if len(e.img.Data) == 0 {
			return e.img, err
		}
		return e.img, nil
	}
	e.img = Image{Data: data, ContentType: ctype, Fetched: time.Now()}
	return e.img, nil
}

func (c *Cache) fetch(ctx context.Context, src Source) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	u := src.URL
	if src.Resolve != nil {
		var err error
		if u, err = src.Resolve(ctx); err != nil {
			return nil, "", err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxBytes {
		return nil, "", fmt.Errorf("image larger than %d MB", maxBytes>>20)
	}
	ctype := http.DetectContentType(data)
	if !strings.HasPrefix(ctype, "image/") {
		return nil, "", fmt.Errorf("not an image (%s)", ctype)
	}
	return data, ctype, nil
}

// Placeholder is a small dark SVG with a label, used in demo mode.
func Placeholder(label string, hue int) Image {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="480" height="320" viewBox="0 0 480 320">
<defs><radialGradient id="g" cx="50%%" cy="70%%" r="70%%"><stop offset="0" stop-color="hsl(%d,80%%,45%%)" stop-opacity=".9"/><stop offset=".55" stop-color="hsl(%d,70%%,20%%)" stop-opacity=".5"/><stop offset="1" stop-color="#05070d"/></radialGradient>
<linearGradient id="s" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#03050b"/><stop offset="1" stop-color="#0b1424"/></linearGradient></defs>
<rect width="480" height="320" fill="url(#s)"/><ellipse cx="240" cy="230" rx="260" ry="120" fill="url(#g)"/>
<path d="M0 285 L70 250 L130 270 L210 228 L300 262 L380 238 L480 270 L480 320 L0 320Z" fill="#020306"/>
<text x="240" y="300" text-anchor="middle" fill="#9fb3c8" font-family="monospace" font-size="15">%s (demo)</text></svg>`, hue, hue, label)
	return Image{Data: []byte(svg), ContentType: "image/svg+xml", Fetched: time.Now()}
}
