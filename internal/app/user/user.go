package user

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const maxNameLen = 64

var sourcePattern = regexp.MustCompile(`^src_[a-z0-9][a-z0-9_-]{0,31}$`)

type Repository interface {
	UpsertUser(ctx context.Context, u domain.User, source string, now time.Time) error
	Stats(ctx context.Context, today, weekStart, previousWeekStart time.Time) (domain.UserStats, error)
}

type Service struct {
	repo     Repository
	adminIDs []int64
	now      func() time.Time
}

func New(repo Repository, adminIDs []int64) *Service {
	return &Service{repo: repo, adminIDs: adminIDs, now: time.Now}
}

func (s *Service) Register(ctx context.Context, u domain.User, payload string) error {
	if u.ID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	u.Username = clip(u.Username)
	u.FirstName = clip(u.FirstName)
	source := ""
	if sourcePattern.MatchString(payload) {
		source = strings.TrimPrefix(payload, "src_")
	}
	if err := s.repo.UpsertUser(ctx, u, source, s.now()); err != nil {
		return fmt.Errorf("сохранение пользователя и активности: %w", err)
	}
	return nil
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	for utf8.RuneCountInString(s) > maxNameLen {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
