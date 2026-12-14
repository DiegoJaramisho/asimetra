#!/bin/sh
set -eu

# Render and similar platforms inject PORT.
if [ -n "${PORT:-}" ] && [ -z "${SERVER_PORT:-}" ]; then
	export SERVER_PORT="$PORT"
fi
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"

# Optional one-shot migrate/seed on boot (set RUN_MIGRATE=true / RUN_SEED=true in Render).
if [ "${RUN_MIGRATE:-}" = "true" ]; then
	./app migrate --force -n || true
fi
if [ "${RUN_SEED:-}" = "true" ]; then
	./app db:seed --force -n || true
fi

exec ./app
