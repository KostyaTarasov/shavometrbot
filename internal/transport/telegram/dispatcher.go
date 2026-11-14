package telegram

import (
	"context"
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
	lanes    [userLaneCount]chan queuedUpdate
	inline   chan queuedUpdate
	done     chan struct{}
	mu       sync.RWMutex
	closed   bool
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func NewDispatcher(next bot.HandlerFunc) *Dispatcher {
	d := &Dispatcher{
		next:   next,
		inline: make(chan queuedUpdate, laneQueueSize),
		done:   make(chan struct{}),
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
	if d.closed {
		d.mu.RUnlock()
		return
	}
	ch := d.laneFor(update)
	item := queuedUpdate{
		ctx:    context.WithoutCancel(ctx),
		bot:    b,
		update: update,
	}
	select {
	case ch <- item:
	default:
		select {
		case ch <- item:
		case <-d.done:
		case <-ctx.Done():
		}
	}
	d.mu.RUnlock()
}

func (d *Dispatcher) Stop() {
	d.stopOnce.Do(func() {
		close(d.done)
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
