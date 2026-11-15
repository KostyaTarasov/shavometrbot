# Выкладка

GitHub Actions проверяет коммит (gofmt, vet, тесты), собирает образ `ghcr.io/kostyatarasov/shavometrbot:<полный_SHA>` и по SSH передаёт серверу SHA и временный токен реестра. Сервер ничего не собирает: скачивает образ и перезапускает контейнеры. В реестре остаются 10 последних версий.

## Установка на сервере один раз

1. `sudo install -m 755 deploy/server-deploy.sh /usr/local/bin/shavometrbot-deploy`
2. Создать для Actions отдельный ключ (не ключ первого бота) и добавить его в `~/.ssh/authorized_keys` с `command="/usr/local/bin/shavometrbot-deploy",restrict` перед ключом.
3. В GitHub → Settings → Environments → production добавить секреты `DEPLOY_SSH_KEY`, `DEPLOY_KNOWN_HOSTS`, `DEPLOY_HOST`, `DEPLOY_USER`.

## Карта мест

Укажи в конфигурации сервера `MAP_PUBLIC_URL=https://example.org/shavometr/map/`. Бот отдаёт карту из своего контейнера, Compose публикует порт `8080` только локально как `127.0.0.1:8092` (порт на хосте можно изменить через `MAP_PORT`). Добавь в действующий HTTPS-прокси отдельный путь. Пример для Nginx:

```nginx
location /shavometr/map/ {
    proxy_pass http://127.0.0.1:8092;
    access_log off;
}
```

Прокси сохраняет префикс запроса. При пустом `MAP_PUBLIC_URL` кнопки Mini App скрыты. После включения открой карту из «Рядом» и из города на телефоне. Проверь старт на ближайших местах, метки при перемещении в другой район, отказ в геопозиции, истечение поиска и ссылку «Пешком». Проверь загрузку подложки OpenFreeMap в сетях, которыми пользуется аудитория.
