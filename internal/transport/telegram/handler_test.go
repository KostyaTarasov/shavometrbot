package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type apiCall struct {
	method string
	body   map[string]any
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type fakeBotServer struct {
	mu              sync.Mutex
	calls           []apiCall
	rejectTgTime    bool
	widgetErrStatus int
	widgetErrDesc   string
	bot             *bot.Bot
}

func newFakeBotServer(t *testing.T) *fakeBotServer {
	t.Helper()
	fb := &fakeBotServer{}
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body := map[string]any{}
			ct := r.Header.Get("Content-Type")
			if strings.HasPrefix(ct, "multipart/form-data") {
				if err := r.ParseMultipartForm(1 << 20); err == nil && r.MultipartForm != nil {
					for k, vals := range r.MultipartForm.Value {
						if len(vals) > 0 {
							body[k] = vals[0]
						}
					}
				}
			} else if r.Body != nil {
				raw, _ := io.ReadAll(r.Body)
				_ = json.Unmarshal(raw, &body)
			}
			parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
			method := parts[len(parts)-1]
			fb.mu.Lock()
			fb.calls = append(fb.calls, apiCall{method: method, body: body})
			rejectTg := fb.rejectTgTime
			wStatus := fb.widgetErrStatus
			wDesc := fb.widgetErrDesc
			fb.mu.Unlock()
			if method == "sendWidget" && wStatus != 0 {
				return &http.Response{
					StatusCode: wStatus,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewBufferString(`{"ok":false,"error_code":` + jsonNumber(wStatus) + `,"description":` + jsonQuote(wDesc) + `}`)),
				}, nil
			}
			if rejectTg {
				textField, _ := body["text"].(string)
				capField, _ := body["caption"].(string)
				if strings.Contains(textField, "<tg-time") || strings.Contains(capField, "<tg-time") {
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(bytes.NewBufferString(`{"ok":false,"error_code":400,"description":"Bad Request: Unsupported start tag tg-time"}`)),
					}, nil
				}
			}
			resp := `{"ok":true,"result":true}`
			if strings.HasPrefix(method, "send") || strings.HasPrefix(method, "editMessage") {
				resp = `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(resp)),
			}, nil
		}),
	}
	b, err := bot.New("12345:TEST_TOKEN", bot.WithSkipGetMe(), bot.WithHTTPClient(time.Second, client))
	if err != nil {
		t.Fatal(err)
	}
	fb.bot = b
	return fb
}

func (fb *fakeBotServer) listCalls() []apiCall {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	out := make([]apiCall, len(fb.calls))
	copy(out, fb.calls)
	return out
}

func jsonNumber(v int) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

type recordedEvent struct {
	userID int64
	event  string
	detail string
	flag   bool
}

type stubUsers struct {
	Users
	lang              domain.Lang
	payload           string
	registerCalls     int
	dialog            domain.Dialog
	useWidget         bool
	probe             bool
	markedUnsupported int
	admin             bool
	adminIDs          []int64
	deletedID         int64
	publicName        bool
	events            []recordedEvent
	stats             domain.UserStats
}

func (s *stubUsers) Register(_ context.Context, _ domain.User, payload string) (domain.Lang, bool, error) {
	s.registerCalls++
	s.payload = payload
	created := s.registerCalls == 1
	if s.lang == "" {
		return domain.LangRU, created, nil
	}
	return s.lang, created, nil
}

func (s *stubUsers) RecordEvent(_ context.Context, userID int64, event, detail string, flag bool) error {
	s.events = append(s.events, recordedEvent{userID: userID, event: event, detail: detail, flag: flag})
	return nil
}

func (s *stubUsers) Stats(context.Context, int64) (domain.UserStats, error) {
	return s.stats, nil
}

func (s *stubUsers) ResolveLang(_ context.Context, _ int64, code string) domain.Lang {
	if s.lang != "" {
		return s.lang
	}
	return domain.DetectLang(code)
}

func (s *stubUsers) Dialog(context.Context, int64) (domain.Dialog, error) {
	return s.dialog, nil
}

func (s *stubUsers) SaveDialog(_ context.Context, _ int64, d domain.Dialog) error {
	s.dialog = d
	return nil
}

func (s *stubUsers) ResetDialog(context.Context, int64) error {
	s.dialog = domain.Dialog{LastPoint: s.dialog.LastPoint}
	return nil
}

func (s *stubUsers) Delete(_ context.Context, userID int64) error {
	s.deletedID = userID
	return nil
}

func (s *stubUsers) PrepareWidget(context.Context, int64) (bool, bool, error) {
	return s.useWidget, s.probe, nil
}

func (s *stubUsers) ResetWidgetProbe(context.Context, int64) error {
	return nil
}

func (s *stubUsers) MarkWidgetSupported(context.Context, int64) error {
	return nil
}

func (s *stubUsers) MarkWidgetUnsupported(context.Context, int64) error {
	s.markedUnsupported++
	return nil
}

func (s *stubUsers) IsAdmin(userID int64) bool {
	if s.admin {
		return true
	}
	for _, id := range s.adminIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func (s *stubUsers) AdminIDs() []int64 {
	return s.adminIDs
}

func (s *stubUsers) Profile(context.Context, int64) (domain.AuthorProfile, error) {
	return domain.AuthorProfile{RatingsCount: 3, PioneeredCount: 1, SavedCount: 1, PublicName: s.publicName}, nil
}

func (s *stubUsers) TogglePublicName(context.Context, int64) (bool, error) {
	s.publicName = !s.publicName
	return s.publicName, nil
}

type stubCatalog struct {
	Catalog
	places          []domain.Place
	similar         []domain.Place
	dishes          []domain.Dish
	locatedCity     domain.City
	addressUserID   int64
	addressErr      error
	nearbyCity      string
	nearbyErr       error
	locateUserCalls int
	query           string
	inlineLoc       *domain.Point
	saved           map[int64]bool
	placeScores     map[int64]domain.Score
	dishScores      map[int64]domain.Score
	hiddenPlaces    []int64
	unhiddenPlaces  []int64
	reportedIDs     []int64
	reportReasons   []domain.ReportReason
	autoHideReport  bool
	userRatings     []domain.UserRating
}

func (c *stubCatalog) ReportPlace(_ context.Context, _, placeID int64, reason domain.ReportReason) (domain.Place, bool, error) {
	c.reportedIDs = append(c.reportedIDs, placeID)
	c.reportReasons = append(c.reportReasons, reason)
	for _, p := range c.places {
		if p.ID == placeID {
			return p, c.autoHideReport && reason == domain.ReportClosed, nil
		}
	}
	return domain.Place{}, false, domain.ErrNotFound
}

func (c *stubCatalog) ReportDish(_ context.Context, _, dishID int64, reason domain.ReportReason) (domain.Dish, error) {
	c.reportedIDs = append(c.reportedIDs, dishID)
	c.reportReasons = append(c.reportReasons, reason)
	for _, d := range c.dishes {
		if d.ID == dishID {
			return d, nil
		}
	}
	return domain.Dish{}, domain.ErrNotFound
}

func (c *stubCatalog) SavePlaceReview(context.Context, int64, int64, string, string) error {
	return nil
}

func (c *stubCatalog) HidePlace(_ context.Context, placeID int64) error {
	c.hiddenPlaces = append(c.hiddenPlaces, placeID)
	return nil
}

func (c *stubCatalog) UnhidePlace(_ context.Context, placeID int64) error {
	c.unhiddenPlaces = append(c.unhiddenPlaces, placeID)
	return nil
}

func (c *stubCatalog) UserPlaceScore(_ context.Context, _, placeID int64) (domain.Score, error) {
	return c.placeScores[placeID], nil
}

func (c *stubCatalog) UserDishScore(_ context.Context, _, dishID int64) (domain.Score, error) {
	return c.dishScores[dishID], nil
}

func (c *stubCatalog) CanRate(context.Context, int64, int64) error {
	return nil
}

func (c *stubCatalog) RatePlace(_ context.Context, _, placeID int64, score domain.Score) error {
	if c.placeScores == nil {
		c.placeScores = map[int64]domain.Score{}
	}
	c.placeScores[placeID] = score
	return nil
}

func (c *stubCatalog) RateDish(_ context.Context, _, dishID int64, score domain.Score) error {
	if c.dishScores == nil {
		c.dishScores = map[int64]domain.Score{}
	}
	c.dishScores[dishID] = score
	return nil
}

func (c *stubCatalog) UserRatings(context.Context, int64) ([]domain.UserRating, error) {
	return c.userRatings, nil
}

func (c *stubCatalog) ToggleSavedPlace(_ context.Context, _, placeID int64) (bool, error) {
	if c.saved == nil {
		c.saved = map[int64]bool{}
	}
	if c.saved[placeID] {
		delete(c.saved, placeID)
		return false, nil
	}
	c.saved[placeID] = true
	return true, nil
}

func (c *stubCatalog) IsPlaceSaved(_ context.Context, _, placeID int64) (bool, error) {
	return c.saved[placeID], nil
}

func (c *stubCatalog) SavedPlaces(context.Context, int64) ([]domain.Place, error) {
	var out []domain.Place
	for _, p := range c.places {
		if c.saved[p.ID] {
			out = append(out, p)
		}
	}
	return out, nil
}

func (c *stubCatalog) Search(_ context.Context, _ int64, query string) ([]domain.Place, []domain.Dish, error) {
	c.query = query
	return c.places, c.dishes, nil
}

func (c *stubCatalog) InlineSearch(_ context.Context, _ int64, query string, loc *domain.Point) ([]domain.Place, []domain.Dish, error) {
	c.query = query
	c.inlineLoc = loc
	return c.places, c.dishes, nil
}

func (c *stubCatalog) Place(_ context.Context, id int64) (domain.Place, []domain.Dish, error) {
	for _, p := range c.places {
		if p.ID == id {
			return p, c.dishes, nil
		}
	}
	return domain.Place{}, nil, domain.ErrNotFound
}

func (c *stubCatalog) Dish(_ context.Context, id int64) (domain.Dish, error) {
	for _, d := range c.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return domain.Dish{}, domain.ErrNotFound
}

func (c *stubCatalog) UpdateDishPrice(_ context.Context, _, dishID int64, price string) error {
	m, err := domain.ParseMoney(price, domain.Country{Code: "GE", Currency: "GEL", Digits: 2})
	if err != nil {
		return err
	}
	now := time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)
	for i := range c.dishes {
		if c.dishes[i].ID == dishID {
			c.dishes[i].Price = &m
			c.dishes[i].PriceUpdatedAt = &now
			return nil
		}
	}
	return domain.ErrNotFound
}

func (c *stubCatalog) PrepareDish(_ context.Context, placeID int64, name string) (string, *domain.Dish, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "", nil, domain.ValidationError(domain.ErrNameEmpty)
	}
	if utf8.RuneCountInString(name) > 100 {
		return "", nil, domain.ValidationError(domain.ErrNameTooLong)
	}
	for _, d := range c.dishes {
		if d.PlaceID == placeID && strings.EqualFold(d.Name, name) {
			found := d
			return name, &found, nil
		}
	}
	return name, nil, nil
}

func (c *stubCatalog) Cities(context.Context) ([]domain.CityStat, error) {
	return []domain.CityStat{{City: domain.City{ID: 1, Name: "Тбилиси", CountryCode: "GE"}, Places: 3}}, nil
}

func (c *stubCatalog) City(_ context.Context, id int64) (domain.City, error) {
	if id == 1 {
		return domain.City{ID: 1, Name: "Тбилиси", CountryCode: "GE"}, nil
	}
	return domain.City{}, domain.ErrNotFound
}

func (c *stubCatalog) FindAddress(_ context.Context, userID int64, _ string) (domain.Point, domain.City, error) {
	c.addressUserID = userID
	if c.addressErr != nil {
		return domain.Point{}, domain.City{}, c.addressErr
	}
	return domain.Point{Lat: 41.7, Lon: 44.8}, domain.City{ID: 1, Name: "Тбилиси"}, nil
}

func (c *stubCatalog) Nearby(context.Context, int64, domain.Point) ([]domain.Place, bool, string, error) {
	return c.places, false, c.nearbyCity, c.nearbyErr
}

func (c *stubCatalog) LocateUser(context.Context, int64, domain.Point) (domain.City, error) {
	c.locateUserCalls++
	if c.locatedCity.ID != 0 {
		return c.locatedCity, nil
	}
	return domain.City{ID: 1, Name: "Тбилиси", CountryCode: "GE"}, nil
}

func (c *stubCatalog) SimilarPlaces(_ context.Context, _ int64, name, _ string, _ *domain.Point) ([]domain.Place, error) {
	if c.similar != nil {
		return c.similar, nil
	}
	var out []domain.Place
	for _, p := range c.places {
		if strings.Contains(strings.ToLower(p.Name), strings.ToLower(name)) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (c *stubCatalog) AddPlace(_ context.Context, _, cityID int64, name, address string, p *domain.Point) (int64, error) {
	id := int64(len(c.places) + 1)
	c.places = append(c.places, domain.Place{ID: id, CityID: cityID, CityName: "Тбилиси", Name: name, Address: address, Point: p})
	return id, nil
}

func (c *stubCatalog) CityTop(_ context.Context, cityID int64) (domain.City, []domain.Place, error) {
	return domain.City{ID: cityID, Name: "Тбилиси", CountryCode: "GE"}, c.places, nil
}

func (c *stubCatalog) CityPlacesPage(_ context.Context, _ int64, _ bool, page int) ([]domain.Place, int, int, error) {
	return c.places, page, len(c.places), nil
}

func (c *stubCatalog) CityDishesPage(_ context.Context, _ int64, _ bool, page int) ([]domain.Dish, int, int, error) {
	return c.dishes, page, len(c.dishes), nil
}

func TestHandlerDeepLinkStart(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityName: "Тбилиси"}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithUsername("shavometrbot")

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/start p_5",
		},
	})
	calls := fb.listCalls()
	if users.payload != "p_5" || len(calls) != 2 || !strings.Contains(calls[0].body["text"].(string), "Шаурма №1") || calls[1].body["text"] != tr(domain.LangRU).deepLinkMenuHint || calls[1].body["reply_markup"] == nil {
		t.Fatalf("ожидалось открытие карточки и отправка главного меню по ссылке: payload=%q calls=%+v", users.payload, calls)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/start p_999",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 3 || calls[2].body["text"] != tr(domain.LangRU).welcomeText || calls[2].body["reply_markup"] == nil {
		t.Fatalf("для скрытого заведения ожидалось приветствие с главным меню: %+v", calls)
	}
}

func TestSetupProfileAndCommands(t *testing.T) {
	for lang, loc := range locales {
		if n := utf8.RuneCountInString(loc.botName); n == 0 || n > 64 {
			t.Errorf("%s: длина имени %d вне 1..64", lang, n)
		}
		if n := utf8.RuneCountInString(loc.botShortDesc); n == 0 || n > 120 {
			t.Errorf("%s: длина короткого описания %d вне 1..120", lang, n)
		}
		if n := utf8.RuneCountInString(loc.botDesc); n == 0 || n > 512 {
			t.Errorf("%s: длина описания %d вне 1..512", lang, n)
		}
	}
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangEN}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.SetupProfile(t.Context(), fb.bot)
	setupCalls := fb.listCalls()
	if len(setupCalls) != 16 {
		t.Fatalf("ожидалось 16 вызовов настройки профиля и команд, получено %d", len(setupCalls))
	}

	for _, cmd := range []string{"/help", "/nearby", "/top", "/add@shavometrbot"} {
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From: &models.User{ID: 10},
				Text: cmd,
			},
		})
	}
	allCalls := fb.listCalls()
	if len(allCalls) != 20 || users.dialog.Step != domain.StepPlaceWhere {
		t.Fatalf("неожиданная обработка команд: calls=%d step=%q", len(allCalls), users.dialog.Step)
	}
}

func TestChatActionVenueAndPlaceholders(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangRU,
		dialog: domain.Dialog{Step: domain.StepPlaceWhere},
	}
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	cat := &stubCatalog{
		places: []domain.Place{
			{ID: 1, Name: "С адресом", CityName: "Тбилиси", Address: "Руставели, 1", Point: &pt},
			{ID: 2, Name: "Только точка", CityName: "Тбилиси", Point: &pt},
		},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Тбилиси, Руставели 1",
		},
	})
	calls := fb.listCalls()
	if cat.addressUserID != 10 || len(calls) != 2 || calls[0].method != "sendChatAction" || calls[0].body["action"] != "find_location" || calls[1].method != "sendMessage" {
		t.Fatalf("ожидался sendChatAction и передача userID перед поиском адреса: userID=%d calls=%+v", cat.addressUserID, calls)
	}
	markupRaw, _ := json.Marshal(calls[1].body["reply_markup"])
	if !strings.Contains(string(markupRaw), tr(domain.LangRU).phPlaceName) {
		t.Fatalf("нет input_field_placeholder в клавиатуре шага: %s", string(markupRaw))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: tr(domain.LangRU).btnCancel,
		},
	})
	if users.dialog.Step != domain.StepNone {
		t.Fatalf("кнопка отмены не сбросила шаг: %+v", users.dialog)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q1", From: models.User{ID: 10}, Data: "loc:1"},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q2", From: models.User{ID: 10}, Data: "loc:2"},
	})
	calls = fb.listCalls()
	var methods []string
	for _, c := range calls {
		methods = append(methods, c.method)
	}
	joined := strings.Join(methods, ",")
	if !strings.Contains(joined, "sendVenue") || !strings.Contains(joined, "sendLocation") {
		t.Fatalf("ожидались вызовы sendVenue и sendLocation: %s", joined)
	}
}

func TestHandlerSendPhotoCoverCard(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{{
			ID:       7,
			Name:     "Шаурма с фото",
			CityName: "Тбилиси",
			Reviews:  []domain.Review{{UserID: 1, Author: "Костя", Score: 49, Text: "Супер", PhotoFileID: "file_abc"}},
		}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q1", From: models.User{ID: 10}, Data: "p:7"},
	})
	calls := fb.listCalls()
	if len(calls) != 2 || calls[1].method != "sendPhoto" || calls[1].body["photo"] != "file_abc" {
		t.Fatalf("ожидалась отправка карточки с фото обложкой: %+v", calls)
	}
}

func TestHandlerDuplicateCheckWhenAddingPlace(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangRU,
		dialog: domain.Dialog{Step: domain.StepPlaceName, City: domain.City{ID: 1, Name: "Тбилиси"}},
	}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 1, CityID: 1, CityName: "Тбилиси", Name: "Шаурма у Гиви", Distance: 60}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Шаурма",
		},
	})
	if users.dialog.Step != domain.StepConfirmPlace || users.dialog.PlaceName != "Шаурма" || len(cat.places) != 1 {
		t.Fatalf("ожидался шаг подтверждения дубля без сохранения: dialog=%+v places=%d", users.dialog, len(cat.places))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q_new", From: models.User{ID: 10}, Data: "apf"},
	})
	if len(cat.places) != 2 || cat.places[1].Name != "Шаурма" || users.dialog.Step != domain.StepNone {
		t.Fatalf("ожидалось создание нового заведения после подтверждения: places=%+v step=%q", cat.places, users.dialog.Step)
	}
}

func TestHandlerPrivacyAndDeleteMe(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/privacy",
		},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/delete_me",
		},
	})
	if users.deletedID != 0 {
		t.Fatalf("данные не должны удаляться без подтверждения: deletedID=%d", users.deletedID)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q_del", From: models.User{ID: 10}, Data: "delok"},
	})
	if users.deletedID != 10 {
		t.Fatalf("ожидалось удаление данных пользователя 10, получено %d", users.deletedID)
	}
}

func TestHandlerFreeTextSearch(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 3, Name: "Мимино", CityName: "Тбилиси", Rating: domain.Rating{Score: 46, Count: 4}}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Мимино",
		},
	})
	calls := fb.listCalls()
	if cat.query != "Мимино" || len(calls) != 1 || calls[0].method != "sendMessage" {
		t.Fatalf("ожидался поиск и отправка сообщения: query=%q calls=%+v", cat.query, calls)
	}
	text, _ := calls[0].body["text"].(string)
	if !strings.Contains(text, "Мимино") {
		t.Fatalf("в ответе нет найденного заведения: %s", text)
	}
}

func TestHandlerListWidgetCityAndQueries(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangKA, useWidget: true, probe: true}
	price := domain.Money{Minor: 1400, Currency: "GEL", Digits: 2}
	cat := &stubCatalog{
		places: []domain.Place{
			{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "გლდანის შაურმა", Rating: domain.Rating{Score: 48, Count: 12}},
		},
		dishes: []domain.Dish{
			{ID: 9, PlaceID: 5, PlaceName: "გლდანის შაურმა", CityID: 1, CityName: "Тбилиси", Name: "საფირმო", Price: &price, Rating: domain.Rating{Score: 49, Count: 7}},
		},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "qc", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls := fb.listCalls()
	if len(calls) != 2 || calls[1].method != "sendWidget" {
		t.Fatalf("ожидалась отправка виджета списка города: %+v", calls)
	}
	chatData, _ := calls[1].body["chat_data"].(string)
	if len(chatData) == 0 || len(chatData) > 1024 {
		t.Fatalf("некорректный размер chat_data: %d", len(chatData))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{ID: "wq_tab", From: models.User{ID: 10}, Data: "l:c:1:d:1:0"},
	})
	calls = fb.listCalls()
	if len(calls) != 3 || calls[2].method != "answerWidgetQuery" {
		t.Fatalf("ожидался ответ answerWidgetQuery на смену вкладки: %+v", calls)
	}
	tabResp, _ := calls[2].body["data"].(string)
	if len(tabResp) > 1024 || !strings.Contains(tabResp, "საფირმო") {
		t.Fatalf("неожиданный ответ вкладки блюд: %s", tabResp)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{ID: "wq_open", From: models.User{ID: 10}, Data: "o:p:5"},
	})
	calls = fb.listCalls()
	if len(calls) != 5 || calls[3].method != "answerWidgetQuery" || calls[4].method != "sendMessage" {
		t.Fatalf("ожидался сначала answerWidgetQuery, затем обычная карточка заведения: %+v", calls)
	}

	users.useWidget = false
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "qc_old", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls = fb.listCalls()
	if len(calls) != 7 || calls[6].method != "sendMessage" {
		t.Fatalf("для старого клиента ожидался обычный sendMessage: %+v", calls)
	}
}

func TestHandlerSavedPlacesToggleAndList(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityName: "Тбилиси", Rating: domain.Rating{Score: 48, Count: 9}}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "q_sv",
			From: models.User{ID: 10},
			Data: "sv:5",
			Message: models.MaybeInaccessibleMessage{
				Type:    models.MaybeInaccessibleMessageTypeMessage,
				Message: &models.Message{ID: 42, Date: 1, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}},
			},
		},
	})
	calls := fb.listCalls()
	if len(calls) != 2 || calls[0].method != "answerCallbackQuery" || calls[1].method != "editMessageReplyMarkup" {
		t.Fatalf("ожидались answerCallbackQuery и editMessageReplyMarkup: %+v", calls)
	}
	markupRaw, _ := json.Marshal(calls[1].body["reply_markup"])
	if !strings.Contains(string(markupRaw), tr(domain.LangRU).btnSavedPlace) {
		t.Fatalf("кнопка не переключилась в сохранённое состояние: %s", string(markupRaw))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/saved",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 3 || !strings.Contains(calls[2].body["text"].(string), "Шаурма №1") {
		t.Fatalf("ожидался список сохранённых заведений: %+v", calls)
	}
}

func TestHandlerProfileAndUserRatings(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		userRatings: []domain.UserRating{{Place: true, ID: 5, Name: "Шаурма №1", Context: "Тбилиси", Score: 48}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/me",
		},
	})
	calls := fb.listCalls()
	if len(calls) != 1 || !strings.Contains(calls[0].body["text"].(string), "выключено") {
		t.Fatalf("ожидался профиль с выключенным именем первооткрывателя: %+v", calls)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "q_pub",
			From: models.User{ID: 10},
			Data: "pubname",
			Message: models.MaybeInaccessibleMessage{
				Type:    models.MaybeInaccessibleMessageTypeMessage,
				Message: &models.Message{ID: 55, Date: 1, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}},
			},
		},
	})
	calls = fb.listCalls()
	if len(calls) != 3 || calls[2].method != "editMessageText" || !strings.Contains(calls[2].body["text"].(string), "включено") {
		t.Fatalf("ожидалось обновление профиля с включённым именем: %+v", calls)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q_myr", From: models.User{ID: 10}, Data: "myr"},
	})
	calls = fb.listCalls()
	if len(calls) != 5 || !strings.Contains(calls[4].body["text"].(string), "Шаурма №1") {
		t.Fatalf("ожидался список оценок автора: %+v", calls)
	}
}

func TestHandlerInlineQuery(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	price := domain.Money{Minor: 1400, Currency: "GEL", Digits: 2}
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	cat := &stubCatalog{
		places: []domain.Place{{
			ID:       5,
			Name:     "Шаурма <№1>",
			CityName: "Тбилиси",
			Address:  "Руставели 1",
			Point:    &pt,
			Distance: 350,
			Rating:   domain.Rating{Score: 48, Count: 9},
		}},
		dishes: []domain.Dish{{
			ID:        9,
			PlaceID:   5,
			PlaceName: "Шаурма <№1>",
			CityName:  "Тбилиси",
			Name:      "Сырная",
			Price:     &price,
			Rating:    domain.Rating{Score: 49, Count: 4},
		}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithUsername("shavometrbot")

	h.Handle(t.Context(), fb.bot, &models.Update{
		InlineQuery: &models.InlineQuery{
			ID:       "iq_1",
			From:     &models.User{ID: 10, LanguageCode: "ru"},
			Query:    "Тбилиси",
			Location: &models.Location{Latitude: 41.7, Longitude: 44.8},
		},
	})
	calls := fb.listCalls()
	if len(calls) != 1 || calls[0].method != "answerInlineQuery" {
		t.Fatalf("ожидался вызов answerInlineQuery: %+v", calls)
	}
	if cat.query != "Тбилиси" || cat.inlineLoc == nil || users.registerCalls != 0 {
		t.Fatalf("неожиданные аргументы инлайн-поиска (регистрации быть не должно): query=%q loc=%+v registerCalls=%d", cat.query, cat.inlineLoc, users.registerCalls)
	}
	rawResults, _ := json.Marshal(calls[0].body["results"])
	if rawStr, ok := calls[0].body["results"].(string); ok {
		rawResults = []byte(rawStr)
	}
	var parsed []struct {
		Type                string `json:"type"`
		ID                  string `json:"id"`
		Title               string `json:"title"`
		Description         string `json:"description"`
		InputMessageContent struct {
			MessageText string `json:"message_text"`
			ParseMode   string `json:"parse_mode"`
		} `json:"input_message_content"`
		ReplyMarkup models.InlineKeyboardMarkup `json:"reply_markup"`
	}
	if err := json.Unmarshal(rawResults, &parsed); err != nil || len(parsed) != 2 {
		t.Fatalf("некорректный JSON результатов: len=%d err=%v raw=%s", len(parsed), err, string(rawResults))
	}
	if parsed[0].Type != "article" || !strings.Contains(parsed[0].InputMessageContent.MessageText, "Шаурма &lt;№1&gt;") ||
		parsed[0].ReplyMarkup.InlineKeyboard[0][0].URL != "https://t.me/shavometrbot?start=p_5" {
		t.Fatalf("неожиданная карточка заведения: %+v", parsed[0])
	}
	if parsed[1].Type != "article" || parsed[1].ReplyMarkup.InlineKeyboard[0][0].URL != "https://t.me/shavometrbot?start=d_9" {
		t.Fatalf("неожиданная карточка блюда: %+v", parsed[1])
	}

	cat.places, cat.dishes = nil, nil
	h.Handle(t.Context(), fb.bot, &models.Update{
		InlineQuery: &models.InlineQuery{
			ID:    "iq_empty",
			From:  &models.User{ID: 10, LanguageCode: "en"},
			Query: "несуществующее",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 2 || calls[1].method != "answerInlineQuery" {
		t.Fatalf("ожидался ответ answerInlineQuery на пустую выдачу: %+v", calls)
	}
	emptyRaw, _ := json.Marshal(calls[1].body["results"])
	if rawStr, ok := calls[1].body["results"].(string); ok {
		emptyRaw = []byte(rawStr)
	}
	if !strings.Contains(string(emptyRaw), `https://t.me/shavometrbot?start=src_inline`) {
		t.Fatalf("ожидалась карточка перехода в бота при пустой выдаче: %s", string(emptyRaw))
	}
}

func TestHandlerQRDeepLinkAndTgTimeFallback(t *testing.T) {
	fb := newFakeBotServer(t)
	fb.rejectTgTime = true
	users := &stubUsers{lang: domain.LangRU}
	ratedAt := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	cat := &stubCatalog{
		places: []domain.Place{{
			ID:          5,
			Name:        "Шаурма №5",
			CityName:    "Тбилиси",
			Rating:      domain.Rating{Score: 47, Count: 4},
			LastRatedAt: &ratedAt,
		}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/start q_5",
		},
	})
	calls := fb.listCalls()
	if users.payload != "q_5" || len(calls) < 2 {
		t.Fatalf("ожидался повтор отправки без tg-time по QR-ссылке: payload=%q calls=%+v", users.payload, calls)
	}
	retried, _ := calls[1].body["text"].(string)
	if strings.Contains(retried, "<tg-time") || !strings.Contains(retried, "13.11.2026") {
		t.Fatalf("ожидалась подстановка резервной даты без tg-time: %s", retried)
	}
}

func TestHandlerLocalizedValidationAndEarlyDishCheck(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangEN,
		dialog: domain.Dialog{Step: domain.StepPlaceScore, TargetID: 5},
	}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, Name: "Shawarma #1", CityID: 1, CityName: "Tbilisi"}},
		dishes: []domain.Dish{{ID: 17, PlaceID: 5, PlaceName: "Shawarma #1", Name: "Classic"}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10, LanguageCode: "en"},
			Text: "9",
		},
	})
	calls := fb.listCalls()
	if len(calls) != 1 || !strings.Contains(calls[0].body["text"].(string), tr(domain.LangEN).errScoreRange) {
		t.Fatalf("ожидалась локализованная ошибка оценки на EN: %+v", calls)
	}

	users.lang = domain.LangKA
	users.dialog = domain.Dialog{Step: domain.StepDishName, TargetID: 5}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10, LanguageCode: "ka"},
			Text: strings.Repeat("შ", 101),
		},
	})
	calls = fb.listCalls()
	if len(calls) != 2 || users.dialog.Step != domain.StepDishName || !strings.Contains(calls[1].body["text"].(string), tr(domain.LangKA).errNameTooLong) {
		t.Fatalf("ожидалась ошибка длины названия на KA без перехода к цене: step=%q calls=%+v", users.dialog.Step, calls)
	}

	users.lang = domain.LangRU
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10, LanguageCode: "ru"},
			Text: "  classic  ",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 3 || users.dialog.Step != domain.StepDishName {
		t.Fatalf("дубль блюда не должен переводить на шаг цены: step=%q calls=%+v", users.dialog.Step, calls)
	}
	rawMarkup, _ := json.Marshal(calls[2].body["reply_markup"])
	if !strings.Contains(string(rawMarkup), "dupd:17") {
		t.Fatalf("ожидалась кнопка перехода к существующему блюду dupd:17: %s", string(rawMarkup))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_dupd",
			From: models.User{ID: 10, LanguageCode: "ru"},
			Data: "dupd:17",
		},
	})
	if users.dialog.Step != domain.StepNone {
		t.Fatalf("после открытия существующего блюда диалог должен сбрасываться: %q", users.dialog.Step)
	}
}

func TestHandlerRatingShowsMyScoreAndSinglePostRatingMessage(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	cat := &stubCatalog{
		places:      []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси", Rating: domain.Rating{Score: 46, Count: 4}}},
		dishes:      []domain.Dish{{ID: 17, PlaceID: 5, PlaceName: "Шаурма №1", CityID: 1, CityName: "Тбилиси", Name: "Классика"}},
		placeScores: map[int64]domain.Score{5: 44},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_rp",
			From: models.User{ID: 10},
			Data: "rp:5",
		},
	})
	calls := fb.listCalls()
	if len(calls) != 2 || calls[1].method != "sendWidget" {
		t.Fatalf("ожидался sendWidget оценки: %+v", calls)
	}
	chatData, _ := calls[1].body["chat_data"].(string)
	if !strings.Contains(chatData, `"m":44`) {
		t.Fatalf("виджет должен открываться с существующей оценкой пользователя m=44: %s", chatData)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{
			ID:        "wq_rate",
			From:      models.User{ID: 10},
			Chat:      &models.Chat{ID: 10, Type: models.ChatTypePrivate},
			MessageID: 1,
			Data:      "r:p:5:48",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 5 || calls[2].method != "answerWidgetQuery" || calls[3].method != "editMessageWidgetData" || calls[4].method != "sendMessage" {
		t.Fatalf("после оценки из виджета должно уходить ровно одно компактное сообщение без дублирующей карточки: %+v", calls)
	}
	rawMarkup, _ := json.Marshal(calls[4].body["reply_markup"])
	if !strings.Contains(string(rawMarkup), "rd:17") || !strings.Contains(string(rawMarkup), "rvp:5") || !strings.Contains(string(rawMarkup), "p:5") {
		t.Fatalf("в сообщении после оценки заведения ожидались кнопки блюда, отзыва и возврата к карточке: %s", string(rawMarkup))
	}
}

func TestHandlerModerationLoopNotificationsAndConfirmHide(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:     domain.LangRU,
		adminIDs: []int64{900},
	}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_rep_ask",
			From: models.User{ID: 10},
			Data: "fgp:5",
		},
	})
	calls := fb.listCalls()
	if len(calls) != 2 || calls[1].method != "sendMessage" || calls[1].body["chat_id"] != "10" {
		t.Fatalf("ожидался выбор причины жалобы для пользователя 10: %+v", calls)
	}
	pickerMarkup, _ := json.Marshal(calls[1].body["reply_markup"])
	for _, want := range []string{"fgp:5:closed", "fgp:5:duplicate", "fgp:5:wrong_info", "fgp:5:inappropriate"} {
		if !strings.Contains(string(pickerMarkup), want) {
			t.Fatalf("в выборе причины ожидалась кнопка %s: %s", want, string(pickerMarkup))
		}
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_rep_send",
			From: models.User{ID: 10},
			Data: "fgp:5:duplicate",
		},
	})
	calls = fb.listCalls()
	if len(calls) != 5 || calls[4].method != "sendMessage" || calls[4].body["chat_id"] != "900" || !strings.Contains(calls[4].body["text"].(string), tr(domain.LangRU).btnReportDuplicate) {
		t.Fatalf("ожидалось уведомление администратору 900 о жалобе с причиной: %+v", calls)
	}

	cat.autoHideReport = true
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_rep_closed",
			From: models.User{ID: 10},
			Data: "fgp:5:closed",
		},
	})
	calls = fb.listCalls()
	userAutoHide := calls[len(calls)-2]
	adminAutoHide := calls[len(calls)-1]
	if userAutoHide.body["text"] != tr(domain.LangRU).reportAutoHiddenText {
		t.Fatalf("ожидалось сообщение об автоскрытии пользователю: %+v", userAutoHide)
	}
	autoHideMarkup, _ := json.Marshal(adminAutoHide.body["reply_markup"])
	if adminAutoHide.body["chat_id"] != "900" || !strings.Contains(string(autoHideMarkup), "unhp:5") {
		t.Fatalf("ожидалось уведомление админу об автоскрытии с кнопкой unhp:5: %+v (%s)", adminAutoHide, string(autoHideMarkup))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_unhp",
			From: models.User{ID: 900},
			Data: "unhp:5",
		},
	})
	if len(cat.unhiddenPlaces) != 1 || cat.unhiddenPlaces[0] != 5 {
		t.Fatalf("нажатие unhp:5 админом должно восстанавливать заведение: %+v", cat.unhiddenPlaces)
	}

	users.dialog = domain.Dialog{Step: domain.StepPlaceName, City: domain.City{ID: 1, Name: "Тбилиси"}}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Новое место",
		},
	})
	calls = fb.listCalls()
	last := calls[len(calls)-1]
	if last.body["chat_id"] != "900" || !strings.Contains(last.body["text"].(string), "Новое место") {
		t.Fatalf("ожидалось уведомление администратору 900 о новом заведении: %+v", last)
	}

	users.dialog = domain.Dialog{Step: domain.StepPlaceReview, TargetID: 5}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:    models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:    &models.User{ID: 10},
			Caption: "Свежая",
			Photo:   []models.PhotoSize{{FileID: "ph_new"}},
		},
	})
	calls = fb.listCalls()
	last = calls[len(calls)-1]
	if last.body["chat_id"] != "900" || !strings.Contains(last.body["text"].(string), "Шаурма №1") {
		t.Fatalf("ожидалось уведомление администратору 900 о новом фото в отзыве: %+v", last)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_hpask",
			From: models.User{ID: 900},
			Data: "hpask:5",
		},
	})
	if len(cat.hiddenPlaces) != 0 {
		t.Fatalf("первое нажатие скрытия должно запрашивать подтверждение, а не скрывать сразу: %+v", cat.hiddenPlaces)
	}
	calls = fb.listCalls()
	confirmMarkup, _ := json.Marshal(calls[len(calls)-1].body["reply_markup"])
	if !strings.Contains(string(confirmMarkup), "hp:5") {
		t.Fatalf("в подтверждении скрытия ожидалась кнопка hp:5: %s", string(confirmMarkup))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_hp",
			From: models.User{ID: 900},
			Data: "hp:5",
		},
	})
	if len(cat.hiddenPlaces) != 1 || cat.hiddenPlaces[0] != 5 {
		t.Fatalf("второе нажатие hp:5 должно скрывать заведение: %+v", cat.hiddenPlaces)
	}
}

func TestHandlerWidgetCompactButtonsAndSelectiveUnsupportedMark(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true, probe: false}
	cat := &stubCatalog{
		places: []domain.Place{
			{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Шаурма №1", Rating: domain.Rating{Score: 48, Count: 12}},
		},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_sup", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls := fb.listCalls()
	supMarkup, _ := calls[1].body["reply_markup"].(string)
	if strings.Contains(supMarkup, "p:5") || !strings.Contains(supMarkup, "cities") {
		t.Fatalf("для подтверждённого клиента под виджетом списка должны оставаться только компактные кнопки без списка мест: %s", supMarkup)
	}

	users.probe = true
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_probe", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls = fb.listCalls()
	probeMarkup, _ := calls[3].body["reply_markup"].(string)
	if !strings.Contains(probeMarkup, "p:5") {
		t.Fatalf("при пробе виджета под ним должны сохраняться кнопки мест: %s", probeMarkup)
	}

	fb.mu.Lock()
	fb.widgetErrStatus = http.StatusBadRequest
	fb.widgetErrDesc = "Bad Request: can't parse entities"
	fb.mu.Unlock()
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_html_err", From: models.User{ID: 10}, Data: "c:1"},
	})
	if users.markedUnsupported != 0 {
		t.Fatalf("ошибка HTML не должна помечать клиент как неподдерживаемый: %d", users.markedUnsupported)
	}

	fb.mu.Lock()
	fb.widgetErrStatus = http.StatusBadRequest
	fb.widgetErrDesc = "Bad Request: INPUT_MEDIA_WIDGET_NOT_ALLOWED"
	fb.mu.Unlock()
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_not_allowed", From: models.User{ID: 10}, Data: "c:1"},
	})
	if users.markedUnsupported != 1 {
		t.Fatalf("явная неподдержка виджета должна помечать клиент как неподдерживаемый: %d", users.markedUnsupported)
	}
}

func TestHandlerMergeSimilarDishesCapConfirmCityAndAlbumReview(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, admin: true}
	var manyDishes []domain.Dish
	for i := 1; i <= 12; i++ {
		manyDishes = append(manyDishes, domain.Dish{
			ID:      int64(100 + i),
			PlaceID: 5,
			Name:    "Блюдо " + jsonNumber(i),
		})
	}
	cat := &stubCatalog{
		places:  []domain.Place{{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Шаурма №1"}, {ID: 6, CityID: 1, CityName: "Тбилиси", Name: "Лидер топа"}},
		similar: []domain.Place{{ID: 99, CityID: 1, CityName: "Тбилиси", Name: "OSM Дубль вне топа"}},
		dishes:  manyDishes,
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_p", From: models.User{ID: 10}, Data: "p:5"},
	})
	calls := fb.listCalls()
	cardText, _ := calls[1].body["text"].(string)
	cardMarkup, _ := json.Marshal(calls[1].body["reply_markup"])
	if strings.Contains(cardText, "Блюдо 11") || !strings.Contains(string(cardMarkup), "pd:5:0") {
		t.Fatalf("карточка должна показывать не более 10 блюд и кнопку Все блюда (12): text=%s markup=%s", cardText, string(cardMarkup))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_pd1", From: models.User{ID: 10}, Data: "pd:5:1"},
	})
	calls = fb.listCalls()
	pageText, _ := calls[len(calls)-1].body["text"].(string)
	if !strings.Contains(pageText, "11. Блюдо 11") || !strings.Contains(pageText, "12. Блюдо 12") {
		t.Fatalf("вторая страница всех блюд должна содержать блюда 11 и 12: %s", pageText)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_mp", From: models.User{ID: 10}, Data: "mp:5"},
	})
	calls = fb.listCalls()
	mergeMarkup, _ := json.Marshal(calls[len(calls)-1].body["reply_markup"])
	idxSimilar := strings.Index(string(mergeMarkup), "mto:5:99")
	idxTop := strings.Index(string(mergeMarkup), "mto:5:6")
	if idxSimilar < 0 || idxTop < 0 || idxSimilar > idxTop {
		t.Fatalf("похожее место из SimilarPlaces должно идти первым в списке объединения: %s", string(mergeMarkup))
	}

	users.dialog = domain.Dialog{
		Step:      domain.StepConfirmCity,
		City:      domain.City{ID: 1, Name: "Тбилиси"},
		TargetID:  5,
		DishName:  "Шаурма №1",
		RatePlace: true,
	}
	cat.locatedCity = domain.City{ID: 2, Name: "Мцхета", CountryCode: "GE"}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:     &models.User{ID: 10},
			Location: &models.Location{Latitude: 41.84, Longitude: 44.72},
		},
	})
	if users.dialog.Step != domain.StepConfirmCity || users.dialog.TargetID != 5 {
		t.Fatalf("при несовпадении города шаг подтверждения оценки должен сохраняться: %+v", users.dialog)
	}

	cat.locatedCity = domain.City{ID: 1, Name: "Тбилиси", CountryCode: "GE"}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:     &models.User{ID: 10},
			Location: &models.Location{Latitude: 41.71, Longitude: 44.82},
		},
	})
	if users.dialog.Step != domain.StepPlaceScore || users.dialog.TargetID != 5 {
		t.Fatalf("после повторной отправки нужного города должен открыться шаг оценки: %+v", users.dialog)
	}

	users.dialog = domain.Dialog{Step: domain.StepPlaceReview, TargetID: 5}
	beforeAlbum := len(fb.listCalls())
	for i, fileID := range []string{"alb_1", "alb_2", "alb_3"} {
		capText := ""
		if i == 0 {
			capText = "Сочная!"
		}
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat:         models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From:         &models.User{ID: 10},
				MediaGroupID: "group_77",
				Caption:      capText,
				Photo:        []models.PhotoSize{{FileID: fileID}},
			},
		})
	}
	afterAlbum := fb.listCalls()[beforeAlbum:]
	for _, call := range afterAlbum {
		if txt, _ := call.body["text"].(string); txt == tr(domain.LangRU).helpText {
			t.Fatalf("последующие фото альбома не должны вызывать helpText: %+v", afterAlbum)
		}
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_up", From: models.User{ID: 10}, Data: "up:101"},
	})
	if users.dialog.Step != domain.StepDishPriceUpdate || users.dialog.TargetID != 101 {
		t.Fatalf("ожидался шаг обновления цены блюда 101: %+v", users.dialog)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "16.50",
		},
	})
	calls = fb.listCalls()
	updatedCardText, _ := calls[len(calls)-1].body["text"].(string)
	if !strings.Contains(updatedCardText, "16.50") || !strings.Contains(updatedCardText, "Цена обновлена") {
		t.Fatalf("карточка блюда после обновления цены должна содержать новую цену и дату обновления: %s", updatedCardText)
	}
}

func TestHandlerNearbyEmptyUsesNearbyCityAndAddressCityFallback(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{nearbyCity: "Батуми", addressErr: domain.ErrNotFound}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:     &models.User{ID: 10},
			Location: &models.Location{Latitude: 41.64, Longitude: 41.63},
		},
	})
	calls := fb.listCalls()
	if cat.locateUserCalls != 0 {
		t.Fatalf("повторного вызова LocateUser быть не должно, получено %d", cat.locateUserCalls)
	}
	if len(calls) != 2 || calls[0].method != "sendChatAction" || calls[1].method != "sendMessage" || !strings.Contains(calls[1].body["text"].(string), "Батуми") {
		t.Fatalf("ожидалось сообщение пустого поиска рядом с городом Батуми: %+v", calls)
	}

	users.dialog = domain.Dialog{Step: domain.StepPlaceWhere}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "  Руставели   999 ",
		},
	})
	calls = fb.listCalls()
	fallbackCall := calls[len(calls)-1]
	fallbackMarkup, _ := json.Marshal(fallbackCall.body["reply_markup"])
	if users.dialog.Step != domain.StepPlaceWhere || users.dialog.Address != "Руставели 999" || !strings.Contains(string(fallbackMarkup), "addc:1") {
		t.Fatalf("при неудаче адреса должны предлагаться известные города с сохранением адреса: dialog=%+v markup=%s", users.dialog, string(fallbackMarkup))
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_addc", From: models.User{ID: 10}, Data: "addc:1"},
	})
	if users.dialog.Step != domain.StepPlaceName || users.dialog.City.ID != 1 || users.dialog.Address != "Руставели 999" {
		t.Fatalf("выбор города кнопкой должен переводить к названию заведения с сохранённым адресом: %+v", users.dialog)
	}
	calls = fb.listCalls()
	askNameText, _ := calls[len(calls)-1].body["text"].(string)
	if !strings.Contains(askNameText, "Тбилиси, Руставели 999") {
		t.Fatalf("вопрос названия должен показывать выбранный город и адрес: %s", askNameText)
	}
}

func TestHandlerAnalyticsEventsAndStats(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:  domain.LangRU,
		admin: true,
		stats: domain.UserStats{
			Total:          12,
			Retained7:      3,
			PreviousNew7:   5,
			InlineChosen7:  4,
			DeepLinks7:     6,
			DeepLinksNew7:  2,
			RatingsWidget7: 7,
		},
	}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Глдани"}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/start p_5",
		},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		ChosenInlineResult: &models.ChosenInlineResult{
			ResultID: "d_42",
			From:     models.User{ID: 999},
		},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Глдани",
		},
	})
	cat.places = nil
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Несуществующая",
		},
	})
	cat.places = []domain.Place{{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Глдани"}}
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_rp_fb", From: models.User{ID: 10}, Data: "rp:5"},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_rate", From: models.User{ID: 10}, Data: "sp:5:5"},
	})
	users.useWidget = true
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_rp_w", From: models.User{ID: 10}, Data: "rp:5"},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{ID: "wq_seen", From: models.User{ID: 10}, Data: "seen"},
	})

	wantEvents := []recordedEvent{
		{userID: 10, event: domain.EventDeepLinkOpened, detail: "p", flag: true},
		{userID: 10, event: domain.EventCardOpened, detail: "place", flag: false},
		{userID: 0, event: domain.EventInlineChosen, detail: "dish", flag: false},
		{userID: 10, event: domain.EventCatalogSearch, detail: "", flag: false},
		{userID: 10, event: domain.EventCatalogSearch, detail: "", flag: true},
		{userID: 10, event: domain.EventWidgetFallback, detail: "unsupported", flag: false},
		{userID: 10, event: domain.EventRatingSaved, detail: "button", flag: false},
		{userID: 10, event: domain.EventWidgetSent, detail: "", flag: false},
		{userID: 10, event: domain.EventWidgetSeen, detail: "", flag: false},
	}
	if len(users.events) != len(wantEvents) {
		t.Fatalf("записано событий %d (%+v), ожидалось %d (%+v)", len(users.events), users.events, len(wantEvents), wantEvents)
	}
	for i, w := range wantEvents {
		if users.events[i] != w {
			t.Errorf("событие [%d] = %+v, ожидалось %+v", i, users.events[i], w)
		}
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/stats",
		},
	})
	calls := fb.listCalls()
	statsReply, _ := calls[len(calls)-1].body["text"].(string)
	if !strings.Contains(statsReply, "3/5 (60%)") || !strings.Contains(statsReply, "инлайн: 4") {
		t.Fatalf("ответ /stats не содержит расширенную аналитику: %s", statsReply)
	}
}
