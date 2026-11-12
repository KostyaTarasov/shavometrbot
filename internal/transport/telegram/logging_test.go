package telegram

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/go-telegram/bot"
)

func TestErrorKind(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"таймаут", fmt.Errorf("запрос: %w", context.DeadlineExceeded), "timeout"},
		{"ответ Telegram", fmt.Errorf("сообщение пользователя: %w", bot.ErrorBadRequest), "telegram_bad_request"},
		{"лимит Telegram", fmt.Errorf("запрос: %w", &bot.TooManyRequestsError{Message: "ответ API"}), "telegram_rate_limit"},
		{"адрес в URL", &url.Error{Op: "GET", URL: "https://example.com/?q=address", Err: errors.New("соединение")}, "network"},
		{"неизвестная ошибка", errors.New("пользовательские данные в ошибке"), "unexpected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ErrorKind(tc.err); got != tc.want {
				t.Errorf("категория ошибки: %q, ожидалась %q", got, tc.want)
			}
		})
	}
}
