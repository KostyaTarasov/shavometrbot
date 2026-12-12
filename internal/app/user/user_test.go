package user

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type recordedEvent struct {
	userID int64
	event  string
	detail string
	flag   bool
	at     time.Time
}

type fakeRepo struct {
	saved            []domain.User
	lang             domain.Lang
	source           string
	dialog           domain.Dialog
	bounds           []time.Time
	widgetStatus     domain.WidgetStatus
	widgetAt         *time.Time
	unseenFallback   bool
	webAppVersion    string
	widgetMode       domain.WidgetMode
	widgetGlobalMode domain.WidgetMode
	deletedID        int64
	publicName       bool
	events           []recordedEvent
	eventErr         error
	purgedBefore     time.Time
}

func (f *fakeRepo) ClaimBadgeNotifications(_ context.Context, _ int64, mask int16) (int16, error) {
	return mask, nil
}

func (f *fakeRepo) WidgetState(context.Context, int64) (domain.WidgetStatus, *time.Time, bool, string, error) {
	return f.widgetStatus, f.widgetAt, f.unseenFallback, f.webAppVersion, nil
}

func (f *fakeRepo) SetWidgetState(_ context.Context, _ int64, status domain.WidgetStatus, checkedAt *time.Time, unseenFallback bool) error {
	f.widgetStatus = status
	f.widgetAt = checkedAt
	f.unseenFallback = unseenFallback
	return nil
}

func (f *fakeRepo) RecordMiniAppOpen(_ context.Context, _ int64, webAppVersion string, resetUnseen, resetOnVersionUpgrade bool) error {
	prevVersion := f.webAppVersion
	if webAppVersion != "" {
		f.webAppVersion = webAppVersion
	}
	if resetUnseen {
		shouldResetStatus := f.unseenFallback || (resetOnVersionUpgrade && prevVersion != webAppVersion)
		f.unseenFallback = false
		if shouldResetStatus && f.widgetStatus == domain.WidgetUnsupported {
			f.widgetStatus = domain.WidgetUnknown
			f.widgetAt = nil
		}
	}
	return nil
}

func (f *fakeRepo) WidgetMode(context.Context, int64) (domain.WidgetMode, error) {
	return f.widgetMode, nil
}

func (f *fakeRepo) SetWidgetMode(_ context.Context, _ int64, mode domain.WidgetMode) error {
	f.widgetMode = mode
	return nil
}

func (f *fakeRepo) GlobalWidgetMode(context.Context) (domain.WidgetMode, error) {
	return f.widgetGlobalMode, nil
}

func (f *fakeRepo) SetGlobalWidgetMode(_ context.Context, mode domain.WidgetMode) error {
	f.widgetGlobalMode = mode
	return nil
}

func (f *fakeRepo) RecordEvent(_ context.Context, userID int64, event, detail string, flag bool, now time.Time) error {
	if f.eventErr != nil {
		return f.eventErr
	}
	f.events = append(f.events, recordedEvent{userID: userID, event: event, detail: detail, flag: flag, at: now})
	return nil
}

func (f *fakeRepo) DeleteHistoryBefore(_ context.Context, before time.Time) error {
	f.purgedBefore = before
	return f.eventErr
}

func (f *fakeRepo) Stats(_ context.Context, today, weekStart, previousWeekStart time.Time) (domain.UserStats, error) {
	f.bounds = []time.Time{today, weekStart, previousWeekStart}
	return domain.UserStats{Total: 10}, nil
}

func (f *fakeRepo) UpsertUser(_ context.Context, u domain.User, lang domain.Lang, source string, _ time.Time) (domain.Lang, bool, error) {
	created := !slices.ContainsFunc(f.saved, func(prev domain.User) bool { return prev.ID == u.ID })
	f.saved = append(f.saved, u)
	f.lang = lang
	f.source = source
	return lang, created, nil
}

func (f *fakeRepo) User(context.Context, int64) (domain.User, bool, error) {
	if len(f.saved) == 0 {
		return domain.User{}, false, nil
	}
	return f.saved[len(f.saved)-1], true, nil
}

func (f *fakeRepo) UserLang(context.Context, int64) (domain.Lang, bool, error) {
	if f.lang == "" {
		return "", false, nil
	}
	return f.lang, true, nil
}

func (f *fakeRepo) SetUserLang(_ context.Context, _ int64, lang domain.Lang) error {
	f.lang = lang
	return nil
}

func (f *fakeRepo) Dialog(context.Context, int64) (domain.Dialog, error) {
	return f.dialog, nil
}

func (f *fakeRepo) SaveDialog(_ context.Context, _ int64, d domain.Dialog, _ time.Time) error {
	f.dialog = d
	return nil
}

func (f *fakeRepo) DeleteUser(_ context.Context, userID int64) error {
	f.deletedID = userID
	return nil
}

func (f *fakeRepo) AuthorProfile(context.Context, int64) (domain.AuthorProfile, error) {
	return domain.AuthorProfile{RatingsCount: 4, PioneeredCount: 2, PublicName: f.publicName}, nil
}

func (f *fakeRepo) SetPublicName(_ context.Context, _ int64, enabled bool) error {
	f.publicName = enabled
	return nil
}

func (f *fakeRepo) TogglePublicName(context.Context, int64) (bool, error) {
	f.publicName = !f.publicName
	return f.publicName, nil
}

func TestRegisterRejectsEmptyID(t *testing.T) {
	repo := &fakeRepo{}
	_, _, err := New(repo, nil).Register(context.Background(), domain.User{}, "")
	if !errors.Is(err, domain.ErrValidation) || len(repo.saved) != 0 {
		t.Fatalf("ожидалась ошибка валидации без сохранения, получено %v, %d", err, len(repo.saved))
	}
}

func TestRegisterTrimsClipsAndReportsNew(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, nil)
	long := strings.Repeat("ш", maxNameLen+10)
	_, created, err := svc.Register(context.Background(), domain.User{ID: 1, Username: " kostya ", FirstName: long}, "")
	if err != nil || !created {
		t.Fatalf("первая регистрация: created=%v, err=%v", created, err)
	}
	got := repo.saved[0]
	if got.Username != "kostya" || utf8.RuneCountInString(got.FirstName) != maxNameLen || !utf8.ValidString(got.FirstName) {
		t.Fatalf("неожиданный пользователь %+v", got)
	}
	_, created, err = svc.Register(context.Background(), domain.User{ID: 1, Username: "kostya"}, "")
	if err != nil || created {
		t.Fatalf("повторная регистрация: created=%v, err=%v", created, err)
	}
}

func TestRegisterSource(t *testing.T) {
	for _, tc := range []struct{ payload, want string }{
		{"src_tbilisi-1", "tbilisi-1"},
		{"src_" + strings.Repeat("a", 32), strings.Repeat("a", 32)},
		{"src_" + strings.Repeat("a", 33), ""},
		{"src_", ""},
		{"src_test <b>", ""},
		{"p_42", "share"},
		{"q_42", "qr_42"},
		{"q_0", ""},
		{"d_7", "share"},
		{"c_15", ""},
		{"p_0", ""},
		{"p_-1", ""},
		{"p_01", ""},
		{"p_abc", ""},
		{"other_campaign", ""},
		{"", ""},
	} {
		t.Run(tc.payload, func(t *testing.T) {
			repo := &fakeRepo{}
			if _, _, err := New(repo, nil).Register(t.Context(), domain.User{ID: 1}, tc.payload); err != nil {
				t.Fatal(err)
			}
			if repo.source != tc.want {
				t.Errorf("источник: %q, ожидался %q", repo.source, tc.want)
			}
		})
	}
}

func TestLanguageDetectionAndSwitch(t *testing.T) {
	for _, tc := range []struct {
		code string
		want domain.Lang
	}{
		{"", domain.LangRU},
		{"ru", domain.LangRU},
		{"de", domain.LangRU},
		{"en", domain.LangEN},
		{"en-US", domain.LangEN},
		{"ka", domain.LangKA},
		{"ka-GE", domain.LangKA},
	} {
		repo := &fakeRepo{}
		got, _, err := New(repo, nil).Register(t.Context(), domain.User{ID: 1, LanguageCode: tc.code}, "")
		if err != nil || got != tc.want {
			t.Fatalf("код %q: получено %q, %v", tc.code, got, err)
		}
	}
	repo := &fakeRepo{}
	svc := New(repo, nil)
	if _, err := svc.SetLang(t.Context(), 1, "de"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("неподдерживаемый язык: %v", err)
	}
	if got, err := svc.SetLang(t.Context(), 1, "ka"); err != nil || got != domain.LangKA || repo.lang != domain.LangKA {
		t.Fatalf("смена языка: %q, %v", got, err)
	}
	freshRepo := &fakeRepo{}
	freshSvc := New(freshRepo, nil)
	if got := freshSvc.ResolveLang(t.Context(), 99, "en-GB"); got != domain.LangEN || len(freshRepo.saved) != 0 {
		t.Fatalf("ожидалось определение языка без записи в БД: got=%q saved=%d", got, len(freshRepo.saved))
	}
	freshRepo.lang = domain.LangKA
	if got := freshSvc.ResolveLang(t.Context(), 99, "ru"); got != domain.LangKA {
		t.Fatalf("ожидался сохранённый язык существующего пользователя: got=%q", got)
	}
}

func TestCurrentNearbyKeepsOriginalExpiry(t *testing.T) {
	svc := New(&fakeRepo{}, nil)
	now := time.Now()
	svc.now = func() time.Time { return now }
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	ref := svc.SaveNearby(1, pt)
	t.Cleanup(func() { svc.ClearNearby(1) })

	now = now.Add(locationSessionTTL - time.Second)
	if point, got := svc.CurrentNearby(1); point != pt || got != ref {
		t.Fatalf("точка до истечения срока: %v, %q", point, got)
	}
	now = now.Add(time.Second)
	if _, got := svc.CurrentNearby(1); got != "" {
		t.Fatal("повторное использование продлило срок")
	}
	if _, ok := svc.NearbyPoint(1, ref); ok {
		t.Fatal("ссылка работает после истечения срока")
	}
}

func TestLocationSessions(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, nil)
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	if err := svc.SaveDialog(t.Context(), 1, domain.Dialog{Step: domain.StepPlaceName, Point: &pt}); err != nil {
		t.Fatal(err)
	}
	d, err := svc.Dialog(t.Context(), 1)
	if err != nil || d.Step != domain.StepPlaceName || d.Point == nil || *d.Point != pt {
		t.Fatalf("черновик: %+v, %v", d, err)
	}
	if d, err := New(repo, nil).Dialog(t.Context(), 1); err != nil || d.Step != domain.StepNone || d.Point != nil {
		t.Fatalf("черновик попал в хранилище: %+v, %v", d, err)
	}
	ref := svc.SaveNearby(1, pt)
	if p, ok := svc.NearbyPoint(1, ref); !ok || p != pt {
		t.Fatalf("сессия поиска недоступна владельцу: %v, %v", p, ok)
	}
	if _, ok := svc.NearbyPoint(2, ref); ok {
		t.Fatal("сессия доступна чужому пользователю")
	}
	if err := svc.ResetDialog(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	if d, err := svc.Dialog(t.Context(), 1); err != nil || d.Step != domain.StepNone || d.Point != nil {
		t.Fatalf("сброс черновика: %+v, %v", d, err)
	}
	svc.ClearNearby(1)
	if _, ok := svc.NearbyPoint(1, ref); ok {
		t.Fatal("точка осталась после очистки")
	}
	if err := svc.Delete(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация при удалении: %v", err)
	}
	if err := svc.Delete(t.Context(), 77); err != nil || repo.deletedID != 77 {
		t.Fatalf("удаление пользователя: id=%d, err=%v", repo.deletedID, err)
	}
	if _, err := svc.Profile(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация профиля: %v", err)
	}
	enabled, err := svc.TogglePublicName(t.Context(), 77)
	if err != nil || !enabled {
		t.Fatalf("включение имени первооткрывателя: %v, %v", enabled, err)
	}
	prof, err := svc.Profile(t.Context(), 77)
	if err != nil || !prof.PublicName || prof.PioneeredCount != 2 {
		t.Fatalf("профиль автора: %+v, %v", prof, err)
	}
}

func TestWidgetLifecycle(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, []int64{99})
	now := time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	use, probe, err := svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe || repo.widgetStatus != domain.WidgetUnknown || repo.widgetAt != nil {
		t.Fatalf("первая проверка виджета: use=%v probe=%v status=%d err=%v", use, probe, repo.widgetStatus, err)
	}
	now = now.Add(11 * time.Minute)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe || repo.widgetAt != nil {
		t.Fatalf("неотправленная проба не должна отключать виджет: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.RecordWidgetProbe(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	now = now.Add(9*time.Minute + 59*time.Second)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe || repo.unseenFallback {
		t.Fatalf("до истечения 10 минут проба ещё активна: use=%v probe=%v unseen=%v err=%v", use, probe, repo.unseenFallback, err)
	}
	now = now.Add(time.Second)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || use || probe || repo.widgetStatus != domain.WidgetUnsupported || !repo.unseenFallback {
		t.Fatalf("таймаут seen должен включить UnseenFallback: use=%v probe=%v status=%d unseen=%v err=%v", use, probe, repo.widgetStatus, repo.unseenFallback, err)
	}
	now = now.Add(31 * 24 * time.Hour)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || use || probe {
		t.Fatalf("UnseenFallback должен держаться до следующего открытия Mini App: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.ResetWidgetProbe(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || use || probe {
		t.Fatalf("/start не должен сбрасывать UnseenFallback без открытия Mini App: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.RecordMiniAppOpen(t.Context(), 1, "9.5"); err != nil {
		t.Fatal(err)
	}
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || use || probe || repo.webAppVersion != "9.5" {
		t.Fatalf("клиент с WebApp API < 9.6 не должен сбрасывать UnseenFallback: use=%v probe=%v ver=%q err=%v", use, probe, repo.webAppVersion, err)
	}
	if err := svc.RecordMiniAppOpen(t.Context(), 1, "9.6"); err != nil {
		t.Fatal(err)
	}
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe || repo.unseenFallback || repo.webAppVersion != "9.6" {
		t.Fatalf("открытие Mini App с версией 9.6 должно сбрасывать UnseenFallback: use=%v probe=%v unseen=%v ver=%q err=%v", use, probe, repo.unseenFallback, repo.webAppVersion, err)
	}
	if err := svc.MarkWidgetSupported(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || probe {
		t.Fatalf("подтверждённый клиент не должен слать seen повторно: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.MarkWidgetUnsupported(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	now = now.Add(24 * time.Hour)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || use || probe {
		t.Fatalf("повтор раньше 30 дней при явной неподдержке не должен включать виджет: use=%v probe=%v err=%v", use, probe, err)
	}
	now = now.Add(30 * 24 * time.Hour)
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe {
		t.Fatalf("перепроверка явной неподдержки через 30 дней: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.ResetWidgetProbe(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	use, probe, err = svc.PrepareWidget(t.Context(), 1)
	if err != nil || !use || !probe {
		t.Fatalf("сброс по /start должен снова проверить виджет: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.RecordWidgetProbe(t.Context(), 99); err != nil {
		t.Fatal(err)
	}
	now = now.Add(10 * time.Minute)
	_, _, _ = svc.PrepareWidget(t.Context(), 99)
	_ = svc.RecordMiniAppOpen(t.Context(), 99, "10.4")
	repo.unseenFallback = true
	state, err := svc.WidgetAdminState(t.Context(), 99)
	if err != nil || state.WebAppVersion != "10.4" || !state.UnseenFallback {
		t.Fatalf("неожиданное состояние админа: %+v, err=%v", state, err)
	}
	if err := svc.ResetAdminWidgetCheck(t.Context(), 99); err != nil {
		t.Fatal(err)
	}
	if repo.unseenFallback || repo.widgetStatus != domain.WidgetUnknown {
		t.Fatalf("ручной сброс админа должен очищать пробу: status=%d unseen=%v", repo.widgetStatus, repo.unseenFallback)
	}
}

func TestGlobalWidgetMode(t *testing.T) {
	repo := &fakeRepo{widgetGlobalMode: domain.WidgetModeOff, widgetStatus: domain.WidgetSupported, webAppVersion: "9.5"}
	svc := New(repo, []int64{99})

	for _, userID := range []int64{1, 99} {
		use, probe, err := svc.PrepareWidget(t.Context(), userID)
		if err != nil || use || probe {
			t.Fatalf("глобально выключенные виджеты: пользователь %d получил use=%v probe=%v err=%v", userID, use, probe, err)
		}
	}

	repo.widgetGlobalMode = domain.WidgetModeOn
	repo.widgetMode = domain.WidgetModeOff
	for _, userID := range []int64{1, 99} {
		use, probe, err := svc.PrepareWidget(t.Context(), userID)
		if err != nil || !use || probe {
			t.Fatalf("глобально включённые виджеты: пользователь %d получил use=%v probe=%v err=%v", userID, use, probe, err)
		}
	}

	if err := svc.SetGlobalWidgetMode(t.Context(), 1, domain.WidgetModeAuto); !errors.Is(err, ErrForbidden) {
		t.Fatalf("не-админ смог сменить глобальный режим: %v", err)
	}
	if err := svc.SetGlobalWidgetMode(t.Context(), 99, domain.WidgetMode(7)); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("неизвестный режим принят: %v", err)
	}
	if err := svc.SetGlobalWidgetMode(t.Context(), 99, domain.WidgetModeAuto); err != nil {
		t.Fatalf("админ не смог сменить глобальный режим: %v", err)
	}
	if repo.widgetGlobalMode != domain.WidgetModeAuto {
		t.Fatalf("глобальный режим не сохранён: %d", repo.widgetGlobalMode)
	}

	repo.widgetGlobalMode = domain.WidgetModeOn
	state, err := svc.WidgetAdminState(t.Context(), 99)
	if err != nil || state.GlobalMode != domain.WidgetModeOn {
		t.Fatalf("состояние админа: %+v, err=%v", state, err)
	}
}

func TestWebAppVersionAtLeast(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want bool
	}{
		{raw: "9.6", want: true},
		{raw: "9.6.1", want: true},
		{raw: "9.10", want: true},
		{raw: "10.0", want: true},
		{raw: "10.4", want: true},
		{raw: "9.5", want: false},
		{raw: "8.0", want: false},
		{raw: "bad", want: false},
		{raw: "", want: false},
	} {
		if got := WebAppVersionAtLeast(tc.raw, 9, 6); got != tc.want {
			t.Errorf("WebAppVersionAtLeast(%q, 9, 6) = %v, ожидалось %v", tc.raw, got, tc.want)
		}
	}
}

func TestMiniAppUpgradeResetsLegacyWidgetUnsupported(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	repo := &fakeRepo{widgetStatus: domain.WidgetUnsupported, widgetAt: &now}
	svc := New(repo, nil)
	svc.now = func() time.Time { return now }

	if err := svc.RecordMiniAppOpen(t.Context(), 1, ""); err != nil {
		t.Fatal(err)
	}
	if repo.widgetStatus != domain.WidgetUnsupported {
		t.Fatalf("пустая версия при старом -1 без UnseenFallback не должна сбрасывать статус: %d", repo.widgetStatus)
	}
	if err := svc.RecordMiniAppOpen(t.Context(), 1, "9.6"); err != nil {
		t.Fatal(err)
	}
	if use, probe, err := svc.PrepareWidget(t.Context(), 1); err != nil || !use || !probe {
		t.Fatalf("апгрейд версии до 9.6 должен сбросить старый -1 на пробу: use=%v probe=%v err=%v", use, probe, err)
	}
	if err := svc.MarkWidgetUnsupported(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordMiniAppOpen(t.Context(), 1, "9.6"); err != nil {
		t.Fatal(err)
	}
	if use, _, err := svc.PrepareWidget(t.Context(), 1); err != nil || use {
		t.Fatalf("повторное открытие той же версии 9.6 не должно сбрасывать явный отказ: use=%v err=%v", use, err)
	}
	if err := svc.RecordMiniAppOpen(t.Context(), 1, "10.4"); err != nil {
		t.Fatal(err)
	}
	if use, probe, err := svc.PrepareWidget(t.Context(), 1); err != nil || !use || !probe {
		t.Fatalf("повышение версии до 10.4 должно дать новую пробу: use=%v probe=%v err=%v", use, probe, err)
	}
}

func TestWidgetModeOverride(t *testing.T) {
	for _, tc := range []struct {
		name      string
		userID    int64
		mode      domain.WidgetMode
		wantUse   bool
		wantProbe bool
		wantErr   error
	}{
		{name: "админ: всегда текст", userID: 7, mode: domain.WidgetModeOff},
		{name: "админ: всегда виджет", userID: 7, mode: domain.WidgetModeOn, wantUse: true},
		{name: "админ: авто идёт через пробу", userID: 7, mode: domain.WidgetModeAuto, wantUse: true, wantProbe: true},
		{name: "не-админ не меняет режим", userID: 8, mode: domain.WidgetModeOff, wantUse: true, wantProbe: true, wantErr: ErrForbidden},
		{name: "неизвестный режим", userID: 7, mode: 5, wantUse: true, wantProbe: true, wantErr: domain.ErrValidation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{widgetStatus: domain.WidgetUnsupported}
			svc := New(repo, []int64{7})
			if err := svc.SetWidgetMode(t.Context(), tc.userID, tc.mode); !errors.Is(err, tc.wantErr) {
				t.Fatalf("SetWidgetMode: %v, ожидалось %v", err, tc.wantErr)
			}
			use, probe, err := svc.PrepareWidget(t.Context(), tc.userID)
			if err != nil || use != tc.wantUse || probe != tc.wantProbe {
				t.Fatalf("PrepareWidget: use=%v probe=%v err=%v", use, probe, err)
			}
		})
	}
	repo := &fakeRepo{widgetMode: domain.WidgetModeOff}
	svc := New(repo, nil)
	if use, _, err := svc.PrepareWidget(t.Context(), 7); err != nil || !use {
		t.Fatalf("режим бывшего админа не должен действовать: use=%v err=%v", use, err)
	}
}

func TestRecordEvent(t *testing.T) {
	now := time.Date(2026, 11, 13, 15, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		userID  int64
		event   string
		detail  string
		flag    bool
		repoErr error
		wantErr error
		want    *recordedEvent
	}{
		{
			name:   "user event",
			userID: 42,
			event:  " " + domain.EventRatingSaved + " ",
			detail: " widget ",
			flag:   true,
			want:   &recordedEvent{userID: 42, event: domain.EventRatingSaved, detail: "widget", flag: true, at: now},
		},
		{
			name:   "anonymous inline event",
			userID: 0,
			event:  domain.EventInlineChosen,
			detail: "place",
			want:   &recordedEvent{userID: 0, event: domain.EventInlineChosen, detail: "place", at: now},
		},
		{
			name:    "negative user id",
			userID:  -1,
			event:   domain.EventCardOpened,
			wantErr: domain.ErrValidation,
		},
		{
			name:    "empty event",
			userID:  1,
			event:   "   ",
			wantErr: domain.ErrValidation,
		},
		{
			name:    "repo failure",
			userID:  1,
			event:   domain.EventCardOpened,
			repoErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{eventErr: tc.repoErr}
			svc := New(repo, nil)
			svc.now = func() time.Time { return now }
			err := svc.RecordEvent(t.Context(), tc.userID, tc.event, tc.detail, tc.flag)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ошибка %v, ожидалась %v", err, tc.wantErr)
			}
			if tc.want == nil {
				if len(repo.events) != 0 {
					t.Fatalf("ожидалось 0 записей, получено %+v", repo.events)
				}
				return
			}
			if len(repo.events) != 1 || repo.events[0] != *tc.want {
				t.Fatalf("записано %+v, ожидалось %+v", repo.events, *tc.want)
			}
		})
	}
}

func TestPurgeHistory(t *testing.T) {
	now := time.Date(2026, 11, 15, 13, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		repoErr error
	}{
		{name: "удаляет историю старше 30 дней"},
		{name: "возвращает ошибку хранилища", repoErr: errors.New("db down")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepo{eventErr: tc.repoErr}
			svc := New(repo, nil)
			svc.now = func() time.Time { return now }
			err := svc.PurgeHistory(t.Context())
			if !errors.Is(err, tc.repoErr) {
				t.Fatalf("ошибка очистки: %v", err)
			}
			if want := now.AddDate(0, 0, -30); !repo.purgedBefore.Equal(want) {
				t.Fatalf("граница очистки: %s, ожидалась %s", repo.purgedBefore, want)
			}
		})
	}
}

func TestParseAdminIDs(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want []int64
		err  bool
	}{
		{raw: " 1, 42 ", want: []int64{1, 42}},
		{raw: ""},
		{raw: "0", err: true},
		{raw: "1,-3", err: true},
		{raw: "1,", err: true},
		{raw: "abc", err: true},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := ParseAdminIDs(tc.raw)
			if (err != nil) != tc.err || !slices.Equal(got, tc.want) {
				t.Errorf("Telegram ID: %v, ошибка: %v", got, err)
			}
		})
	}
	for _, tc := range []struct {
		raw  string
		want string
		err  bool
	}{
		{raw: "", want: "shavometrbot"},
		{raw: " @My_Bot123 ", want: "My_Bot123"},
		{raw: "ab", err: true},
		{raw: "1botname", err: true},
		{raw: "bad-name", err: true},
	} {
		got, err := ParseBotUsername(tc.raw)
		if (err != nil) != tc.err || got != tc.want {
			t.Errorf("ParseBotUsername(%q) = (%q, %v), want (%q, err=%v)", tc.raw, got, err, tc.want, tc.err)
		}
	}
}

func TestStats(t *testing.T) {
	zone := time.FixedZone("Tbilisi", 4*60*60)
	for _, tc := range []struct {
		id      int64
		wantErr error
	}{
		{id: 42},
		{id: 12, wantErr: ErrForbidden},
	} {
		repo := &fakeRepo{}
		svc := New(repo, []int64{42})
		svc.now = func() time.Time { return time.Date(2026, 11, 12, 1, 15, 0, 0, zone) }
		stats, err := svc.Stats(t.Context(), tc.id)
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("пользователь %d: %v", tc.id, err)
		}
		if tc.wantErr != nil {
			if len(repo.bounds) != 0 || stats.Total != 0 {
				t.Fatal("пользователь без доступа получил статистику")
			}
			continue
		}
		want := []time.Time{
			time.Date(2026, 11, 12, 0, 0, 0, 0, zone),
			time.Date(2026, 11, 6, 0, 0, 0, 0, zone),
			time.Date(2026, 10, 30, 0, 0, 0, 0, zone),
		}
		if stats.Total != 10 || !slices.Equal(repo.bounds, want) {
			t.Fatalf("неверный отчёт или границы: %+v, %v", stats, repo.bounds)
		}
	}
}
