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
	UpsertUser(ctx context.Context, u domain.User, lang domain.Lang, source string, now time.Time) (domain.Lang, error)
	SetUserLang(ctx context.Context, userID int64, lang domain.Lang) error
	Dialog(ctx context.Context, userID int64) (domain.Dialog, error)
	SaveDialog(ctx context.Context, userID int64, d domain.Dialog, now time.Time) error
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

func (s *Service) Register(ctx context.Context, u domain.User, payload string) (domain.Lang, error) {
	if u.ID <= 0 {
		return "", fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	u.Username = clip(u.Username)
	u.FirstName = clip(u.FirstName)
	source := ""
	if sourcePattern.MatchString(payload) {
		source = strings.TrimPrefix(payload, "src_")
	}
	lang, err := s.repo.UpsertUser(ctx, u, domain.DetectLang(u.LanguageCode), source, s.now())
	if err != nil {
		return "", fmt.Errorf("сохранение пользователя и активности: %w", err)
	}
	return lang, nil
}

func (s *Service) SetLang(ctx context.Context, userID int64, code string) (domain.Lang, error) {
	if userID <= 0 {
		return "", fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	lang, err := domain.ParseLang(code)
	if err != nil {
		return "", err
	}
	if err := s.repo.SetUserLang(ctx, userID, lang); err != nil {
		return "", fmt.Errorf("смена языка пользователя: %w", err)
	}
	return lang, nil
}

func (s *Service) Dialog(ctx context.Context, userID int64) (domain.Dialog, error) {
	if userID <= 0 {
		return domain.Dialog{}, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	return s.repo.Dialog(ctx, userID)
}

func (s *Service) SaveDialog(ctx context.Context, userID int64, d domain.Dialog) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	if d.LastPoint == nil {
		prev, err := s.repo.Dialog(ctx, userID)
		if err != nil {
			return err
		}
		d.LastPoint = prev.LastPoint
	}
	return s.repo.SaveDialog(ctx, userID, d, s.now())
}

func (s *Service) ResetDialog(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	prev, err := s.repo.Dialog(ctx, userID)
	if err != nil {
		return err
	}
	return s.repo.SaveDialog(ctx, userID, domain.Dialog{LastPoint: prev.LastPoint}, s.now())
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	for utf8.RuneCountInString(s) > maxNameLen {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
