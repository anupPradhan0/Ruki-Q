#!/usr/bin/env bash
# Remove test/probe fake telemetry from disk and running server.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DATA_DIR="${DATA_DIR:-$ROOT/data}"
TELEMETRY="$DATA_DIR/telemetry.json"
PORT="${PORT:-8080}"

mkdir -p "$DATA_DIR"
printf '[]\n' >"$TELEMETRY"
echo "Wrote empty $TELEMETRY"

if out=$(curl -sf -X POST "http://127.0.0.1:${PORT}/api/purge-fake" 2>/dev/null); then
  echo "Server: $out"
else
  echo "Server not running on :${PORT} (or old binary without /api/purge-fake)."
  echo "Restart: make localhost-stop && make localhost"
fi
