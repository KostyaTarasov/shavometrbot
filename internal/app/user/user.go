package user

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const maxNameLen = 64

type Repository interface {
	UpsertUser(context.Context, domain.User, time.Time) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func New(repo Repository) *Service { return &Service{repo: repo, now: time.Now} }

func (s *Service) Register(ctx context.Context, u domain.User) error {
	if u.ID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	u.Username = clip(u.Username)
	u.FirstName = clip(u.FirstName)
	return s.repo.UpsertUser(ctx, u, s.now())
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	for utf8.RuneCountInString(s) > maxNameLen {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
