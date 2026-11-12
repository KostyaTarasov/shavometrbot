package telegram

import (
	"context"
	"errors"
	"net"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
)

func ErrorKind(err error) string {
	var sqlErr interface{ SQLState() string }
	var rateErr *bot.TooManyRequestsError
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
	case errors.Is(err, bot.ErrorBadRequest):
		return "telegram_bad_request"
	case errors.Is(err, bot.ErrorConflict):
		return "telegram_conflict"
	case errors.As(err, &rateErr):
		return "telegram_rate_limit"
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
