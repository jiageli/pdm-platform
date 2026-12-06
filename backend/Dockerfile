# PDM backend image: static Go binary + minimal runtime.
# Ports are aligned with delivery.yaml (backend: 8080). No secret is baked in.
FROM golang:1.26.11-bookworm AS build
ARG GOPROXY=https://goproxy.cn,direct
ARG GOSUMDB=off
ENV GOPROXY=${GOPROXY} GOSUMDB=${GOSUMDB}
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false \
    -ldflags='-s -w' -o /out/pdm-server ./cmd/server

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --home-dir /app --shell /usr/sbin/nologin pdm \
    && mkdir -p /app/data/imports /app/data/ts-archive && chown -R pdm:pdm /app
WORKDIR /app
COPY --from=build /out/pdm-server /app/pdm-server
USER pdm
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/api/v1/health || exit 1
ENTRYPOINT ["/app/pdm-server"]
