#!/bin/bash
# Demo mode: fake GPIO + bundled demo database. Nothing touches real hardware.
# Real use: run the pirrigo binary with your normal env/systemd setup — this
# script only sets env vars, it changes nothing about the app itself.
cd "$(dirname "$0")"

BIN="${PIRRIGO_BIN:-./pirrigo}"
if [ ! -x "$BIN" ]; then
    echo "No binary at $BIN — build first (build.sh) or set PIRRIGO_BIN=/path/to/pirrigo" >&2
    exit 1
fi

PIRRIGO_SIMULATE_GPIO=true \
PIRRIGO_DB_TYPE=sqlite3 \
PIRRIGO_DB_PATH=./pirrigo_demo_data.sqlite \
PIRRIGO_WEB_PORT="${PIRRIGO_WEB_PORT:-8090}" \
exec "$BIN" "$@"