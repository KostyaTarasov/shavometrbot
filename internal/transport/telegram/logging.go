package telegram

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
)

const (
	telegramRawErrorPrefix = "error response from telegram for method "
	maxTelegramErrorRunes  = 200
)

var botTokenPattern = regexp.MustCompile(`bot\d+:[A-Za-z0-9_-]+`)
var panelTokenPattern = regexp.MustCompile(`([?&]t=)\d+\.\d+\.[0-9a-f]{64}`)

var telegramSentinels = []error{
	bot.ErrorUnauthorized,
	bot.ErrorForbidden,
	bot.ErrorBadRequest,
	bot.ErrorNotFound,
	bot.ErrorConflict,
}

func ErrorKind(err error) string {
	var sqlErr interface{ SQLState() string }
	var rateErr *bot.TooManyRequestsError
	var migErr *bot.MigrateError
	var netErr net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, domain.ErrNotFound):
		return "not_found"
	case errors.Is(err, domain.ErrUnsupportedCountry):
		return "unsupported_country"
	case errors.Is(err, bot.ErrorUnauthorized):
		return "telegram_unauthorized"
	case errors.Is(err, bot.ErrorForbidden):
		return "telegram_forbidden"
	case errors.Is(err, bot.ErrorBadRequest), errors.As(err, &migErr):
		return "telegram_bad_request"
	case errors.Is(err, bot.ErrorNotFound):
		return "telegram_not_found"
	case errors.Is(err, bot.ErrorConflict):
		return "telegram_conflict"
	case errors.As(err, &rateErr), errors.Is(err, bot.ErrorTooManyRequests):
		return "telegram_rate_limit"
	case hasTelegramRawError(err):
		return "telegram_api"
	case errors.As(err, &sqlErr):
		return "postgres_" + sqlErr.SQLState()
	case errors.As(err, &netErr):
		if netErr.Timeout() {
			return "timeout"
		}
		return "network"
	default:
		return "unexpected"
	}
}

func TelegramError(err error) string {
	if err == nil {
		return ""
	}
	if rateErr, ok := errors.AsType[*bot.TooManyRequestsError](err); ok {
		desc := strings.TrimPrefix(rateErr.Message, bot.ErrorTooManyRequests.Error()+", ")
		return sanitizeTelegramDesc(desc)
	}
	if migErr, ok := errors.AsType[*bot.MigrateError](err); ok {
		desc := strings.TrimPrefix(migErr.Message, bot.ErrorBadRequest.Error()+": ")
		return sanitizeTelegramDesc(desc)
	}
	if desc := findTelegramDesc(err); desc != "" {
		return sanitizeTelegramDesc(desc)
	}
	return ""
}

func ErrorAttrs(err error, kv ...any) []any {
	attrs := make([]any, 0, len(kv)+6)
	attrs = append(attrs, kv...)
	attrs = append(attrs, "error_kind", ErrorKind(err))
	if desc := TelegramError(err); desc != "" {
		attrs = append(attrs, "telegram_error", desc)
	}
	var rateErr *bot.TooManyRequestsError
	if errors.As(err, &rateErr) && rateErr.RetryAfter > 0 {
		attrs = append(attrs, "retry_after", rateErr.RetryAfter)
	}
	return attrs
}

func hasTelegramRawError(err error) bool {
	return findInErrorTree(err, func(cur error) string {
		if strings.HasPrefix(cur.Error(), telegramRawErrorPrefix) {
			return "1"
		}
		return ""
	}) != ""
}

func findTelegramDesc(err error) string {
	return findInErrorTree(err, func(cur error) string {
		unwrapped := errors.Unwrap(cur)
		for _, sentinel := range telegramSentinels {
			if unwrapped == sentinel {
				if desc, ok := strings.CutPrefix(cur.Error(), sentinel.Error()+", "); ok {
					return desc
				}
			}
		}
		if rest, ok := strings.CutPrefix(cur.Error(), telegramRawErrorPrefix); ok {
			return rest
		}
		return ""
	})
}

func findInErrorTree(err error, match func(error) string) string {
	for cur := err; cur != nil; {
		if res := match(cur); res != "" {
			return res
		}
		if multi, ok := cur.(interface{ Unwrap() []error }); ok {
			for _, child := range multi.Unwrap() {
				if res := findInErrorTree(child, match); res != "" {
					return res
				}
			}
			return ""
		}
		cur = errors.Unwrap(cur)
	}
	return ""
}

func sanitizeTelegramDesc(s string) string {
	s = botTokenPattern.ReplaceAllString(s, "bot***")
	s = strings.TrimSpace(panelTokenPattern.ReplaceAllString(s, "$1***"))
	for utf8.RuneCountInString(s) > maxTelegramErrorRunes {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return strings.TrimSpace(s)
}
