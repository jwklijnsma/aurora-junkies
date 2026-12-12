# Development

```bash
make test       # Go (race detector) and UI tests
make demo       # the app with made-up data on :8080
make web-dev    # UI with hot reload on :5173, next to `make demo`
make web        # build the UI into public/dist - commit the result
```

The Go tests never touch the network: parsers are tested against fixtures of the real
NOAA formats in `tests/fixtures`, and `tests/feature` runs the whole app over HTTP with
a local fake of NOAA and Open-Meteo.

CI checks that `public/dist` matches `web/src`, so `go build` never needs Node.
