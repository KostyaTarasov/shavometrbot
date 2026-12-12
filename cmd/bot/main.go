package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/KostyaTarasov/shavometrbot/assets"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/nominatim"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/postgres"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/telegrammedia"
	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
	"github.com/KostyaTarasov/shavometrbot/internal/transport/mapweb"
	"github.com/KostyaTarasov/shavometrbot/internal/transport/telegram"
	mapassets "github.com/KostyaTarasov/shavometrbot/web/map"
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
	var mapURL *url.URL
	if raw := strings.TrimSpace(os.Getenv("MAP_PUBLIC_URL")); raw != "" {
		mapURL, err = url.Parse(raw)
		if err != nil || mapURL.Scheme != "https" || mapURL.Hostname() == "" || mapURL.User != nil || mapURL.RawQuery != "" || mapURL.ForceQuery || mapURL.Fragment != "" || mapURL.RawPath != "" {
			const message = "MAP_PUBLIC_URL должен быть HTTPS-адресом карты без параметров и фрагмента"
			logger.Error(message, "event", "config_invalid")
			return errors.New(message)
		}
		mapURL.Path = strings.TrimRight(mapURL.Path, "/") + "/"
	}

	privacyURL := strings.TrimSpace(os.Getenv("PRIVACY_POLICY_URL"))
	if parsed, parseErr := url.Parse(privacyURL); privacyURL != "" && (parseErr != nil || parsed.Scheme != "https" || parsed.Hostname() == "") {
		const message = "PRIVACY_POLICY_URL должен быть HTTPS-адресом страницы политики"
		logger.Error(message, "event", "config_invalid")
		return errors.New(message)
	}
	if privacyURL == "" && mapURL != nil {
		privacyURL = mapURL.JoinPath("privacy").String()
	}
	badgeAnimationID := strings.TrimSpace(os.Getenv("BADGE_ANIMATION_FILE_ID"))
	if badgeAnimationID != "" && !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(badgeAnimationID) {
		const message = "неверный формат BADGE_ANIMATION_FILE_ID"
		logger.Error(message, "event", "config_invalid")
		return errors.New(message)
	}
	widgetsDisabled := false
	if raw := strings.TrimSpace(os.Getenv("WIDGETS_DISABLED")); raw != "" {
		widgetsDisabled, err = strconv.ParseBool(raw)
		if err != nil {
			logger.Error("неверный формат WIDGETS_DISABLED", "event", "config_invalid")
			return err
		}
	}

	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		logger.Error("не удалось подключиться к PostgreSQL", "event", "postgres_start_failed", "error_kind", telegram.ErrorKind(err))
		return err
	}
	defer store.Close()

	cat := catalog.New(store).WithGeocoder(nominatim.New(nominatim.DefaultBaseURL))
	users := user.New(store, adminIDs)
	handler := telegram.New(users, cat, logger).WithUsername(botUsername).WithPrivacyURL(privacyURL).WithProfilePhoto(assets.ProfilePhoto).WithWidgetsDisabled(widgetsDisabled)
	handler.WithBadgeAnimation(badgeAnimationID)
	if mapURL != nil {
		mapKey := mapweb.NewSigningKey(token)
		handler.WithMapURL(mapURL.String()).WithMapToken(func(userID int64) string {
			return mapweb.PanelToken(mapKey, userID, time.Now())
		})
	}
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
	if mapURL != nil {
		listener, listenErr := net.Listen("tcp", ":8080")
		if listenErr != nil {
			logger.Error("не удалось запустить карту", "event", "map_start_failed", "error", listenErr)
			return fmt.Errorf("порт карты: %w", listenErr)
		}
		mapHandler := mapweb.New(mapassets.FS, cat, users, botUsername, token, telegrammedia.New(b))
		server := &http.Server{
			Handler:           http.StripPrefix(strings.TrimSuffix(mapURL.Path, "/"), mapHandler),
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       30 * time.Second,
			MaxHeaderBytes:    16 << 10,
		}
		go func() {
			if serveErr := server.Serve(listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				logger.Error("карта перестала отвечать", "event", "map_serve_failed", "error", serveErr)
				stop()
			}
		}()
		defer func() {
			shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if shutdownErr := server.Shutdown(shutdownContext); shutdownErr != nil {
				logger.Warn("не удалось завершить работу карты", "event", "map_shutdown_failed", "error", shutdownErr)
			}
		}()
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
