# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/puncakgo .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 puncakgo

WORKDIR /app
COPY --from=builder /out/puncakgo /app/puncakgo
COPY web /app/web
COPY db/migrations /app/db/migrations

RUN mkdir -p /app/data/uploads /app/data/backups \
 && chown -R puncakgo:puncakgo /app

ENV APP_ENV=production \
    PORT=8080 \
    DB_PATH=/app/data/puncakgo.db \
    MIGRATIONS_DIR=/app/db/migrations \
    COOKIE_SECURE=true \
    TZ=Asia/Jakarta

VOLUME ["/app/data"]
EXPOSE 8080

USER puncakgo

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD sh -c 'wget -qO- "http://127.0.0.1:${PORT:-8080}/health" > /dev/null || exit 1'

ENTRYPOINT ["/app/puncakgo"]
CMD ["serve"]
