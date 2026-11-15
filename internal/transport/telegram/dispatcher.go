package telegram

import (
	"context"
	"log/slog"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	userLaneCount = 8
	laneQueueSize = 64
)

type queuedUpdate struct {
	ctx    context.Context
	bot    *bot.Bot
	update *models.Update
}

type Dispatcher struct {
	next     bot.HandlerFunc
	logger   *slog.Logger
	lanes    [userLaneCount]chan queuedUpdate
	inline   chan queuedUpdate
	mu       sync.RWMutex
	closed   bool
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func NewDispatcher(next bot.HandlerFunc, logger *slog.Logger) *Dispatcher {
	d := &Dispatcher{
		next:   next,
		logger: logger,
		inline: make(chan queuedUpdate, laneQueueSize),
	}
	for i := range d.lanes {
		d.lanes[i] = make(chan queuedUpdate, laneQueueSize)
		d.startWorker(d.lanes[i])
	}
	d.startWorker(d.inline)
	return d
}

func (d *Dispatcher) startWorker(ch <-chan queuedUpdate) {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		for item := range ch {
			if d.next != nil {
				d.next(item.ctx, item.bot, item.update)
			}
		}
	}()
}

func (d *Dispatcher) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update == nil {
		return
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.closed {
		return
	}
	select {
	case d.laneFor(update) <- queuedUpdate{ctx: context.WithoutCancel(ctx), bot: b, update: update}:
	default:
		attrs := []any{"event", "update_dropped", "update_id", update.ID}
		if u := update.EffectiveUser(); u != nil {
			attrs = append(attrs, "user_id", u.ID)
		}
		d.logger.WarnContext(ctx, "очередь обновлений переполнена, обновление пропущено", attrs...)
	}
}

func (d *Dispatcher) Stop() {
	d.stopOnce.Do(func() {
		d.mu.Lock()
		d.closed = true
		for i := range d.lanes {
			close(d.lanes[i])
		}
		close(d.inline)
		d.mu.Unlock()
	})
	d.wg.Wait()
}

func (d *Dispatcher) laneFor(update *models.Update) chan queuedUpdate {
	if update.InlineQuery != nil || update.ChosenInlineResult != nil {
		return d.inline
	}
	return d.lanes[userLaneIndex(update)]
}

func userLaneIndex(update *models.Update) int {
	if update == nil {
		return 0
	}
	if u := update.EffectiveUser(); u != nil && u.ID != 0 {
		return int(uint64(u.ID) % userLaneCount)
	}
	return 0
}
