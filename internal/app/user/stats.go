package user

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const defaultBotUsername = "shavometrbot"

var (
	ErrForbidden       = errors.New("требуются права администратора")
	botUsernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{4,31}$`)
)

func ParseBotUsername(raw string) (string, error) {
	name := strings.TrimPrefix(strings.TrimSpace(raw), "@")
	if name == "" {
		return defaultBotUsername, nil
	}
	if !botUsernamePattern.MatchString(name) {
		return "", fmt.Errorf("TELEGRAM_BOT_USERNAME: %w: некорректное имя бота", domain.ErrValidation)
	}
	return name, nil
}

func ParseAdminIDs(raw string) ([]int64, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var ids []int64
	for _, value := range strings.Split(raw, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("ADMIN_TELEGRAM_IDS: %w: ожидаются положительные Telegram ID через запятую", domain.ErrValidation)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Service) IsAdmin(userID int64) bool {
	return slices.Contains(s.adminIDs, userID)
}

func (s *Service) AdminIDs() []int64 {
	return slices.Clone(s.adminIDs)
}

func (s *Service) Stats(ctx context.Context, userID int64) (domain.UserStats, error) {
	if !s.IsAdmin(userID) {
		return domain.UserStats{}, ErrForbidden
	}
	now := s.now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	weekStart := today.AddDate(0, 0, -6)
	stats, err := s.repo.Stats(ctx, today, weekStart, weekStart.AddDate(0, 0, -7))
	if err != nil {
		return domain.UserStats{}, fmt.Errorf("отчёт об активности: %w", err)
	}
	return stats, nil
}
