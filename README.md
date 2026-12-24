# aurora-junkies

[![ci](https://github.com/jwklijnsma/aurora-junkies/actions/workflows/ci.yml/badge.svg)](https://github.com/jwklijnsma/aurora-junkies/actions/workflows/ci.yml)
[![docker](https://github.com/jwklijnsma/aurora-junkies/actions/workflows/docker.yml/badge.svg)](https://github.com/jwklijnsma/aurora-junkies/actions/workflows/docker.yml)
[![docs](https://github.com/jwklijnsma/aurora-junkies/actions/workflows/docs.yml/badge.svg)](https://jwklijnsma.github.io/aurora-junkies/)

A self-hosted aurora dashboard: live solar wind and geomagnetic indices from NOAA, the
OVATION aurora forecast, the ENLIL model ahead, cloud cover for every place you'd drive
to, and public all-sky webcams — on one dark page, in one small container.

![dashboard](docs/assets/dashboard.png)

**Docs: <https://jwklijnsma.github.io/aurora-junkies/>**

## Quick start

```bash
docker run -d --name aurora -p 8080:8080 -v aurora-data:/data ghcr.io/jwklijnsma/aurora-junkies:latest
```

Open <http://localhost:8080>. No API keys. Try it without network with `-e AURORA_DEMO=true`.

## Pages

| Page | What you get |
| --- | --- |
| Dashboard | Bt, Bz, speed, density, pressure, X-rays, HPI, Dst and Kp for the last 3 days, ENLIL 3 days ahead, the Sun, the coronagraph, the aurora oval and the best webcams now |
| History | 24 hours to 90 days, with min/avg/max (kept on disk, not just what NOAA still publishes) |
| Map | OVATION oval, night side, every location and webcam |
| Webcams | 46 all-sky and sky cameras, Arctic and Antarctic, ranked by score, probability, clear sky or temperature |
| Locations | About 180 places: probability × darkness × clear sky = score |
| Guide | From solar flare to northern lights: what to watch, and when (EN/DE) |

Plus storm levels (Quiet … G5) with optional Telegram alerts, `/metrics` for Prometheus,
a JSON API, and English, Nederlands and Frysk.

## How it works

One container fetches the public data, keeps its own history and serves the page.

```mermaid
flowchart LR
  noaa[NOAA SWPC<br>solar wind, Kp, OVATION, ENLIL] --> fetch
  sun[NASA SDO and SOHO<br>Sun and coronagraph images] --> fetch
  meteo[Open-Meteo<br>cloud cover] --> fetch
  cams[Public all-sky webcams] --> fetch
  subgraph box[aurora container]
    fetch[Fetchers] --> store[(History on disk<br>90 days by default)]
    store --> score[Storm level and<br>location score]
    score --> api[JSON API and<br>embedded React UI]
    score --> metrics["/metrics"]
  end
  api --> browser([Browser])
  metrics --> prom[Prometheus and Grafana]
  score -. "optional" .-> tg[Telegram alerts]
```

## How it is built

- **Go** in a Laravel-style layout (`app/`, `bootstrap/`, `config/`, `routes/`, an
  artisan-like `aurora` command), standard library only.
- **React** (Vite, Leaflet) embedded in the binary.
- Distroless image, non-root, read-only root filesystem, amd64 and arm64.

```bash
make test   # Go + UI tests (offline, against fixtures of the real NOAA formats)
make demo   # run with made-up data on :8080
```

Data: NOAA SWPC, NASA SDO, SOHO, Open-Meteo and the camera owners — see
[Data and credits](https://jwklijnsma.github.io/aurora-junkies/reference/credits/).

Based on toxyl's [aurora-junkies.net](https://www.aurora-junkies.net): the storm scoring,
the location and webcam lists and the guide are his, used with permission.

MIT licensed.
