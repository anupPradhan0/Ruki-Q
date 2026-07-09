#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DATA_DIR="${DATA_DIR:-$ROOT/data}"

for pidfile in server.pid ngrok.pid; do
  if [[ -f "$DATA_DIR/$pidfile" ]]; then
    kill "$(cat "$DATA_DIR/$pidfile")" 2>/dev/null || true
    rm -f "$DATA_DIR/$pidfile"
  fi
done
pkill -f "$ROOT/server -addr" 2>/dev/null || true
pkill -f "$ROOT/bin/ngrok http" 2>/dev/null || true
echo "Stopped live server and ngrok."
