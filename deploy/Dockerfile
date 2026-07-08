# Multi-stage build: compile the Vue frontend, build the Go server, and ship a
# single small image that serves both. Build from the repo root:
#   docker build -f deploy/Dockerfile -t lazy-rabbit-mmuc:latest .

# ---- Stage 1: build the frontend (Vue 3 + Vite) ----
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
# Install deps first for better layer caching.
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm install
COPY frontend/ ./
RUN npm run build
# -> /app/frontend/dist

# ---- Stage 2: build the Go server ----
FROM golang:1.26-alpine AS backend
WORKDIR /src
# Module cache layer.
COPY go.mod go.sum ./
RUN go mod download
# Source.
COPY cmd/ ./cmd/
COPY internal/ ./internal/
# Static, stripped binary; no VCS stamping (build context may lack .git).
ENV CGO_ENABLED=0 GOFLAGS=-buildvcs=false
RUN go build -ldflags="-s -w" -o /out/lazy-rabbit-mmuc ./cmd/server

# ---- Stage 3: minimal runtime ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget && adduser -D -u 10001 app
WORKDIR /app
# Server binary and built frontend assets.
COPY --from=backend /out/lazy-rabbit-mmuc /app/lazy-rabbit-mmuc
COPY --from=frontend /app/frontend/dist /app/frontend/dist
# Writable directory for the SQLite user store (mount a volume here in prod).
RUN mkdir -p /data && chown app:app /data

ENV ADDR=:8750 \
    STATIC_DIR=/app/frontend/dist \
    USER_DB_PATH=/data/users.db
EXPOSE 8750
VOLUME ["/data"]
USER app

# Healthcheck hits the built-in /healthz (http; for TLS, override in compose/k8s).
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8750/healthz || exit 1

ENTRYPOINT ["/app/lazy-rabbit-mmuc"]
