#!/usr/bin/env bash
set -euo pipefail

compose=(docker compose -f docker-compose.dev.yml)
"${compose[@]}" up -d
"${compose[@]}" watch --no-up &
watcher=$!
trap 'kill "$watcher" 2>/dev/null || true' EXIT
pnpm dev
