#!/usr/bin/env bash
# start.sh — build the frontend + backend and run the server, which also serves
# the built frontend pages. Writes a pidfile so stop.sh can stop it.
#
# Usage:
#   ./start.sh                 # build frontend + backend, run in background (http)
#   ./start.sh -f              # run in foreground (Ctrl-C to stop)
#   ./start.sh --tls           # serve over HTTPS/WSS (auto-generate certs if missing)
#   ADDR=:9090 ./start.sh      # override listen address
#   SKIP_FRONTEND=1 ./start.sh # reuse existing frontend/dist, skip npm build
#   TLS_CERT=... TLS_KEY=... ./start.sh   # use existing cert/key (implies TLS)
#
# Audio (WebRTC/Pion SFU) — configure ICE + UDP transport via env vars:
#   STUN_URLS=stun:stun.l.google.com:19302   # comma-separated STUN URLs
#   TURN_URLS=turn:turn.example.com:3478      # comma-separated TURN URLs
#   TURN_USERNAME=... TURN_CREDENTIAL=...     # TURN long-term credentials
#   UDP_MUX_PORT=7881                         # single UDP port for SRTP media
# NOTE: browsers require a secure context (HTTPS/WSS) for microphone capture,
# so run with --tls to test audio end-to-end. Expose UDP_MUX_PORT (udp) in your
# firewall/deployment for remote peers.
set -euo pipefail

cd "$(dirname "$0")"

ADDR="${ADDR:-:8750}"
PIDFILE="${PIDFILE:-./.server.pid}"
LOGFILE="${LOGFILE:-./.server.log}"
STATIC_DIR="${STATIC_DIR:-frontend/dist}"
TLS_CERT="${TLS_CERT:-}"
TLS_KEY="${TLS_KEY:-}"
FOREGROUND=0
USE_TLS=0

# TLS is implied if a cert/key pair is already provided via env.
[ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ] && USE_TLS=1

for arg in "$@"; do
  case "$arg" in
    -f | --foreground) FOREGROUND=1 ;;
    --tls | --https) USE_TLS=1 ;;
    *) echo "unknown option: $arg"; exit 1 ;;
  esac
done

# Prepare TLS material when requested. Default paths match generate-certs.sh.
if [ "$USE_TLS" = "1" ]; then
  TLS_CERT="${TLS_CERT:-certs/server.crt}"
  TLS_KEY="${TLS_KEY:-certs/server.key}"
  if [ ! -f "$TLS_CERT" ] || [ ! -f "$TLS_KEY" ]; then
    echo "==> TLS requested but cert/key missing; generating self-signed certs..."
    ./generate-certs.sh
  fi
  export TLS_CERT TLS_KEY
fi

# Refuse to start a second instance.
if [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
  echo "server already running (pid $(cat "$PIDFILE")); run ./stop.sh first"
  exit 1
fi

# 1) Build the frontend so the backend can serve it.
if [ "${SKIP_FRONTEND:-0}" != "1" ]; then
  echo "==> Building frontend..."
  (cd frontend && { [ -d node_modules ] || npm install; } && npm run build)
else
  echo "==> Skipping frontend build (SKIP_FRONTEND=1)"
fi
if [ ! -f "$STATIC_DIR/index.html" ]; then
  echo "warning: $STATIC_DIR/index.html not found; the server will run without a frontend"
fi

# 2) Build the backend binary.
echo "==> Building backend..."
GOFLAGS="-buildvcs=false" go build -o ./lazy-rabbit-mmuc ./cmd/server

# 3) Run it.
export ADDR STATIC_DIR
if [ "$USE_TLS" = "1" ]; then
  scheme="https"
  curl_opts="-fsSk" # -k: accept the self-signed cert during the health probe
  echo "==> TLS enabled (cert: $TLS_CERT)"
else
  scheme="http"
  curl_opts="-fsS"
fi

if [ "$FOREGROUND" = "1" ]; then
  echo "==> Running in foreground on $ADDR ($scheme, Ctrl-C to stop)..."
  exec ./lazy-rabbit-mmuc
fi

echo "==> Starting server on $ADDR ($scheme) ..."
nohup ./lazy-rabbit-mmuc >"$LOGFILE" 2>&1 &
echo $! >"$PIDFILE"

# Wait for /healthz to confirm a clean start.
host="localhost${ADDR}"
for _ in $(seq 1 50); do
  if curl $curl_opts "${scheme}://${host}/healthz" >/dev/null 2>&1; then
    echo "server started (pid $(cat "$PIDFILE"), log $LOGFILE)"
    echo "open: ${scheme}://${host}/"
    exit 0
  fi
  if ! kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
    echo "server exited before becoming ready; see $LOGFILE"
    cat "$LOGFILE"
    rm -f "$PIDFILE"
    exit 1
  fi
  sleep 0.2
done

echo "server did not become ready on $ADDR ($scheme); see $LOGFILE"
cat "$LOGFILE"
exit 1
