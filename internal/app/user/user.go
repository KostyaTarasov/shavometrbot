package user

import (
	"context"
	"crypto/rand"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	maxNameLen            = 64
	maxPayloadLen         = 64
	maxWebAppVersionLen   = 16
	shareSource           = "share"
	qrSourcePrefix        = "qr_"
	widgetProbeTimeout    = 10 * time.Minute
	widgetRecheckInterval = 30 * 24 * time.Hour
	locationSessionTTL    = 10 * time.Minute
	historyRetention      = 30 * 24 * time.Hour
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
	case domain.DeepLinkPlace, domain.DeepLinkDish, domain.DeepLinkQR:
		return domain.DeepLink{Kind: domain.DeepLinkKind(prefix), ID: id}, true
	default:
		return domain.DeepLink{}, false
	}
}

type Repository interface {
	UpsertUser(ctx context.Context, u domain.User, lang domain.Lang, source string, now time.Time) (domain.Lang, bool, error)
	User(ctx context.Context, userID int64) (domain.User, bool, error)
	UserLang(ctx context.Context, userID int64) (domain.Lang, bool, error)
	SetUserLang(ctx context.Context, userID int64, lang domain.Lang) error
	WidgetState(ctx context.Context, userID int64) (domain.WidgetStatus, *time.Time, bool, string, error)
	SetWidgetState(ctx context.Context, userID int64, status domain.WidgetStatus, checkedAt *time.Time, unseenFallback bool) error
	RecordMiniAppOpen(ctx context.Context, userID int64, webAppVersion string, resetUnseen, resetOnVersionUpgrade bool) error
	WidgetMode(ctx context.Context, userID int64) (domain.WidgetMode, error)
	SetWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error
	GlobalWidgetMode(ctx context.Context) (domain.WidgetMode, error)
	SetGlobalWidgetMode(ctx context.Context, mode domain.WidgetMode) error
	Dialog(ctx context.Context, userID int64) (domain.Dialog, error)
	SaveDialog(ctx context.Context, userID int64, d domain.Dialog, now time.Time) error
	DeleteUser(ctx context.Context, userID int64) error
	AuthorProfile(ctx context.Context, userID int64) (domain.AuthorProfile, error)
	ClaimBadgeNotifications(ctx context.Context, userID int64, mask int16) (int16, error)
	TogglePublicName(ctx context.Context, userID int64) (bool, error)
	SetPublicName(ctx context.Context, userID int64, enabled bool) error
	RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool, now time.Time) error
	DeleteHistoryBefore(ctx context.Context, before time.Time) error
	Stats(ctx context.Context, today, weekStart, previousWeekStart time.Time) (domain.UserStats, error)
}

type Service struct {
	repo      Repository
	adminIDs  []int64
	now       func() time.Time
	sessionMu sync.Mutex
	drafts    map[int64]*locationSession
	nearby    map[int64]*locationSession
}

type locationSession struct {
	dialog    domain.Dialog
	timer     *time.Timer
	expiresAt time.Time
}

func New(repo Repository, adminIDs []int64) *Service {
	return &Service{repo: repo, adminIDs: adminIDs, now: time.Now, drafts: make(map[int64]*locationSession), nearby: make(map[int64]*locationSession)}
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

func (s *Service) User(ctx context.Context, userID int64) (domain.User, bool, error) {
	if userID <= 0 {
		return domain.User{}, false, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	return s.repo.User(ctx, userID)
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
	s.sessionMu.Lock()
	draft := s.drafts[userID]
	s.sessionMu.Unlock()
	if draft != nil {
		return draft.dialog, nil
	}
	return s.repo.Dialog(ctx, userID)
}

func (s *Service) SaveDialog(ctx context.Context, userID int64, d domain.Dialog) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	s.clearLocationSession(s.drafts, userID)
	switch d.Step {
	case domain.StepPlaceCity, domain.StepPlaceWhere, domain.StepPlaceName, domain.StepConfirmPlace, domain.StepNearby:
		if err := s.repo.SaveDialog(ctx, userID, domain.Dialog{}, s.now()); err != nil {
			return err
		}
		s.saveLocationSession(s.drafts, userID, d)
		return nil
	default:
		return s.repo.SaveDialog(ctx, userID, d, s.now())
	}
}

func (s *Service) ResetDialog(ctx context.Context, userID int64) error {
	return s.SaveDialog(ctx, userID, domain.Dialog{})
}

func (s *Service) SaveNearby(userID int64, p domain.Point) string {
	ref := rand.Text()
	s.saveLocationSession(s.nearby, userID, domain.Dialog{DraftID: ref, Point: &p})
	return ref
}

func (s *Service) NearbyPoint(userID int64, ref string) (domain.Point, bool) {
	point, currentRef := s.CurrentNearby(userID)
	if currentRef == "" || currentRef != ref {
		return domain.Point{}, false
	}
	return point, true
}

func (s *Service) CurrentNearby(userID int64) (domain.Point, string) {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	session := s.nearby[userID]
	if session == nil || !s.now().Before(session.expiresAt) {
		return domain.Point{}, ""
	}
	return *session.dialog.Point, session.dialog.DraftID
}

func (s *Service) ClearNearby(userID int64) {
	s.clearLocationSession(s.nearby, userID)
}

func (s *Service) saveLocationSession(sessions map[int64]*locationSession, userID int64, d domain.Dialog) {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if prev := sessions[userID]; prev != nil {
		prev.timer.Stop()
	}
	session := &locationSession{dialog: d, expiresAt: s.now().Add(locationSessionTTL)}
	session.timer = time.AfterFunc(locationSessionTTL, func() {
		s.sessionMu.Lock()
		defer s.sessionMu.Unlock()
		if sessions[userID] == session {
			delete(sessions, userID)
		}
	})
	sessions[userID] = session
}

func (s *Service) clearLocationSession(sessions map[int64]*locationSession, userID int64) {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if session := sessions[userID]; session != nil {
		session.timer.Stop()
		delete(sessions, userID)
	}
}

func (s *Service) Delete(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	if err := s.repo.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("удаление данных пользователя: %w", err)
	}
	s.clearLocationSession(s.drafts, userID)
	s.ClearNearby(userID)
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

func (s *Service) SetPublicName(ctx context.Context, userID int64, enabled bool) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	if err := s.repo.SetPublicName(ctx, userID, enabled); err != nil {
		return fmt.Errorf("сохранение публичности имени: %w", err)
	}
	return nil
}

func (s *Service) ClaimBadgeNotifications(ctx context.Context, userID int64, badges []domain.Badge) ([]domain.Badge, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	var mask int16
	for _, badge := range badges {
		if badge < domain.BadgeCount {
			mask |= 1 << badge
		}
	}
	if mask == 0 {
		return nil, nil
	}
	claimed, err := s.repo.ClaimBadgeNotifications(ctx, userID, mask)
	if err != nil {
		return nil, err
	}
	var out []domain.Badge
	for badge := range domain.Badge(domain.BadgeCount) {
		if claimed&(1<<badge) != 0 {
			out = append(out, badge)
		}
	}
	return out, nil
}

func (s *Service) PrepareWidget(ctx context.Context, userID int64) (bool, bool, error) {
	if userID <= 0 {
		return false, false, fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	global, err := s.repo.GlobalWidgetMode(ctx)
	if err != nil {
		return false, false, err
	}
	switch global {
	case domain.WidgetModeOff:
		return false, false, nil
	case domain.WidgetModeOn:
		return true, false, nil
	}
	if s.IsAdmin(userID) {
		mode, err := s.repo.WidgetMode(ctx, userID)
		if err != nil {
			return false, false, err
		}
		if mode != domain.WidgetModeAuto {
			return mode == domain.WidgetModeOn, false, nil
		}
	}
	status, checkedAt, unseenFallback, webAppVersion, err := s.repo.WidgetState(ctx, userID)
	if err != nil {
		return false, false, err
	}
	if webAppVersion != "" && !WebAppVersionAtLeast(webAppVersion, 9, 6) {
		return false, false, nil
	}
	now := s.now()
	switch status {
	case domain.WidgetSupported:
		return true, false, nil
	case domain.WidgetUnsupported:
		if unseenFallback {
			return false, false, nil
		}
		if checkedAt != nil && now.Sub(*checkedAt) < widgetRecheckInterval {
			return false, false, nil
		}
		return true, true, nil
	default:
		if checkedAt != nil && now.Sub(*checkedAt) >= widgetProbeTimeout {
			if err := s.repo.SetWidgetState(ctx, userID, domain.WidgetUnsupported, &now, true); err != nil {
				return false, false, err
			}
			return false, false, nil
		}
		return true, true, nil
	}
}

func (s *Service) WidgetMode(ctx context.Context, userID int64) (domain.WidgetMode, error) {
	if !s.IsAdmin(userID) {
		return domain.WidgetModeAuto, ErrForbidden
	}
	return s.repo.WidgetMode(ctx, userID)
}

func (s *Service) WidgetAdminState(ctx context.Context, userID int64) (domain.WidgetAdminState, error) {
	if !s.IsAdmin(userID) {
		return domain.WidgetAdminState{}, ErrForbidden
	}
	mode, err := s.repo.WidgetMode(ctx, userID)
	if err != nil {
		return domain.WidgetAdminState{}, err
	}
	global, err := s.repo.GlobalWidgetMode(ctx)
	if err != nil {
		return domain.WidgetAdminState{}, err
	}
	_, _, unseenFallback, webAppVersion, err := s.repo.WidgetState(ctx, userID)
	if err != nil {
		return domain.WidgetAdminState{}, err
	}
	return domain.WidgetAdminState{
		Mode:           mode,
		GlobalMode:     global,
		WebAppVersion:  webAppVersion,
		UnseenFallback: unseenFallback,
	}, nil
}

func (s *Service) SetGlobalWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error {
	if !s.IsAdmin(userID) {
		return ErrForbidden
	}
	if mode != domain.WidgetModeOff && mode != domain.WidgetModeAuto && mode != domain.WidgetModeOn {
		return fmt.Errorf("%w: неизвестный режим виджетов", domain.ErrValidation)
	}
	return s.repo.SetGlobalWidgetMode(ctx, mode)
}

func (s *Service) SetWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error {
	if !s.IsAdmin(userID) {
		return ErrForbidden
	}
	if mode != domain.WidgetModeOff && mode != domain.WidgetModeAuto && mode != domain.WidgetModeOn {
		return fmt.Errorf("%w: неизвестный режим виджетов", domain.ErrValidation)
	}
	return s.repo.SetWidgetMode(ctx, userID, mode)
}

func (s *Service) ResetAdminWidgetCheck(ctx context.Context, userID int64) error {
	if !s.IsAdmin(userID) {
		return ErrForbidden
	}
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, nil, false)
}

func (s *Service) RecordWidgetProbe(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	status, checkedAt, unseenFallback, _, err := s.repo.WidgetState(ctx, userID)
	if err != nil || status == domain.WidgetSupported || unseenFallback || status == domain.WidgetUnknown && checkedAt != nil {
		return err
	}
	now := s.now()
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, &now, false)
}

func (s *Service) MarkWidgetSupported(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	now := s.now()
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetSupported, &now, false)
}

func (s *Service) MarkWidgetUnsupported(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	now := s.now()
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnsupported, &now, false)
}

func (s *Service) ResetWidgetProbe(ctx context.Context, userID int64) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	status, _, unseenFallback, _, err := s.repo.WidgetState(ctx, userID)
	if err != nil {
		return err
	}
	if status == domain.WidgetSupported || unseenFallback {
		return nil
	}
	return s.repo.SetWidgetState(ctx, userID, domain.WidgetUnknown, nil, false)
}

func (s *Service) RecordMiniAppOpen(ctx context.Context, userID int64, rawVersion string) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	version := sanitizeWebAppVersion(rawVersion)
	supported := version != "" && WebAppVersionAtLeast(version, 9, 6)
	resetUnseen := version == "" || supported
	return s.repo.RecordMiniAppOpen(ctx, userID, version, resetUnseen, supported)
}

func WebAppVersionAtLeast(raw string, majorMin, minorMin int) bool {
	major, minor, ok := parseMajorMinor(raw)
	if !ok {
		return false
	}
	return major > majorMin || (major == majorMin && minor >= minorMin)
}

func sanitizeWebAppVersion(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxWebAppVersionLen {
		return ""
	}
	parts := strings.Split(raw, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return ""
	}
	for _, p := range parts {
		if p == "" {
			return ""
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return ""
			}
		}
	}
	return raw
}

func parseMajorMinor(raw string) (int, int, bool) {
	clean := sanitizeWebAppVersion(raw)
	if clean == "" {
		return 0, 0, false
	}
	parts := strings.Split(clean, ".")
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, false
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, false
	}
	return major, minor, true
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	for utf8.RuneCountInString(s) > maxNameLen {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
