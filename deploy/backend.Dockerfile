# PDM backend image: static Go binary on scratch. No shell, no package DB and
# no secret baked in; the binary itself implements -healthcheck so the image
# needs neither curl nor a distro runtime.
# Ports are aligned with delivery.yaml (backend: 8080).
FROM golang:1.26.11-alpine AS build
ARG GOPROXY=https://goproxy.cn,direct
ARG GOSUMDB=off
ENV GOPROXY=${GOPROXY} GOSUMDB=${GOSUMDB}
RUN apk add --no-cache ca-certificates
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false \
    -ldflags='-s -w' -o /out/pdm-server ./cmd/server \
    && mkdir -p /out/app/data/imports /out/app/data/ts-archive \
    && chown -R 10001:10001 /out/app

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/pdm-server /app/pdm-server
COPY --from=build /out/app /app
ENV PDM_ADDR=:8080
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD ["/app/pdm-server", "-healthcheck"]
ENTRYPOINT ["/app/pdm-server"]
