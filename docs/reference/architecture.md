# How it works

```
NOAA SWPC ─┐                   ┌─ history.json.gz (90 days)
Open-Meteo ┼─► collector ──────┤
webcams ───┘   (every 60s/15m) └─ memory: OVATION grid, ENLIL forecast, weather
                                     │
browser ◄── React UI ◄── JSON API ◄──┘      /metrics ──► Prometheus
```

The Go side follows a Laravel-style layout, standard library only:

| Path | Role |
| --- | --- |
| `main.go`, `app/console` | The `aurora` command: `serve`, `fetch`, `healthcheck`, `version`. |
| `bootstrap/` | Wires config, store, collector, controllers and routes together. |
| `config/` | Every `AURORA_*` setting, typed and checked; `config/defaults` holds the built-in locations and webcams. |
| `routes/api.go` | URL to controller, like `routes/api.php`. |
| `app/http/controllers`, `app/http/middleware` | Handlers; logging, recovery and security headers. |
| `app/spaceweather` | Fetching and parsing the NOAA products; the demo data. |
| `app/history` | The on-disk store: 1-minute data for 3 days, 10-minute averages after that. |
| `app/locations`, `app/sun`, `app/webcams` | Scoring places: OVATION, sun elevation, cloud cover. |
| `app/imagecache` | Fetches and caches remote images so browsers never hotlink. |
| `web/` → `public/dist` | The React UI (Vite, Leaflet), built and embedded in the binary. |

When one NOAA product fails, the others still update; the failing source shows up in
the header, in `/api/v1/info` and in `aurora_source_errors`.

On the first start the 7-day NOAA products are read, so the History page has a week
of data straight away. From then on the 1-day products are fetched every minute.
