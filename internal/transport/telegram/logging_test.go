package telegram

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/go-telegram/bot"
)

func TestErrorKindAndTelegramError(t *testing.T) {
	for _, tc := range []struct {
		name      string
		err       error
		wantKind  string
		wantDesc  string
		wantRetry int
	}{
		{
			name:     "таймаут",
			err:      fmt.Errorf("запрос: %w", context.DeadlineExceeded),
			wantKind: "timeout",
		},
		{
			name:     "внешняя обёртка без описания API не попадает в лог",
			err:      fmt.Errorf("сообщение пользователя: %w", bot.ErrorBadRequest),
			wantKind: "telegram_bad_request",
		},
		{
			name:     "описание ошибки Telegram без внешнего текста",
			err:      fmt.Errorf("приватный ввод: %w", fmt.Errorf("%w, Bad Request: BUTTON_DATA_INVALID", bot.ErrorBadRequest)),
			wantKind: "telegram_bad_request",
			wantDesc: "Bad Request: BUTTON_DATA_INVALID",
		},
		{
			name:      "лимит Telegram с паузой повтора",
			err:       fmt.Errorf("запрос: %w", &bot.TooManyRequestsError{Message: "too many requests, Too Many Requests: retry after 7", RetryAfter: 7}),
			wantKind:  "telegram_rate_limit",
			wantDesc:  "Too Many Requests: retry after 7",
			wantRetry: 7,
		},
		{
			name:     "миграция чата",
			err:      &bot.MigrateError{Message: "bad request: Bad Request: group chat was upgraded", MigrateToChatID: -1001},
			wantKind: "telegram_bad_request",
			wantDesc: "Bad Request: group chat was upgraded",
		},
		{
			name:     "нестандартный код Telegram и редактирование токена",
			err:      errors.New("error response from telegram for method sendWidget, 502 Bad Gateway https://api.telegram.org/bot123456:ABCDEF_secret/sendWidget"),
			wantKind: "telegram_api",
			wantDesc: "sendWidget, 502 Bad Gateway https://api.telegram.org/bot***/sendWidget",
		},
		{
			name:     "подпись запуска панели скрывается в логе",
			err:      fmt.Errorf("%w, Bad Request: https://example.com/?lang=ru&t=42.1780000000.%s&view=profile", bot.ErrorBadRequest, strings.Repeat("a", 64)),
			wantKind: "telegram_bad_request",
			wantDesc: "Bad Request: https://example.com/?lang=ru&t=***&view=profile",
		},
		{
			name:     "адрес в URL не попадает в описание",
			err:      &url.Error{Op: "GET", URL: "https://example.com/?q=address", Err: errors.New("соединение")},
			wantKind: "network",
		},
		{
			name:     "неизвестная ошибка не попадает в описание",
			err:      errors.New("пользовательские данные в ошибке"),
			wantKind: "unexpected",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ErrorKind(tc.err); got != tc.wantKind {
				t.Errorf("категория ошибки: %q, ожидалась %q", got, tc.wantKind)
			}
			if got := TelegramError(tc.err); got != tc.wantDesc {
				t.Errorf("описание ошибки Telegram: %q, ожидалось %q", got, tc.wantDesc)
			}
			attrs := ErrorAttrs(tc.err, "event", "test_failed")
			joined := fmt.Sprint(attrs)
			if strings.Contains(joined, "сообщение пользователя") || strings.Contains(joined, "приватный ввод") || strings.Contains(joined, "ABCDEF_secret") || strings.Contains(joined, "address") {
				t.Fatalf("в атрибуты лога попали небезопасные данные: %v", attrs)
			}
			hasDesc := hasAttrKey(attrs, "telegram_error")
			if hasDesc != (tc.wantDesc != "") {
				t.Errorf("наличие telegram_error=%v, ожидалось %v (%v)", hasDesc, tc.wantDesc != "", attrs)
			}
			hasRetry := hasAttrKey(attrs, "retry_after")
			if hasRetry != (tc.wantRetry > 0) {
				t.Errorf("наличие retry_after=%v, ожидалось %v (%v)", hasRetry, tc.wantRetry > 0, attrs)
			}
		})
	}
}

func hasAttrKey(attrs []any, key string) bool {
	for i := 0; i+1 < len(attrs); i += 2 {
		if attrs[i] == key {
			return true
		}
	}
	return false
}
