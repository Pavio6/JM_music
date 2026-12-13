#!/bin/sh
set -eu
umask 077
# Never replace credentials for an existing data volume.
if [ ! -e .env ]; then
  set -C
  cat > .env <<EOF
MYSQL_ROOT_PASSWORD=$(openssl rand -hex 24)
MYSQL_PASSWORD=$(openssl rand -hex 24)
S3_ENDPOINT=http://127.0.0.1:19000
S3_PUBLIC_ENDPOINT=http://127.0.0.1:19000
S3_BUCKET=jm-music-dev
S3_REGION=us-east-1
S3_ACCESS_KEY_ID=$(openssl rand -hex 10)
S3_SECRET_ACCESS_KEY=$(openssl rand -hex 24)
ADMIN_PASSWORD=$(openssl rand -hex 12)
LISTENER_PASSWORD=$(openssl rand -hex 12)
EOF
fi
if ! grep -q '^SECOND_PASSWORD=' .env; then
  printf '\nSECOND_PASSWORD=%s\n' "$(openssl rand -hex 12)" >> .env
fi
if ! grep -q '^AUDITOR_PASSWORD=' .env; then
  printf '\nAUDITOR_PASSWORD=%s\n' "$(openssl rand -hex 12)" >> .env
fi
docker compose --env-file .env -f deploy/compose.yaml up -d --wait
