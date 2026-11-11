#!/usr/bin/env bash
set -euo pipefail
lines="${1:-50}"
[[ "$lines" =~ ^[0-9]{1,4}$ ]] || { echo "число строк логов: 1-9999" >&2; exit 1; }
ssh -i ~/.ssh/id_ed25519 -o IdentitiesOnly=yes -o ConnectTimeout=15 mixtmneon@34.59.137.125 "
cd ~/shavometrbot
echo '== версия'; git log --oneline -1
echo '== контейнеры'; docker compose ps --format '{{.Name}} {{.Status}}'
echo '== память'; docker stats --no-stream --format '{{.Name}} {{.MemUsage}}' | grep -E 'shavometrbot|task-expenses'; free -m | sed -n 2,3p
echo '== диск'; df -h / | tail -1
echo '== ошибки бота за сутки'; docker compose logs --since 24h --no-log-prefix bot 2>&1 | grep -c '\"level\":\"ERROR\"' || true
echo '== последние логи бота'; docker compose logs --tail $lines --no-log-prefix bot 2>&1 | cut -c1-300
"
