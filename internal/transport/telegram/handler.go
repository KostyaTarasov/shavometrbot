package telegram

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const updateTimeout = 15 * time.Second

type Users interface {
	Register(context.Context, domain.User) error
}

type Handler struct {
	users  Users
	logger *slog.Logger
}

func New(users Users, logger *slog.Logger) *Handler { return &Handler{users: users, logger: logger} }

func (h *Handler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	msg := update.Message
	if msg == nil || msg.From == nil || msg.Chat.Type != models.ChatTypePrivate {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	text := helpText
	if command, _, _ := strings.Cut(msg.Text, " "); command == "/start" {
		text = welcomeText
		u := domain.User{ID: msg.From.ID, Username: msg.From.Username, FirstName: msg.From.FirstName}
		if err := h.users.Register(ctx, u); err != nil {
			h.logger.Error("не удалось сохранить пользователя", "user_id", msg.From.ID, "error", err)
		}
	}
	if _, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: msg.Chat.ID, Text: text}); err != nil {
		h.logger.Error("не удалось отправить сообщение", "user_id", msg.From.ID, "error", err)
	}
}
