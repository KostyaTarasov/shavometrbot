# Резервные копии базы

`deploy/db-backup.sh` делает `pg_dump`, проверяет, что дамп читается, и кладёт его в тот же бакет Cloud Storage, что и первый бот, в префикс `shavometr/`:

- `shavometr/daily/` — каждая копия, удаляется правилом бакета через 30 дней;
- `shavometr/monthly/` — первая копия месяца, не удаляется.

## Установка

1. В правило удаления бакета добавить префикс `shavometr/daily/`.
2. `sudo install -m 755 deploy/db-backup.sh /usr/local/bin/shavometrbot-db-backup`
3. В `crontab -e` пользователя выкладки (время сдвинуто относительно бэкапа первого бота):

```
30 3 */2 * * BUCKET=gs://<бакет> /usr/local/bin/shavometrbot-db-backup 2>&1 | logger -t shavometr-backup
```

Журнал: `journalctl -t shavometr-backup`.

## Восстановление

```
gcloud storage cp gs://<бакет>/shavometr/daily/<файл>.dump /tmp/restore.dump
docker compose stop bot
docker compose exec -T db pg_restore -U shavometr -d shavometr --clean --if-exists --no-owner < /tmp/restore.dump
docker compose start bot
```
