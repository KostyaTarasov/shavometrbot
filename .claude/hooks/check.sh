#!/bin/bash
cd "$CLAUDE_PROJECT_DIR" || exit 0
[ -f go.mod ] || exit 0
active=$(jq -r '.stop_hook_active // false')
stamp=$(git rev-parse --git-path claude-checked)
[ -f "$stamp" ] && [ -z "$(find cmd internal go.mod -newer "$stamp" -print -quit 2>/dev/null)" ] && exit 0

fail() {
  msg=$(printf '%s\n%s' "$1" "$(tail -n 60 <<<"$2")")
  key=$(tr -d '0-9' <<<"$msg")
  last=$(cat "$stamp.fail" 2>/dev/null)
  printf '%s' "$key" > "$stamp.fail"
  if [ "$active" = true ]; then
    jq -n --arg m "Проверки всё ещё падают: $msg" '{systemMessage: $m}'
    exit 0
  fi
  [ "$key" = "$last" ] && exit 0
  printf '%s\nЕсли эти файлы менял не ты, не исправляй их, а сообщи пользователю\n' "$msg" >&2
  exit 2
}

touch "$stamp.new"
gofmt -w cmd internal 2>/dev/null
out=$(go vet ./... 2>&1) || fail "go vet:" "$out"
if command -v golangci-lint >/dev/null; then
  out=$(golangci-lint run ./... 2>&1) || fail "golangci-lint:" "$out"
fi
out=$(go test ./... 2>&1) || fail "go test:" "$(grep -v -e '^ok' -e 'no test files' <<<"$out")"
mv "$stamp.new" "$stamp"
rm -f "$stamp.fail"
