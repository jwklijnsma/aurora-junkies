# aurora-junkies

A self-hosted aurora dashboard. One small Go binary (React UI embedded) that pulls the
public space weather data from NOAA, the OVATION aurora forecast, cloud cover for your
favourite spots and the latest frames from public all-sky cameras, and shows it all on
one dark page that refreshes itself.

![Dashboard](assets/dashboard.png)

- **Live solar wind**: Bt, Bz, speed, density and pressure from the spacecraft at L1,
  plus X-ray flux, hemispheric power, Dst and estimated Kp.
- **Ahead**: the WSA-ENLIL model forecast for speed and density, days ahead.
- **Where to go**: every location scored on aurora probability, darkness and clear sky.
- **Webcams**: all-sky cameras in Norway, Sweden and Finland, ranked the same way.
- **History**: everything is kept on disk (90 days by default), not just NOAA's 7.
- **Metrics**: a Prometheus endpoint, so Grafana can graph it and Alertmanager can wake
  you for a storm.
- **English, Nederlands, Frysk.**

```bash
docker run -d --name aurora -p 8080:8080 -v aurora-data:/data ghcr.io/jwklijnsma/aurora-junkies
```

Then open <http://localhost:8080>. Next: [Install](getting-started/install.md).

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
