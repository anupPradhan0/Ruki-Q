#!/usr/bin/env bash
set -euo pipefail
PORT="${PORT:-8080}"
fuser -k "${PORT}/tcp" 2>/dev/null || true
pkill -f "./server -addr :${PORT}" 2>/dev/null || true
pkill -f "go run ./cmd/server/" 2>/dev/null || true
echo "Stopped localhost server on :${PORT}"
