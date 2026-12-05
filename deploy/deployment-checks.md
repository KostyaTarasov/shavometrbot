# Выкладка

GitHub Actions проверяет коммит (gofmt, vet, тесты), собирает образ `ghcr.io/kostyatarasov/shavometrbot:<полный_SHA>` и по SSH передаёт серверу SHA и временный токен реестра. Сервер ничего не собирает: скачивает образ и перезапускает контейнеры. В реестре остаются 10 последних версий.

## Установка на сервере один раз

1. `sudo install -m 755 deploy/server-deploy.sh /usr/local/bin/shavometrbot-deploy`
2. Создать для Actions отдельный ключ (не ключ первого бота) и добавить его в `~/.ssh/authorized_keys` с `command="/usr/local/bin/shavometrbot-deploy",restrict` перед ключом.
3. В GitHub → Settings → Environments → production добавить секреты `DEPLOY_SSH_KEY`, `DEPLOY_KNOWN_HOSTS`, `DEPLOY_HOST`, `DEPLOY_USER`.

## Карта мест

При выкладке с картой добавь обе настройки в серверный `.env` рядом с `docker-compose.yml` Шавометра (по умолчанию `~/shavometrbot/.env`):

```dotenv
COMPOSE_FILE=docker-compose.yml:compose.map.yml
MAP_PUBLIC_URL=https://example.org/shavometr/map/
```

Посетители открывают обычный HTTPS-адрес на порту 443. Порт `8092` доступен только на самом сервере: через него HTTPS-прокси передаёт запросы в контейнер Шавометра на порт `8080`. Если `8092` занят, укажи другой порт в `MAP_PORT` и используй его в маршруте прокси.

Подставь фактический домен вместо `example.org`. Если HTTPS обслуживает Caddy на том же сервере, добавь маршрут карты в блок этого домена в `/etc/caddy/Caddyfile` перед общим `reverse_proxy`.

```caddyfile
@shavometr_privacy path /shavometr/privacy /shavometr/privacy.css
uri @shavometr_privacy replace /shavometr/ /shavometr/map/
@shavometr_landing path /shavometr /shavometr/
handle @shavometr_landing {
	rewrite * /shavometr/map/landing
	reverse_proxy 127.0.0.1:8092
}
reverse_proxy /shavometr/map/* 127.0.0.1:8092
```

Адреса Шавометра на общем домене: лендинг `/shavometr` и `/shavometr/` (та же страница, что отдаётся ботом на `/landing` под префиксом карты), политика `/shavometr/privacy`, карта `/shavometr/map/`. Бот видит лендинг и политику по префиксу `/shavometr/map`, поэтому rewrite добавляет его. Лендинг ссылается на стили по абсолютному пути `/shavometr/map/landing.css`, поэтому работает и без завершающего слэша. Эти правила стоят в блоке домена перед общим `reverse_proxy` и затрагивают только пути `/shavometr/*`, маршруты ТратКота остаются как были.

Caddy сохраняет префикс запроса. Перед применением проверь конфигурацию командой `sudo caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile`, затем перечитай её через `sudo systemctl reload caddy`. Чтобы выключить карту, убери маршрут из Caddy и `compose.map.yml` из `COMPOSE_FILE`, перечитай конфигурацию Caddy и обнови контейнер бота. Базовая конфигурация скрывает кнопки карты и освобождает порт. После включения открой карту из «Рядом» и из города на телефоне. Проверь старт на ближайших местах, метки при перемещении в другой район, отказ в геопозиции, истечение поиска и ссылки на внешние карты. Проверь загрузку подложки OpenFreeMap в сетях, которыми пользуется аудитория.
