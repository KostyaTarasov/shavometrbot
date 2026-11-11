#!/usr/bin/env bash
set -euo pipefail

APP_DIR="${APP_DIR:-$HOME/shavometrbot}"
BUCKET="${BUCKET:?укажите бакет, например gs://project-db-backups}"

cd "$APP_DIR"
month=$(date -u +%Y-%m)
name="shavometr-$(date -u +%Y-%m-%dT%H%MZ).dump"
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

docker compose exec -T db pg_dump -U shavometr -d shavometr -Fc --no-owner > "$tmp"
docker compose exec -T db pg_restore -l < "$tmp" > /dev/null

gcloud storage cp --quiet "$tmp" "$BUCKET/shavometr/daily/$name"
if ! gcloud storage ls "$BUCKET/shavometr/monthly/shavometr-$month-*" > /dev/null 2>&1; then
  gcloud storage cp --quiet "$tmp" "$BUCKET/shavometr/monthly/$name"
fi
echo "сохранён $name"
