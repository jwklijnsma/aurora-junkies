# Install

aurora-junkies needs outbound HTTPS to `services.swpc.noaa.gov`, `api.met.no`, `api.open-meteo.com`,
`sdo.gsfc.nasa.gov`, `soho.nascom.nasa.gov` and the webcam hosts. Browsers load map tiles
from `server.arcgisonline.com`. Nothing else, no API keys.

## Docker / Podman

```bash
docker run -d --name aurora -p 8080:8080 -v aurora-data:/data ghcr.io/jwklijnsma/aurora-junkies:latest
```

The image is distroless, runs as a non-root user and works with a read-only root
filesystem (`--read-only`); only `/data` is written. Tags: `latest`, `X.Y.Z`, `X.Y`.

Compose: [`deploy/compose.yaml`](https://github.com/jwklijnsma/aurora-junkies/blob/main/deploy/compose.yaml).

## Podman Quadlet (systemd)

```bash
curl -fsSLo /etc/containers/systemd/aurora-junkies.container \
  https://raw.githubusercontent.com/jwklijnsma/aurora-junkies/main/deploy/systemd/aurora-junkies.container
systemctl daemon-reload && systemctl start aurora-junkies
```

`AutoUpdate=registry` is set, so `podman-auto-update.timer` keeps it current.

## From source

```bash
git clone https://github.com/jwklijnsma/aurora-junkies && cd aurora-junkies
make serve      # live data on :8080
make demo       # made-up data, no network needed
```

Go 1.24 is all you need: the UI bundle is committed. Node 22 only to change the UI.

## Check the connection

```bash
docker exec aurora aurora fetch
```

prints the newest value of every series and the weather for the locations, and exits
non-zero when a source fails.
