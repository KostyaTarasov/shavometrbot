package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/KostyaTarasov/shavometrbot/internal/adapters/postgres"
	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
	"github.com/KostyaTarasov/shavometrbot/internal/transport/telegram"
	"github.com/go-telegram/bot"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbURL, token := os.Getenv("DATABASE_URL"), os.Getenv("TELEGRAM_BOT_TOKEN")
	if dbURL == "" || token == "" {
		const message = "не заданы DATABASE_URL или TELEGRAM_BOT_TOKEN"
		logger.Error(message, "event", "config_invalid")
		return errors.New(message)
	}
	adminIDs, err := user.ParseAdminIDs(os.Getenv("ADMIN_TELEGRAM_IDS"))
	if err != nil {
		logger.Error("неверный формат ADMIN_TELEGRAM_IDS", "event", "config_invalid")
		return err
	}
	botUsername, err := user.ParseBotUsername(os.Getenv("TELEGRAM_BOT_USERNAME"))
	if err != nil {
		logger.Error("неверный формат TELEGRAM_BOT_USERNAME", "event", "config_invalid")
		return err
	}

	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		logger.Error("не удалось подключиться к PostgreSQL", "event", "postgres_start_failed", "error_kind", telegram.ErrorKind(err))
		return err
	}
	defer store.Close()

	cat := catalog.New(store)
	handler := telegram.New(user.New(store, adminIDs), cat, logger).WithUsername(botUsername)
	dispatcher := telegram.NewDispatcher(handler.Handle, logger)
	defer dispatcher.Stop()
	b, err := bot.New(
		token,
		bot.WithAllowedUpdates(bot.AllowedUpdates{"message", "callback_query", "widget_query", "inline_query", "chosen_inline_result"}),
		bot.WithUpdatesChannelCap(0),
		bot.WithNotAsyncHandlers(),
		bot.WithDefaultHandler(dispatcher.Handle),
		bot.WithErrorsHandler(func(err error) {
			logger.Warn("ошибка Telegram API", telegram.ErrorAttrs(err, "event", "telegram_api_failed")...)
		}),
	)
	if err != nil {
		logger.Error("не удалось запустить бота", telegram.ErrorAttrs(err, "event", "telegram_start_failed")...)
		return fmt.Errorf("инициализация Telegram: %w", err)
	}
	logger.Info("бот запущен", "event", "service_started")
	handler.SetupProfile(ctx, b)
	backgroundDone := make(chan struct{})
	go func() {
		defer close(backgroundDone)
		handler.RunBackground(ctx, b)
	}()
	defer func() { <-backgroundDone }()
	b.Start(ctx)
	return nil
}
