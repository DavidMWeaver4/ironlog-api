# syntax=docker/dockerfile:1

FROM golang:1.26.11 AS tools
WORKDIR /src
RUN --mount=type=cache,target=/go/pkg/mod \
    mkdir -p /out \
    && GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@v3.27.0

FROM golang:1.26.11 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -buildvcs=false \
        -ldflags="-s -w" -o /out/ironlog-api ./cmd/api/

FROM debian:bookworm-slim

LABEL org.opencontainers.image.title="ironlog-api" \
      org.opencontainers.image.description="REST API for tracking workout sessions, exercises, weight sets, and cardio sets." \
      org.opencontainers.image.source="https://github.com/DavidMWeaver4/ironlog-api" \
      org.opencontainers.image.licenses="Proprietary"

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system app \
    && useradd --system --gid app --create-home app

WORKDIR /app
COPY --from=builder /out/ironlog-api /app/ironlog-api
COPY --from=tools /out/goose /app/goose
COPY --from=builder /src/internal/db/migrations /app/migrations

USER app
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -fsS http://localhost:8080/healthz || exit 1

CMD ["/app/ironlog-api"]
