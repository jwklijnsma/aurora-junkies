# Configuration

Everything is set with environment variables. A value that is set but invalid stops
the app at start-up with a clear message.

| Variable | Default | What it does |
| --- | --- | --- |
| `AURORA_ADDR` | `:8080` | Listen address. |
| `AURORA_DATA_DIR` | `./storage` (`/data` in the image) | Where the history file lives. |
| `AURORA_REFRESH` | `60s` | How often space weather is fetched (minimum `15s`). |
| `AURORA_WEATHER_REFRESH` | `15m` | How often cloud cover is fetched (minimum `1m`). |
| `AURORA_KEEP_DAYS` | `90` | How much history is kept. Data older than 3 days is kept as 10-minute averages. |
| `AURORA_LOCATIONS_FILE` | built in | JSON file that replaces the built-in locations. |
| `AURORA_WEBCAMS_FILE` | built in | JSON file that replaces the built-in webcams. |
| `AURORA_DEMO` | `false` | Made-up data and placeholder images, no network. For trying it out and screenshots. |
| `AURORA_SWPC_URL` | `https://services.swpc.noaa.gov` | NOAA SWPC base URL (a mirror, or a test server). |
| `AURORA_WEATHER_SOURCE` | `metno` | `metno`: MET Norway (the yr.no model) first, Open-Meteo for places it cannot answer. `openmeteo`: Open-Meteo only. |
| `AURORA_METNO_URL` | `https://api.met.no` | MET Norway base URL. |
| `AURORA_WEATHER_URL` | `https://api.open-meteo.com` | Open-Meteo base URL (for example a self-hosted Open-Meteo). |
| `AURORA_TELEGRAM_TOKEN`, `AURORA_TELEGRAM_CHAT_ID` | unset | Send storm level changes to a Telegram chat (set both). |

## Storm alerts

Every minute the newest Bz, Dst, Kp, speed, Bt, dynamic pressure, density and hemispheric
power are turned into a score and a storm level: Quiet, Active, Storm Watch, G1 to G5.
A level only changes after it held for 10 minutes (up) or 20 minutes (down), and
downgrades within 2 hours of the last alert are not announced, so a single spike never
pings you. The level shows in the header of every page, in `/api/v1/now` and as
`aurora_storm_level` in `/metrics`. With a Telegram bot token and chat id set, every
change is also sent to that chat.

## Your own locations

```json
[
  {"name": "Lauwersoog", "country": "NL", "lat": 53.41, "lon": 6.21},
  {"name": "Back garden", "country": "NL", "lat": 52.0, "lon": 5.0, "id": "garden"}
]
```

`id` is optional (made from the name). The built-in list has about 180 places, most of
them in northern Scandinavia, plus Antarctic stations for the southern lights. Names must be unique, latitude -90..90,
longitude -180..180. The built-in list is in
[`config/defaults/locations.json`](https://github.com/jwklijnsma/aurora-junkies/blob/main/config/defaults/locations.json).

## Your own webcams

```json
[
  {"id": "kiruna-irf", "name": "Kiruna all-sky (IRF)", "country": "SE", "lat": 67.84, "lon": 20.41,
   "allsky": true, "url": "https://www.irf.se/alis/allsky/krn/latest_small.jpeg",
   "source": "https://www.irf.se/"}
]
```

`url` must be a still image that the owner refreshes. The server fetches it (at most
every 2 minutes, however many people watch) and serves the copy, so browsers never
contact the camera. `source` is linked from the webcam card, as credit. Only add
cameras whose owners allow this kind of use.
