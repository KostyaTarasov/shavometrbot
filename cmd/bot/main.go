package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/KostyaTarasov/shavometrbot/internal/adapters/nominatim"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/postgres"
	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
	"github.com/KostyaTarasov/shavometrbot/internal/transport/telegram"
	"github.com/go-telegram/bot"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("бот остановлен с ошибкой", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbURL, token := os.Getenv("DATABASE_URL"), os.Getenv("TELEGRAM_BOT_TOKEN")
	if dbURL == "" || token == "" {
		return errors.New("не заданы DATABASE_URL или TELEGRAM_BOT_TOKEN")
	}
	adminIDs, err := user.ParseAdminIDs(os.Getenv("ADMIN_TELEGRAM_IDS"))
	if err != nil {
		return err
	}

	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer store.Close()

	geo := nominatim.New(nominatim.DefaultBaseURL)
	handler := telegram.New(user.New(store, adminIDs), catalog.New(store, geo), logger)
	b, err := bot.New(token, bot.WithDefaultHandler(handler.Handle))
	if err != nil {
		return err
	}
	logger.Info("бот запущен")
	b.Start(ctx)
	return nil
}
