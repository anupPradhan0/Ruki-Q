#!/usr/bin/env bash
# Kill anything on port 8080, build server, start localhost dashboard fast.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

PORT="${PORT:-8080}"
DATA_DIR="${DATA_DIR:-$ROOT/data}"

echo "Stopping old processes on :${PORT}..."
fuser -k "${PORT}/tcp" 2>/dev/null || true
pkill -f "./server -addr :${PORT}" 2>/dev/null || true
pkill -f "cmd/server.*-addr :${PORT}" 2>/dev/null || true
pkill -f "go run ./cmd/server/" 2>/dev/null || true
sleep 0.5

if ss -tlnp 2>/dev/null | grep -q ":${PORT} "; then
  echo "Port ${PORT} still busy — trying sudo..."
  sudo fuser -k "${PORT}/tcp" 2>/dev/null || true
  sudo pkill -f "./server -addr :${PORT}" 2>/dev/null || true
  sleep 0.5
fi

if ss -tlnp 2>/dev/null | grep -q ":${PORT} "; then
  echo "Port ${PORT} still busy. Run manually:"
  echo "  sudo fuser -k ${PORT}/tcp"
  echo "  make localhost"
  ss -tlnp | grep ":${PORT} " || true
  exit 1
fi

echo "Building server..."
go build -o "$ROOT/server" ./cmd/server/

mkdir -p "$DATA_DIR"
echo ""
echo "=============================================="
echo "  Ruki-Q — localhost"
echo "=============================================="
echo "  Dashboard:  http://localhost:${PORT}/"
echo "  Devices:    http://localhost:${PORT}/api/devices"
echo "  Upload API: http://localhost:${PORT}/v1/telemetry"
echo ""
echo "  Agent (optional, 2nd terminal): make run-local"
echo "  Stop: Ctrl+C or: make localhost-stop"
echo "=============================================="
echo ""

exec "$ROOT/server" -addr ":${PORT}" -data "$DATA_DIR"
