# HTTP API and metrics

Everything the UI shows comes from a small JSON API. No authentication: put it behind
your reverse proxy if it should not be public.

| Endpoint | Returns |
| --- | --- |
| `GET /api/v1/info` | Version, refresh interval, data status and failing sources. |
| `GET /api/v1/now` | The newest value of every series, the OVATION maxima and the best location. |
| `GET /api/v1/series?range=3d&ahead=3d&points=500` | Series as `[unix, value]` pairs with min/avg/max. `range`: `6h 24h 3d 7d 14d 30d 60d 90d`; `ahead`: `0 1d 3d`; `names=bt,bz` for a subset. |
| `GET /api/v1/ovation?min=1` | The OVATION grid cells at or above `min` %, as `[lon, lat, value]`. |
| `GET /api/v1/locations` | Every location with probability, darkness, clear sky, weather and score, best first. |
| `GET /api/v1/webcams` | Every webcam, the same way, with the URL of its cached image. |
| `GET /api/v1/images/{cam,space}/{id}` | A cached image. |
| `GET /healthz`, `GET /readyz` | Up; data loaded. |
| `GET /metrics` | Prometheus metrics. |

## Metrics

| Metric | Labels |
| --- | --- |
| `aurora_value` | `series` (bt, bz, speed, density, pressure, xray, hpi_north, hpi_south, dst, kp, aurora_max) |
| `aurora_value_timestamp_seconds` | `series` |
| `aurora_ovation_max_percent` | `hemisphere` |
| `aurora_location_score`, `aurora_location_probability_percent` | `location`, `country` |
| `aurora_storm_level`, `aurora_storm_score` | |
| `aurora_source_errors` | |
| `aurora_last_refresh_timestamp_seconds` | |

An Alertmanager rule for a storm:

```yaml
- alert: AuroraLikely
  expr: aurora_storm_level >= 3   # G1 or more
  for: 15m
  annotations:
    summary: "Geomagnetic storm: go outside"
```

And for stale data:

```yaml
- alert: AuroraDataStale
  expr: time() - aurora_last_refresh_timestamp_seconds > 900
  for: 10m
```
