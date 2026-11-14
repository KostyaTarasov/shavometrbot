package user

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	maxNameLen            = 64
	maxPayloadLen         = 64
	shareSource           = "share"
	qrSourcePrefix        = "qr_"
	widgetProbeTimeout    = 10 * time.Second
	widgetRecheckInterval = 30 * 24 * time.Hour
)

var sourcePattern = regexp.MustCompile(`^src_[a-z0-9][a-z0-9_-]{0,31}$`)

func ParseDeepLink(payload string) (domain.DeepLink, bool) {
	payload = strings.TrimSpace(payload)
	if payload == "" || len(payload) > maxPayloadLen {
		return domain.DeepLink{}, false
	}
	prefix, rawID, ok := strings.Cut(payload, "_")
	if !ok || rawID == "" || rawID[0] < '1' || rawID[0] > '9' {
		return domain.DeepLink{}, false
	}
	for i := 0; i < len(rawID); i++ {
		if rawID[i] < '0' || rawID[i] > '9' {
			return domain.DeepLink{}, false
		}
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		return domain.DeepLink{}, false
	}
	switch domain.DeepLinkKind(prefix) {
	case domain.DeepLinkPlace, domain.DeepLinkDish, domain.DeepLinkCity, domain.DeepLinkQR:
		return domain.DeepLink{Kind: domain.DeepLinkKind(prefix), ID: id}, true
	default:
		return domain.DeepLink{}, false
	}
}

type Repository interface {
	UpsertUser(ctx context.Context, u domain.User, lang domain.Lang, source string, now time.Time) (domain.Lang, bool, error)
	UserLang(ctx context.Context, userID int64) (domain.Lang, bool, error)
	SetUserLang(ctx context.Context, userID int64, lang domain.Lang) error
	WidgetState(ctx context.Context, userID int64) (domain.WidgetStatus, *time.Time, error)
	SetWidgetState(ctx context.Context, userID int64, status domain.WidgetStatus, checkedAt *time.Time) error
	Dialog(ctx context.Context, userID int64) (domain.Dialog, error)
	SaveDialog(ctx context.Context, userID int64, d domain.Dialog, now time.Time) error
	DeleteUser(ctx context.Context, userID int64) error
	AuthorProfile(ctx context.Context, userID int64) (domain.AuthorProfile, error)
	TogglePublicName(ctx context.Context, userID int64) (bool, error)
	RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool, now time.Time) error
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

func (s *Service) Register(ctx context.Context, u domain.User, payload string) (domain.Lang, bool, error) {
	if u.ID <= 0 {
		return "", false, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	u.Username = clip(u.Username)
	u.FirstName = clip(u.FirstName)
	source := ""
	if sourcePattern.MatchString(payload) {
		source = strings.TrimPrefix(payload, "src_")
	} else if link, ok := ParseDeepLink(payload); ok {
		if link.Kind == domain.DeepLinkQR {
			source = qrSourcePrefix + strconv.FormatInt(link.ID, 10)
		} else {
			source = shareSource
		}
	}
	lang, created, err := s.repo.UpsertUser(ctx, u, domain.DetectLang(u.LanguageCode), source, s.now())
	if err != nil {
		return "", false, fmt.Errorf("сохранение пользователя и активности: %w", err)
	}
	return lang, created, nil
}

func (s *Service) ResolveLang(ctx context.Context, userID int64, languageCode string) domain.Lang {
	if userID > 0 {
		if lang, ok, err := s.repo.UserLang(ctx, userID); err == nil && ok && lang != "" {
			return lang
		}
	}
	return domain.DetectLang(languageCode)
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

func (s *Service) Delete(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("удаление данных пользователя: %w", err)
	}
	return nil
}

func (s *Service) Profile(ctx context.Context, userID int64) (domain.AuthorProfile, error) {
	if userID <= 0 {
		return domain.AuthorProfile{}, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	prof, err := s.repo.AuthorProfile(ctx, userID)
	if err != nil {
		return domain.AuthorProfile{}, fmt.Errorf("загрузка профиля автора: %w", err)
	}
	return prof, nil
}

func (s *Service) TogglePublicName(ctx context.Context, userID int64) (bool, error) {
	if userID <= 0 {
		return false, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	enabled, err := s.repo.TogglePublicName(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("переключение публичного имени: %w", err)
	}
	return enabled, nil
}

func (s *Service) PrepareWidget(ctx context.Context, userID int64) (bool, bool, error) {
	if userID <= 0 {
		return false, false, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	status, checkedAt, err := s.repo.WidgetState(ctx, userID)
	if err != nil {
		return false, false, err
	}
	now := s.now()
	switch status {
	case domain.WidgetSupported:
		return true, false, nil
	case domain.WidgetUnsupported:
		if checkedAt != nil && now.Sub(*checkedAt) < widgetRecheckInterval {
			return false, false, nil
		}
		if err := s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, &now); err != nil {
			return false, false, err
		}
		return true, true, nil
	default:
		if checkedAt != nil && now.Sub(*checkedAt) >= widgetProbeTimeout {
			if err := s.repo.SetWidgetState(ctx, userID, domain.WidgetUnsupported, &now); err != nil {
				return false, false, err
			}
			return false, false, nil
		}
		if checkedAt == nil {
			if err := s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, &now); err != nil {
				return false, false, err
			}
		}
		return true, true, nil
	}
}

func (s *Service) MarkWidgetSupported(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	now := s.now()
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetSupported, &now)
}

func (s *Service) MarkWidgetUnsupported(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	now := s.now()
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnsupported, &now)
}

func (s *Service) ResetWidgetProbe(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	status, _, err := s.repo.WidgetState(ctx, userID)
	if err != nil {
		return err
	}
	if status == domain.WidgetSupported {
		return nil
	}
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, nil)
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	for utf8.RuneCountInString(s) > maxNameLen {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
