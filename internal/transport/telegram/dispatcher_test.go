package telegram

import (
	"context"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestDispatcherSameUserSequential(t *testing.T) {
	started1 := make(chan struct{})
	release1 := make(chan struct{})
	started2 := make(chan struct{})

	var mu sync.Mutex
	var events []string
	var active atomic.Int32

	d := NewDispatcher(func(_ context.Context, _ *bot.Bot, u *models.Update) {
		if active.Add(1) != 1 {
			t.Errorf("одновременная обработка обновлений одного пользователя")
		}
		defer active.Add(-1)

		text := u.Message.Text
		mu.Lock()
		events = append(events, "start:"+text)
		mu.Unlock()

		if text == "first" {
			close(started1)
			select {
			case <-release1:
			case <-t.Context().Done():
			}
		} else {
			close(started2)
		}

		mu.Lock()
		events = append(events, "end:"+text)
		mu.Unlock()
	})
	defer d.Stop()

	d.Handle(t.Context(), nil, &models.Update{
		ID: 1,
		Message: &models.Message{
			Chat: models.Chat{ID: 42, Type: models.ChatTypePrivate},
			From: &models.User{ID: 42},
			Text: "first",
		},
	})
	d.Handle(t.Context(), nil, &models.Update{
		ID: 2,
		Message: &models.Message{
			Chat: models.Chat{ID: 42, Type: models.ChatTypePrivate},
			From: &models.User{ID: 42},
			Text: "second",
		},
	})

	<-started1
	select {
	case <-started2:
		t.Fatal("второе обновление началось до завершения первого")
	default:
	}

	close(release1)
	d.Stop()

	want := []string{"start:first", "end:first", "start:second", "end:second"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("порядок событий: получено %v, ожидалось %v", events, want)
	}
}

func TestDispatcherDifferentUsersConcurrent(t *testing.T) {
	started1 := make(chan struct{})
	started2 := make(chan struct{})

	d := NewDispatcher(func(_ context.Context, _ *bot.Bot, u *models.Update) {
		switch u.Message.From.ID {
		case 1:
			close(started1)
			select {
			case <-started2:
			case <-t.Context().Done():
				t.Errorf("пользователь 1 не дождался параллельного запуска пользователя 2")
			}
		case 2:
			close(started2)
			select {
			case <-started1:
			case <-t.Context().Done():
				t.Errorf("пользователь 2 не дождался параллельного запуска пользователя 1")
			}
		}
	})
	defer d.Stop()

	d.Handle(t.Context(), nil, &models.Update{
		ID: 1,
		Message: &models.Message{
			Chat: models.Chat{ID: 1, Type: models.ChatTypePrivate},
			From: &models.User{ID: 1},
			Text: "u1",
		},
	})
	d.Handle(t.Context(), nil, &models.Update{
		ID: 2,
		Message: &models.Message{
			Chat: models.Chat{ID: 2, Type: models.ChatTypePrivate},
			From: &models.User{ID: 2},
			Text: "u2",
		},
	})

	d.Stop()
}

func TestDispatcherInlineQueryDoesNotWaitOnUserLane(t *testing.T) {
	chatStarted := make(chan struct{})
	releaseChat := make(chan struct{})
	inlineDone := make(chan struct{})
	chosenDone := make(chan struct{})

	d := NewDispatcher(func(_ context.Context, _ *bot.Bot, u *models.Update) {
		if u.InlineQuery != nil {
			close(inlineDone)
			return
		}
		if u.ChosenInlineResult != nil {
			close(chosenDone)
			return
		}
		close(chatStarted)
		select {
		case <-releaseChat:
		case <-t.Context().Done():
		}
	})
	defer d.Stop()

	d.Handle(t.Context(), nil, &models.Update{
		ID: 1,
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/add",
		},
	})
	<-chatStarted

	d.Handle(t.Context(), nil, &models.Update{
		ID: 2,
		InlineQuery: &models.InlineQuery{
			ID:    "iq_1",
			From:  &models.User{ID: 10},
			Query: "шаурма",
		},
	})
	d.Handle(t.Context(), nil, &models.Update{
		ID: 3,
		ChosenInlineResult: &models.ChosenInlineResult{
			ResultID: "p:5",
			From:     models.User{ID: 10},
		},
	})

	select {
	case <-inlineDone:
	case <-t.Context().Done():
		t.Fatal("инлайн-запрос заблокировался на диалоговой очереди пользователя")
	}
	select {
	case <-chosenDone:
	case <-t.Context().Done():
		t.Fatal("выбор инлайн-результата заблокировался на диалоговой очереди пользователя")
	}
	close(releaseChat)
	d.Stop()
}

func TestDispatcherLaneRoutingAndGracefulStop(t *testing.T) {
	tests := []struct {
		name string
		upd  *models.Update
		want int
	}{
		{
			name: "message",
			upd:  &models.Update{Message: &models.Message{From: &models.User{ID: 10}}},
			want: 2,
		},
		{
			name: "callback",
			upd:  &models.Update{CallbackQuery: &models.CallbackQuery{From: models.User{ID: 15}}},
			want: 7,
		},
		{
			name: "widget",
			upd:  &models.Update{WidgetQuery: &models.WidgetQuery{From: models.User{ID: 16}}},
			want: 0,
		},
		{
			name: "chosen_inline",
			upd:  &models.Update{ChosenInlineResult: &models.ChosenInlineResult{From: models.User{ID: 19}}},
			want: 3,
		},
		{
			name: "no_user",
			upd:  &models.Update{Message: &models.Message{}},
			want: 0,
		},
		{
			name: "nil_update",
			upd:  nil,
			want: 0,
		},
	}
	for _, tt := range tests {
		if got := userLaneIndex(tt.upd); got != tt.want {
			t.Errorf("%s: получена очередь %d, ожидалась %d", tt.name, got, tt.want)
		}
	}

	var processed atomic.Int32
	d := NewDispatcher(func(ctx context.Context, _ *bot.Bot, _ *models.Update) {
		if ctx.Err() != nil {
			t.Errorf("контекст обновления отменён при дренировании: %v", ctx.Err())
		}
		processed.Add(1)
	})

	ctx, cancel := context.WithCancel(t.Context())
	var senders sync.WaitGroup
	for i := 1; i <= 16; i++ {
		senders.Add(1)
		go func(id int64) {
			defer senders.Done()
			d.Handle(ctx, nil, &models.Update{
				ID:          id,
				WidgetQuery: &models.WidgetQuery{ID: "w", From: models.User{ID: id}},
			})
		}(int64(i))
	}
	senders.Wait()
	cancel()
	d.Stop()

	if got := processed.Load(); got != 16 {
		t.Fatalf("ожидалась обработка всех 16 обновлений до остановки, получено %d", got)
	}

	d.Handle(t.Context(), nil, &models.Update{
		ID:      99,
		Message: &models.Message{From: &models.User{ID: 1}},
	})
	if got := processed.Load(); got != 16 {
		t.Fatalf("после Stop обновление не должно обрабатываться: %d", got)
	}
}

func TestDispatcherStopUnblocksFullLane(t *testing.T) {
	workerStarted := make(chan struct{})
	releaseWorker := make(chan struct{})
	var once sync.Once

	d := NewDispatcher(func(_ context.Context, _ *bot.Bot, _ *models.Update) {
		once.Do(func() {
			close(workerStarted)
			select {
			case <-releaseWorker:
			case <-t.Context().Done():
			}
		})
	})

	upd := &models.Update{
		ID:      1,
		Message: &models.Message{From: &models.User{ID: 3}},
	}
	d.Handle(t.Context(), nil, upd)
	<-workerStarted

	for i := 0; i < laneQueueSize; i++ {
		d.Handle(t.Context(), nil, upd)
	}

	overflowEntered := make(chan struct{})
	overflowDone := make(chan struct{})
	go func() {
		close(overflowEntered)
		d.Handle(t.Context(), nil, upd)
		close(overflowDone)
	}()
	<-overflowEntered

	stopped := make(chan struct{})
	go func() {
		d.Stop()
		close(stopped)
	}()

	select {
	case <-overflowDone:
	case <-t.Context().Done():
		t.Fatal("переполненная очередь заблокировала отправку при остановке")
	}

	close(releaseWorker)
	select {
	case <-stopped:
	case <-t.Context().Done():
		t.Fatal("остановка диспетчера не завершилась")
	}
}
