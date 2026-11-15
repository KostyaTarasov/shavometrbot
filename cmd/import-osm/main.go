package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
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

type preview struct {
	City   domain.GeoCity `json:"city"`
	Places []previewPlace `json:"places"`
}

type previewPlace struct {
	domain.OSMPlace
	Status   string `json:"status"`
	Approved bool   `json:"approved"`
}

func main() {
	publish := flag.String("publish", "", "файл предпросмотра с approved: true у проверенных позиций")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(logger, *publish); err != nil {
		os.Exit(1)
	}
}

func run(logger *slog.Logger, publish string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	if publish == "" {
		if err := writePreview(ctx); err != nil {
			logger.Error("не удалось подготовить предпросмотр OSM", "error", err.Error())
			return err
		}
		return nil
	}

	data, err := os.ReadFile(publish)
	if err != nil {
		logger.Error("не удалось прочитать файл предпросмотра")
		return fmt.Errorf("чтение файла предпросмотра: %w", err)
	}
	reviewed, items, err := readApprovedPreview(data)
	if err != nil {
		logger.Error("не удалось выбрать одобренные места", "error", err.Error())
		return err
	}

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

	count, err := catalog.New(store).ImportOSM(ctx, reviewed, items)
	if err != nil {
		logger.Error("не удалось сохранить одобренные заведения", "event", "osm_import_failed", "count", count)
		return err
	}
	logger.Info("импорт из OpenStreetMap завершён", "event", "osm_imported", "count", count)
	return nil
}

func writePreview(ctx context.Context) error {
	city, err := nominatim.New(nominatim.DefaultBaseURL).Reverse(ctx, tbilisiCenter)
	if err != nil {
		return fmt.Errorf("определение города Тбилиси: %w", err)
	}
	items, err := overpass.New(overpass.DefaultURL).Tbilisi(ctx)
	if err != nil {
		return fmt.Errorf("загрузка заведений из Overpass: %w", err)
	}
	review := preview{City: city, Places: make([]previewPlace, 0, len(items))}
	for _, item := range items {
		status := "Проверить меню"
		if item.ShawarmaTagged {
			status = "Шаурма указана в OSM"
		}
		review.Places = append(review.Places, previewPlace{OSMPlace: item.OSMPlace, Status: status})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(review); err != nil {
		return fmt.Errorf("вывод предпросмотра: %w", err)
	}
	return nil
}

func readApprovedPreview(data []byte) (domain.GeoCity, []domain.OSMPlace, error) {
	var review preview
	if err := json.Unmarshal(data, &review); err != nil {
		return domain.GeoCity{}, nil, fmt.Errorf("разбор предпросмотра: %w", err)
	}
	var approved []domain.OSMPlace
	for _, item := range review.Places {
		if item.Approved {
			approved = append(approved, item.OSMPlace)
		}
	}
	if len(approved) == 0 {
		return domain.GeoCity{}, nil, errors.New("в файле предпросмотра нет позиций с approved: true")
	}
	return review.City, approved, nil
}
