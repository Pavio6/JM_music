#!/usr/bin/env bash
set -eu
if [[ ! -f .env ]]; then echo 'Run make bootstrap first.' >&2; exit 1; fi
children=()
cleanup() {
  for pid in "${children[@]}"; do kill "$pid" 2>/dev/null || true; done
  wait || true
}
trap cleanup EXIT
trap 'exit 130' INT TERM
for service in api worker; do
  (set -a; source .env; set +a; unset ADMIN_PASSWORD AUDITOR_PASSWORD LISTENER_PASSWORD SECOND_PASSWORD MYSQL_ROOT_PASSWORD; exec ".local/bin/$service") &
  children+=("$!")
done
(cd web && exec pnpm dev) &
children+=("$!")
while sleep 1; do
  for pid in "${children[@]}"; do
    if ! kill -0 "$pid" 2>/dev/null; then echo 'Development service stopped.' >&2; exit 1; fi
  done
done
