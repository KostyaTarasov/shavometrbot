package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/adapters/nominatim"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/overpass"
	"github.com/KostyaTarasov/shavometrbot/internal/adapters/postgres"
	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

var tbilisiCenter = domain.Point{Lat: 41.7151, Lon: 44.8271}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		const message = "не задан DATABASE_URL"
		logger.Error(message, "event", "config_invalid")
		return errors.New(message)
	}

	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		logger.Error("не удалось подключиться к PostgreSQL", "event", "postgres_start_failed")
		return err
	}
	defer store.Close()

	geo := nominatim.New(nominatim.DefaultBaseURL)
	city, err := geo.Reverse(ctx, tbilisiCenter)
	if err != nil {
		logger.Error("не удалось определить город Тбилиси в Nominatim", "event", "nominatim_failed")
		return fmt.Errorf("определение города Тбилиси: %w", err)
	}

	items, err := overpass.New(overpass.DefaultURL).Tbilisi(ctx)
	if err != nil {
		logger.Error("не удалось загрузить заведения из Overpass", "event", "overpass_failed")
		return err
	}

	svc := catalog.New(store, geo)
	count, err := svc.ImportOSM(ctx, city, items)
	if err != nil {
		logger.Error("не удалось сохранить заведения из Overpass", "event", "osm_import_failed")
		return err
	}
	logger.Info("импорт из OpenStreetMap завершён", "event", "osm_imported", "count", count)
	return nil
}
