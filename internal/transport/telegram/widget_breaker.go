package telegram

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/go-telegram/bot"
)

const widgetPauseDuration = 6 * time.Hour

type widgetBreakerStatus struct {
	Disabled  bool
	Paused    bool
	Remaining time.Duration
}

type widgetBreaker struct {
	mu            sync.Mutex
	disabled      bool
	pausedUntil   time.Time
	probeInFlight bool
	pauseDuration time.Duration
	now           func() time.Time
}

func newWidgetBreaker() *widgetBreaker {
	return &widgetBreaker{
		pauseDuration: widgetPauseDuration,
		now:           time.Now,
	}
}

func (b *widgetBreaker) setDisabled(disabled bool) {
	b.mu.Lock()
	b.disabled = disabled
	b.mu.Unlock()
}

func (b *widgetBreaker) isBlocked() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.disabled {
		return true
	}
	if b.pausedUntil.IsZero() {
		return false
	}
	return b.now().Before(b.pausedUntil)
}

func (b *widgetBreaker) acquireSend() (allowed bool, isProbe bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.disabled {
		return false, false
	}
	if b.pausedUntil.IsZero() {
		return true, false
	}
	if b.now().Before(b.pausedUntil) {
		return false, false
	}
	if b.probeInFlight {
		return false, false
	}
	b.probeInFlight = true
	return true, true
}

func (b *widgetBreaker) record(isProbe, serverDisabled bool) (openedNow bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	if serverDisabled {
		wasOpen := !b.pausedUntil.IsZero() && now.Before(b.pausedUntil)
		b.pausedUntil = now.Add(b.pauseDuration)
		b.probeInFlight = false
		return !wasOpen
	}
	if isProbe {
		b.pausedUntil = time.Time{}
		b.probeInFlight = false
	}
	return false
}

func (b *widgetBreaker) reset() {
	b.mu.Lock()
	b.pausedUntil = time.Time{}
	b.probeInFlight = false
	b.mu.Unlock()
}

func (b *widgetBreaker) status() widgetBreakerStatus {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	paused := !b.pausedUntil.IsZero() && now.Before(b.pausedUntil)
	var rem time.Duration
	if paused {
		rem = b.pausedUntil.Sub(now)
	}
	return widgetBreakerStatus{
		Disabled:  b.disabled,
		Paused:    paused,
		Remaining: rem,
	}
}

func isWidgetServerDisabled(err error) bool {
	if !errors.Is(err, bot.ErrorBadRequest) {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "INPUT_MEDIA_WIDGET_NOT_ALLOWED") ||
		strings.Contains(msg, "WIDGETS_DISABLED") ||
		strings.Contains(msg, "UNKNOWN METHOD")
}

func isWidgetExplicitlyUnsupported(err error) bool {
	if !errors.Is(err, bot.ErrorBadRequest) {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "WIDGET_NOT_SUPPORTED")
}
