# syntax=docker/dockerfile:1
#
# aurora-junkies: one static Go binary with the web UI embedded.
#
#   docker run -d --name aurora -p 8080:8080 -v aurora-data:/data ghcr.io/jwklijnsma/aurora-junkies
#
# The web UI bundle (public/dist) is committed, so this build needs no Node.

ARG GO_VERSION=1.24

FROM golang:${GO_VERSION}-bookworm AS build
ARG VERSION=dev
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/aurora . \
 && /out/aurora version \
 && mkdir -p /out/data

# distroless: CA certificates and tzdata, no shell, runs as uid 65532
FROM gcr.io/distroless/static-debian12:nonroot

ARG VERSION=dev
ARG REVISION=unknown
LABEL org.opencontainers.image.title="aurora-junkies" \
      org.opencontainers.image.description="Self-hosted aurora dashboard: space weather, OVATION forecast, cloud cover and all-sky webcams" \
      org.opencontainers.image.source="https://github.com/jwklijnsma/aurora-junkies" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}"

COPY --from=build /out/aurora /usr/local/bin/aurora
COPY --from=build --chown=65532:0 --chmod=0775 /out/data /data

ENV AURORA_ADDR=:8080 \
    AURORA_DATA_DIR=/data

WORKDIR /data
VOLUME ["/data"]
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/usr/local/bin/aurora", "healthcheck"]

ENTRYPOINT ["/usr/local/bin/aurora"]
CMD ["serve"]
