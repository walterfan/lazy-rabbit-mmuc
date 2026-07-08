#!/usr/bin/env bash
# stop.sh — stop the server started by start.sh (via pidfile), with a fallback
# that kills any stray process matching the binary name.
set -euo pipefail

cd "$(dirname "$0")"

PIDFILE="${PIDFILE:-./.server.pid}"

if [ -f "$PIDFILE" ]; then
  pid="$(cat "$PIDFILE")"
  if kill -0 "$pid" 2>/dev/null; then
    echo "Stopping server (pid $pid)..."
    kill -TERM "$pid" 2>/dev/null || true
    # Wait up to 5s for a graceful exit, then force.
    for _ in $(seq 1 25); do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.2
    done
    kill -9 "$pid" 2>/dev/null || true
  else
    echo "No live process for pid $pid."
  fi
  rm -f "$PIDFILE"
else
  echo "No pidfile ($PIDFILE); trying to stop by name..."
fi

# Fallback: clean up any stray instance.
pkill -f './lazy-rabbit-mmuc' >/dev/null 2>&1 || true

echo "Stopped."
