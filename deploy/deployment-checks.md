# Выкладка

GitHub Actions проверяет коммит (gofmt, vet, тесты), собирает образ `ghcr.io/kostyatarasov/shavometrbot:<полный_SHA>` и по SSH передаёт серверу SHA и временный токен реестра. Сервер ничего не собирает: скачивает образ и перезапускает контейнеры. В реестре остаются 10 последних версий.

## Установка на сервере один раз

1. `sudo install -m 755 deploy/server-deploy.sh /usr/local/bin/shavometrbot-deploy`
2. Создать для Actions отдельный ключ (не ключ первого бота) и добавить его в `~/.ssh/authorized_keys` с `command="/usr/local/bin/shavometrbot-deploy",restrict` перед ключом.
3. В GitHub → Settings → Environments → production добавить секреты `DEPLOY_SSH_KEY`, `DEPLOY_KNOWN_HOSTS`, `DEPLOY_HOST`, `DEPLOY_USER`.
