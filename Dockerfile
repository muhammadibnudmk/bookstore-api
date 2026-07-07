# syntax=docker/dockerfile:1
# ---------- Stage 1: builder ----------
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Cache deps first
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Copy source and build a static binary
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod CGO_ENABLED=0 GOOS=linux go build -o /app/bookstore-api .

# ---------- Stage 2: final ----------
FROM alpine:latest

# Non-root user for security
RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /app/bookstore-api /app/bookstore-api

USER app

EXPOSE 8080

# App may retry DB connection for up to ~15s; give it headroom to boot.
HEALTHCHECK --interval=30s --timeout=3s --start-period=30s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/bookstore-api"]
