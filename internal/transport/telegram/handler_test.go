package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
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
	mu                 sync.Mutex
	calls              []apiCall
	rejectTgTime       bool
	widgetErrStatus    int
	widgetErrDesc      string
	editTextStatus     int
	editTextErrDesc    string
	editCaptionStatus  int
	editCaptionErrDesc string
	sendPhotoFileID    string
	sendPhotoWait      bool
	sendPhotoErrFn     func(map[string]any) string
	myNames            map[string]string // имена, которые отдаёт getMyName, по коду языка
	bot                *bot.Bot
}

func newFakeBotServer(t *testing.T) *fakeBotServer {
	t.Helper()
	fb := &fakeBotServer{}
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			body := map[string]any{}
			ct := r.Header.Get("Content-Type")
			if strings.HasPrefix(ct, "multipart/form-data") {
				if err := r.ParseMultipartForm(2 << 20); err == nil && r.MultipartForm != nil {
					for k, vals := range r.MultipartForm.Value {
						if len(vals) > 0 {
							body[k] = vals[0]
						}
					}
					for k, files := range r.MultipartForm.File {
						if len(files) > 0 {
							body[k+"_filename"] = files[0].Filename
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
			editStatus := fb.editTextStatus
			editTextErr := fb.editTextErrDesc
			editCapStatus := fb.editCaptionStatus
			editCapErr := fb.editCaptionErrDesc
			photoFileID := fb.sendPhotoFileID
			photoWait := fb.sendPhotoWait
			photoErrFn := fb.sendPhotoErrFn
			langCode, _ := body["language_code"].(string)
			myName := fb.myNames[langCode]
			fb.mu.Unlock()
			if method == "sendPhoto" && photoWait {
				<-r.Context().Done()
				return nil, r.Context().Err()
			}
			if method == "sendPhoto" && photoErrFn != nil {
				if desc := photoErrFn(body); desc != "" {
					return &http.Response{
						StatusCode: http.StatusBadRequest,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"ok":false,"error_code":400,"description":` + jsonQuote(desc) + `}`)),
					}, nil
				}
			}
			if method == "sendWidget" && wStatus != 0 {
				return &http.Response{
					StatusCode: wStatus,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewBufferString(`{"ok":false,"error_code":` + jsonNumber(wStatus) + `,"description":` + jsonQuote(wDesc) + `}`)),
				}, nil
			}
			if method == "editMessageText" && editTextErr != "" {
				if editStatus == 0 {
					editStatus = http.StatusBadRequest
				}
				return &http.Response{
					StatusCode: editStatus,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"ok":false,"error_code":` + jsonNumber(editStatus) + `,"description":` + jsonQuote(editTextErr) + `}`)),
				}, nil
			}
			if method == "editMessageCaption" && editCapErr != "" {
				if editCapStatus == 0 {
					editCapStatus = http.StatusBadRequest
				}
				return &http.Response{
					StatusCode: editCapStatus,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"ok":false,"error_code":` + jsonNumber(editCapStatus) + `,"description":` + jsonQuote(editCapErr) + `}`)),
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
			if method == "getMyName" {
				resp = `{"ok":true,"result":{"name":` + jsonQuote(myName) + `}}`
			}
			if strings.HasPrefix(method, "send") || strings.HasPrefix(method, "editMessage") {
				if method == "sendPhoto" && photoFileID != "" {
					resp = `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"},"photo":[{"file_id":` + jsonQuote(photoFileID) + `,"file_unique_id":"u1","width":1024,"height":1024}]}}`
				} else {
					resp = `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`
				}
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
	lang                   domain.Lang
	payload                string
	registerCalls          int
	dialog                 domain.Dialog
	nearbyOwner            int64
	nearbyPoint            domain.Point
	useWidget              bool
	probe                  bool
	resetWidgetProbeCalls  int
	markedUnsupported      int
	admin                  bool
	adminIDs               []int64
	deletedID              int64
	publicName             bool
	profileFn              func() domain.AuthorProfile
	notifiedBadges         []domain.Badge
	events                 []recordedEvent
	stats                  domain.UserStats
	widgetMode             domain.WidgetMode
	widgetGlobalMode       domain.WidgetMode
	webAppVersion          string
	unseenFallback         bool
	resetAdminWidgetChecks int
}

func (s *stubUsers) WidgetAdminState(_ context.Context, userID int64) (domain.WidgetAdminState, error) {
	if !s.IsAdmin(userID) {
		return domain.WidgetAdminState{}, user.ErrForbidden
	}
	return domain.WidgetAdminState{
		Mode:           s.widgetMode,
		GlobalMode:     s.widgetGlobalMode,
		WebAppVersion:  s.webAppVersion,
		UnseenFallback: s.unseenFallback,
	}, nil
}

func (s *stubUsers) ResetAdminWidgetCheck(_ context.Context, userID int64) error {
	if !s.IsAdmin(userID) {
		return user.ErrForbidden
	}
	s.resetAdminWidgetChecks++
	s.unseenFallback = false
	return nil
}

func (s *stubUsers) SetWidgetMode(_ context.Context, userID int64, mode domain.WidgetMode) error {
	if !s.IsAdmin(userID) {
		return user.ErrForbidden
	}
	s.widgetMode = mode
	return nil
}

func (s *stubUsers) SetGlobalWidgetMode(_ context.Context, userID int64, mode domain.WidgetMode) error {
	if !s.IsAdmin(userID) {
		return user.ErrForbidden
	}
	s.widgetGlobalMode = mode
	return nil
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

func (s *stubUsers) SetLang(_ context.Context, _ int64, raw string) (domain.Lang, error) {
	lang, err := domain.ParseLang(raw)
	if err != nil {
		return "", err
	}
	s.lang = lang
	return lang, nil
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

func (s *stubCatalog) SetYandexReviewsURL(_ context.Context, userID, placeID int64, link string) error {
	s.yandexCalls = append(s.yandexCalls, [3]any{userID, placeID, link})
	return s.yandexErr
}

func (s *stubUsers) SaveNearby(userID int64, point domain.Point) string {
	s.nearbyOwner, s.nearbyPoint = userID, point
	return "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
}

func (s *stubUsers) CurrentNearby(userID int64) (domain.Point, string) {
	if userID != s.nearbyOwner {
		return domain.Point{}, ""
	}
	return s.nearbyPoint, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
}

func (s *stubUsers) NearbyPoint(userID int64, ref string) (domain.Point, bool) {
	return s.nearbyPoint, s.nearbyOwner == userID && ref == "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
}

func (s *stubUsers) ClearNearby(userID int64) {
	if s.nearbyOwner == userID {
		s.nearbyOwner, s.nearbyPoint = 0, domain.Point{}
	}
}

func (s *stubUsers) ResetDialog(context.Context, int64) error {
	s.dialog = domain.Dialog{}
	return nil
}

func (s *stubUsers) Delete(_ context.Context, userID int64) error {
	s.deletedID = userID
	return nil
}

func (s *stubUsers) PrepareWidget(context.Context, int64) (bool, bool, error) {
	return s.useWidget, s.probe, nil
}

func (s *stubUsers) RecordWidgetProbe(context.Context, int64) error {
	return nil
}

func (s *stubUsers) ResetWidgetProbe(context.Context, int64) error {
	s.resetWidgetProbeCalls++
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
	return slices.Contains(s.adminIDs, userID)
}

func (s *stubUsers) AdminIDs() []int64 {
	return s.adminIDs
}

func (s *stubUsers) Profile(context.Context, int64) (domain.AuthorProfile, error) {
	if s.profileFn != nil {
		return s.profileFn(), nil
	}
	return domain.AuthorProfile{RatingsCount: 3, PioneeredCount: 1, PublicName: s.publicName}, nil
}

func (s *stubUsers) ClaimBadgeNotifications(_ context.Context, _ int64, badges []domain.Badge) ([]domain.Badge, error) {
	unlocked := domain.NewBadges(s.notifiedBadges, badges)
	s.notifiedBadges = append(s.notifiedBadges, unlocked...)
	return unlocked, nil
}

func (s *stubUsers) TogglePublicName(context.Context, int64) (bool, error) {
	s.publicName = !s.publicName
	return s.publicName, nil
}

type stubCatalog struct {
	yandexCalls      [][3]any
	yandexErr        error
	cityHasMapPlaces bool
	preferred        int64
	Catalog
	places         []domain.Place
	mergedInto     map[int64]int64
	similar        []domain.Place
	dishes         []domain.Dish
	nearbyErr      error
	query          string
	inlineLoc      *domain.Point
	saved          map[int64]bool
	placeScores    map[int64]domain.Score
	dishScores     map[int64]domain.Score
	canRateErr     error
	hiddenPlaces   []int64
	unhiddenPlaces []int64
	reportedIDs    []int64
	photos         map[int64]string
	reviewTexts    map[int64]string
	reportReasons  []domain.ReportReason
	userRatings    []domain.UserRating
	randomPlaces   []domain.Place
	randomExclude  []int64
	randomErr      error
	reminders      map[int64]bool
	reminderMorn   bool
	dueReminders   []domain.RatingReminder
	foreignContent map[int64]bool
	deletedPlaces  []int64
	deletePlaceErr error
}

func (c *stubCatalog) HasForeignPlaceContent(_ context.Context, placeID, _ int64) (bool, error) {
	return c.foreignContent[placeID], nil
}

func (c *stubCatalog) DeletePlace(_ context.Context, userID, placeID int64) error {
	if c.deletePlaceErr != nil {
		return c.deletePlaceErr
	}
	for i, p := range c.places {
		if p.ID != placeID {
			continue
		}
		if p.CreatedBy != userID {
			return domain.ErrNotFound
		}
		c.places = append(c.places[:i], c.places[i+1:]...)
		c.deletedPlaces = append(c.deletedPlaces, placeID)
		return nil
	}
	return domain.ErrNotFound
}

func (c *stubCatalog) ReportPlace(_ context.Context, _, placeID int64, reason domain.ReportReason) (domain.Place, bool, error) {
	created := !slices.Contains(c.reportedIDs, placeID)
	c.reportedIDs = append(c.reportedIDs, placeID)
	c.reportReasons = append(c.reportReasons, reason)
	for _, p := range c.places {
		if p.ID == placeID {
			return p, created, nil
		}
	}
	return domain.Place{}, false, domain.ErrNotFound
}

func (c *stubCatalog) ReportDish(_ context.Context, _, dishID int64, reason domain.ReportReason) (domain.Dish, bool, error) {
	created := !slices.Contains(c.reportedIDs, dishID)
	c.reportedIDs = append(c.reportedIDs, dishID)
	c.reportReasons = append(c.reportReasons, reason)
	for _, d := range c.dishes {
		if d.ID == dishID {
			return d, created, nil
		}
	}
	return domain.Dish{}, false, domain.ErrNotFound
}

func (c *stubCatalog) SavePlaceReview(_ context.Context, _, placeID int64, review, photo string, _ bool) (bool, error) {
	if c.photos == nil {
		c.photos = map[int64]string{}
	}
	if c.reviewTexts == nil {
		c.reviewTexts = map[int64]string{}
	}
	fresh := photo != "" && c.photos[placeID] != photo
	if photo != "" {
		c.photos[placeID] = photo
	}
	c.reviewTexts[placeID] = review
	return fresh, nil
}

func (c *stubCatalog) SaveDishReview(_ context.Context, _, _ int64, _, photo string, _ bool) (bool, error) {
	return photo != "", nil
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

func (c *stubCatalog) CanRate(context.Context, int64) error {
	return c.canRateErr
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

func (c *stubCatalog) DeletePlaceRating(_ context.Context, _, placeID int64) error {
	if _, ok := c.placeScores[placeID]; !ok {
		return domain.ErrNotFound
	}
	delete(c.placeScores, placeID)
	return nil
}

func (c *stubCatalog) DeleteDishRating(_ context.Context, _, dishID int64) error {
	if _, ok := c.dishScores[dishID]; !ok {
		return domain.ErrNotFound
	}
	delete(c.dishScores, dishID)
	return nil
}

func (c *stubCatalog) UserRatings(context.Context, int64) ([]domain.UserRating, error) {
	return c.userRatings, nil
}

func (c *stubCatalog) RandomRatedPlaces(_ context.Context, _ int64, exclude []int64, limit int) ([]domain.Place, error) {
	if c.randomErr != nil {
		return nil, c.randomErr
	}
	c.randomExclude = append([]int64(nil), exclude...)
	out := make([]domain.Place, 0, limit)
	for _, p := range c.randomPlaces {
		if slices.Contains(exclude, p.ID) {
			continue
		}
		out = append(out, p)
		if len(out) == limit {
			break
		}
	}
	return out, nil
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

func (c *stubCatalog) SetRatingReminder(_ context.Context, _, placeID int64) (bool, error) {
	if c.reminders == nil {
		c.reminders = map[int64]bool{}
	}
	c.reminders[placeID] = true
	return c.reminderMorn, nil
}

func (c *stubCatalog) CancelRatingReminder(_ context.Context, _, placeID int64) error {
	delete(c.reminders, placeID)
	return nil
}

func (c *stubCatalog) DueRatingReminders(context.Context) ([]domain.RatingReminder, error) {
	out := c.dueReminders
	c.dueReminders = nil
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
	if target, ok := c.mergedInto[id]; ok {
		id = target
	}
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

func (c *stubCatalog) CitiesPage(context.Context, int, int) ([]domain.CityStat, int, int, error) {
	return []domain.CityStat{{ID: 1, Name: "Тбилиси", CountryCode: "GE", Places: 3}}, 0, 1, nil
}

func (c *stubCatalog) City(_ context.Context, id int64) (domain.City, error) {
	if id == 1 {
		return domain.City{ID: 1, Name: "Тбилиси", CountryCode: "GE", HasMapPlaces: c.cityHasMapPlaces}, nil
	}
	if id == 2 {
		return domain.City{ID: 2, Name: "Батуми", CountryCode: "GE", HasMapPlaces: c.cityHasMapPlaces}, nil
	}
	return domain.City{}, domain.ErrNotFound
}

func (c *stubCatalog) PreferredCity(context.Context, int64) (domain.City, error) {
	if c.preferred == 0 {
		return domain.City{}, nil
	}
	return c.City(context.Background(), c.preferred)
}

func (c *stubCatalog) SetPreferredCity(_ context.Context, _, id int64) error {
	c.preferred = id
	return nil
}

func (c *stubCatalog) FindCities(_ context.Context, query string) ([]domain.CityStat, error) {
	if !strings.Contains(strings.ToLower("Батуми"), strings.ToLower(query)) {
		return nil, nil
	}
	return []domain.CityStat{{ID: 2, Name: "Батуми", CountryCode: "GE"}}, nil
}

func (c *stubCatalog) Nearby(context.Context, domain.Point) ([]domain.Place, bool, error) {
	return c.places, false, c.nearbyErr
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
	return domain.City{ID: cityID, Name: "Тбилиси", CountryCode: "GE", HasMapPlaces: c.cityHasMapPlaces}, c.places, nil
}

func (c *stubCatalog) CityPlacesPage(_ context.Context, _ int64, _, _ bool, page int) ([]domain.Place, int, int, error) {
	start := min(page*catalog.ListPageSize, len(c.places))
	return c.places[start:min(start+catalog.ListPageSize, len(c.places))], page, len(c.places), nil
}

func (c *stubCatalog) CityDishesPage(_ context.Context, _ int64, _ bool, page int) ([]domain.Dish, int, int, error) {
	return c.dishes, page, len(c.dishes), nil
}

func TestEnglishLandingStartSwitchesLanguageAndShowsEnglishMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
		From: &models.User{ID: 10, LanguageCode: "ru"},
		Text: "/start src_site_en",
	}})
	calls := fb.listCalls()
	if users.payload != "src_site_en" || users.lang != domain.LangEN || len(calls) != 1 || calls[0].body["text"] != tr(domain.LangEN).welcomeText || calls[0].body["reply_markup"] == nil {
		t.Fatalf("expected English welcome and menu, got payload=%q lang=%q calls=%+v", users.payload, users.lang, calls)
	}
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
	if users.payload != "p_5" || users.resetWidgetProbeCalls != 0 || len(calls) != 2 || !strings.Contains(calls[0].body["text"].(string), "Шаурма №1") || calls[1].body["text"] != tr(domain.LangRU).deepLinkMenuHint || calls[1].body["reply_markup"] == nil {
		t.Fatalf("ожидалось открытие карточки и отправка главного меню по ссылке: payload=%q resetCalls=%d calls=%+v", users.payload, users.resetWidgetProbeCalls, calls)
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

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/start",
		},
	})
	if users.resetWidgetProbeCalls != 1 {
		t.Fatalf("обычный /start должен сбрасывать пробу виджета: resetCalls=%d", users.resetWidgetProbeCalls)
	}
}

func TestSetupProfileAndCommands(t *testing.T) {
	for lang, loc := range locales {
		if n := utf8.RuneCountInString(loc.botName); (n == 0 && lang != domain.LangRU) || n > 64 {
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
	if len(setupCalls) != 18 {
		t.Fatalf("ожидалось 18 вызовов настройки профиля и команд, получено %d", len(setupCalls))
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
	if len(allCalls) != 22 || users.dialog.Step != domain.StepPlaceCity {
		t.Fatalf("неожиданная обработка команд: calls=%d step=%q", len(allCalls), users.dialog.Step)
	}
}

func TestSetupProfileSetsNamesOnlyWhenChanged(t *testing.T) {
	setNames := func(names map[string]string) map[string]string {
		fb := newFakeBotServer(t)
		fb.myNames = names
		New(&stubUsers{lang: domain.LangEN}, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).SetupProfile(t.Context(), fb.bot)
		got := map[string]string{}
		for _, c := range fb.listCalls() {
			if c.method == "setMyName" {
				lc, _ := c.body["language_code"].(string)
				got[lc], _ = c.body["name"].(string)
			}
		}
		return got
	}

	if got := setNames(map[string]string{"": "Шавометр", "ru": "Шавометр", "en": tr(domain.LangEN).botName, "ka": tr(domain.LangKA).botName}); len(got) != 0 {
		t.Fatalf("setMyName не нужен, отправлено %v", got)
	}
	got := setNames(map[string]string{"": "Шавометр", "ru": "Шавометр: рейтинг шаурмы", "en": "old", "ka": tr(domain.LangKA).botName})
	if len(got) != 2 || got["ru"] != "" || got["en"] != tr(domain.LangEN).botName {
		t.Fatalf("ожидались ru (пустое) и en, отправлено %v", got)
	}
}

func TestBestOpensRememberedCity(t *testing.T) {
	if got := dominantCity([]domain.Place{{CityID: 2}, {CityID: 1}, {CityID: 1}}); got != 1 {
		t.Fatalf("dominantCity = %d, ожидался город 1", got)
	}
	if got := dominantCity(nil); got != 0 {
		t.Fatalf("без мест город не определяется, получено %d", got)
	}

	fb := newFakeBotServer(t)
	cat := &stubCatalog{places: []domain.Place{{ID: 1, Name: "Шаурма", CityID: 1}}}
	h := New(&stubUsers{lang: domain.LangRU}, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	send := func(text string) apiCall {
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10}, Text: text,
		}})
		calls := fb.listCalls()
		return calls[len(calls)-1]
	}
	msg := tr(domain.LangRU)
	if last := send(msg.btnTop); !strings.Contains(fmt.Sprint(last.body["reply_markup"]), "c:1") || strings.Contains(fmt.Sprint(last.body["text"]), "Тбилиси") {
		t.Fatalf("без города «Лучшие» должны открыть список городов: %+v", last)
	}
	send("/nearby")
	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10}, Location: &models.Location{Latitude: 41.7, Longitude: 44.8},
	}})
	if cat.preferred != 1 {
		t.Fatalf("поиск рядом не запомнил город найденных мест: %d", cat.preferred)
	}
	last := send(msg.btnTop)
	if !strings.Contains(fmt.Sprint(last.body["text"]), "Тбилиси") || strings.Contains(fmt.Sprint(last.body["reply_markup"]), "cities") {
		t.Fatalf("с запомненным городом «Лучшие» должны открыть его топ без кнопки другого города: %+v", last)
	}
}

func TestLoadNearbyViewRemembersCityOnlyForFirstSearch(t *testing.T) {
	tests := []struct {
		name      string
		preferred int64
		ref       string
		want      int64
	}{
		{"новый поиск без города", 0, "", 1},
		{"листание", 0, "ref", 0},
		{"город уже выбран", 2, "", 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cat := &stubCatalog{places: []domain.Place{{ID: 1, Name: "Шаурма", CityID: 1}}, preferred: tc.preferred}
			h := New(&stubUsers{lang: domain.LangRU}, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if _, err := h.loadNearbyView(t.Context(), 10, domain.LangRU, domain.Point{Lat: 41.7, Lon: 44.8}, tc.ref, true); err != nil {
				t.Fatal(err)
			}
			if cat.preferred != tc.want {
				t.Fatalf("город = %d, ожидался %d", cat.preferred, tc.want)
			}
		})
	}
}

func TestHandlerSearchVenueButtonsOpenPanelForClientsWithoutWidgets(t *testing.T) {
	cat := &stubCatalog{
		places: []domain.Place{{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Шаурма №1"}},
		dishes: []domain.Dish{{ID: 9, PlaceID: 5, Name: "Классическая"}},
	}
	searchMarkup := func(useWidget bool) string {
		fb := newFakeBotServer(t)
		users := &stubUsers{lang: domain.LangRU, useWidget: useWidget}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10}, Text: "Шаурма",
		}})
		calls := fb.listCalls()
		return fmt.Sprint(calls[len(calls)-1].body["reply_markup"])
	}

	plain := searchMarkup(false)
	for _, want := range []string{`"web_app"`, `place=5`, `dish=9`} {
		if !strings.Contains(plain, want) {
			t.Fatalf("в выдаче поиска без виджетов ожидалась кнопка панели с %s: %s", want, plain)
		}
	}
	if strings.Contains(plain, `"callback_data":"p:5"`) || strings.Contains(plain, `"callback_data":"d:9"`) {
		t.Fatalf("кнопки заведения и блюда без виджетов не должны быть callback-кнопками: %s", plain)
	}

	widget := searchMarkup(true)
	if !strings.Contains(widget, `"callback_data":"p:5"`) || !strings.Contains(widget, `"callback_data":"d:9"`) || strings.Contains(widget, `"web_app"`) {
		t.Fatalf("клиент с виджетом должен сохранить обычные кнопки выдачи: %s", widget)
	}
}

func TestPlaceAddressAndMap(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangRU,
		dialog: domain.Dialog{Step: domain.StepPlaceWhere, City: domain.City{ID: 1, Name: "Тбилиси"}},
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
	markupRaw, _ := json.Marshal(calls[0].body["reply_markup"])
	if !strings.Contains(string(markupRaw), tr(domain.LangRU).btnAddMenu) || strings.Contains(string(markupRaw), tr(domain.LangRU).btnCancel) {
		t.Fatalf("при вводе названия должно быть главное меню без «Отмены»: %s", string(markupRaw))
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
		dialog: domain.Dialog{Step: domain.StepPlaceWhere, City: domain.City{ID: 1, Name: "Тбилиси"}},
	}
	cat := &stubCatalog{
		places: []domain.Place{{ID: 1, CityID: 1, CityName: "Тбилиси", Name: "Шаурма у Гиви", Distance: 60}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "Руставели, 1",
		},
	})
	var nameStepFound bool
	for _, c := range fb.listCalls() {
		if c.method != "sendMessage" || !strings.Contains(fmt.Sprint(c.body["text"]), "Как называется заведение?") {
			continue
		}
		nameStepFound = true
		markup := fmt.Sprint(c.body["reply_markup"])
		if !strings.Contains(markup, tr(domain.LangRU).btnAddMenu) || strings.Contains(markup, tr(domain.LangRU).btnCancel) {
			t.Fatalf("при вводе названия должно быть главное меню без «Отмены»: %s", markup)
		}
	}
	if !nameStepFound {
		t.Fatal("нет сообщения с запросом названия")
	}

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
	beforePublish := len(fb.listCalls())

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q_new", From: models.User{ID: 10}, Data: "apf:" + users.dialog.DraftID},
	})
	if len(cat.places) != 2 || cat.places[1].Name != "Шаурма" || users.dialog.Step != domain.StepNone {
		t.Fatalf("ожидалось создание нового заведения после подтверждения: places=%+v step=%q", cat.places, users.dialog.Step)
	}
	for _, c := range fb.listCalls()[beforePublish:] {
		if strings.Contains(fmt.Sprint(c.body["reply_markup"]), `"keyboard"`) {
			t.Fatalf("после публикации клавиатура шага не должна перекрывать главное меню: %+v", c)
		}
	}
}

func TestCreatePlaceInlineCardRestoresMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangRU,
		dialog: domain.Dialog{Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"}, PlaceName: "Шаурма у Гиви", DraftID: "draft1"},
	}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q", From: models.User{ID: 10}, Data: "apf:" + users.dialog.DraftID},
	})
	var sent []apiCall
	for _, c := range fb.listCalls() {
		if c.method == "sendMessage" {
			sent = append(sent, c)
		}
	}
	if len(sent) != 1 || sent[0].method != "sendMessage" {
		t.Fatalf("после добавления места должно быть одно сообщение: %+v", sent)
	}
	text, _ := sent[0].body["text"].(string)
	for _, want := range []string{"Тбилиси", "Шаурма у Гиви", "пока без оценок", "Блюд пока нет", "поставь первую оценку"} {
		if !strings.Contains(text, want) {
			t.Fatalf("в сообщении нет %q: %s", want, text)
		}
	}
	markup, _ := sent[0].body["reply_markup"].(string)
	if strings.Contains(markup, "Оценить позже") || strings.Contains(markup, "Ещё") || strings.Contains(markup, "Открыть в панели") {
		t.Fatalf("в сообщении не должно быть лишних кнопок: %s", markup)
	}
	if users.dialog.Step != domain.StepNone {
		t.Fatalf("диалог не сброшен: %+v", users.dialog)
	}
}

func TestCreatePlaceWithWidgetTwoMessages(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:      domain.LangRU,
		useWidget: true,
		adminIDs:  []int64{900},
		dialog:    domain.Dialog{Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"}, PlaceName: "Шаурма у Гиви", DraftID: "draft1"},
	}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q", From: models.User{ID: 10}, Data: "apf:" + users.dialog.DraftID},
	})
	var sent []apiCall
	for _, c := range fb.listCalls() {
		if c.body["chat_id"] == "900" {
			t.Fatalf("новое заведение не должно уведомлять администратора: %+v", c)
		}
		if c.method == "sendMessage" {
			sent = append(sent, c)
		}
	}
	if len(sent) != 2 {
		t.Fatalf("с виджетом должно быть два сообщения: %+v", sent)
	}
	for _, c := range sent {
		if strings.Contains(fmt.Sprint(c.body["reply_markup"]), tr(domain.LangRU).btnModOpenPlace) {
			t.Fatalf("в сообщениях не должно быть кнопки «Открыть заведение»: %+v", c)
		}
	}
	firstText, _ := sent[0].body["text"].(string)
	if !strings.Contains(firstText, tr(domain.LangRU).placeSavedText) {
		t.Fatalf("первое сообщение должно быть «Заведение добавлено»: %s", firstText)
	}
	secondText, _ := sent[1].body["text"].(string)
	if !strings.Contains(secondText, "Шаурма у Гиви") || !strings.Contains(secondText, "Тбилиси") {
		t.Fatalf("второе сообщение — карточка места с городом и названием: %s", secondText)
	}
	if users.dialog.Step != domain.StepNone {
		t.Fatalf("диалог не сброшен: %+v", users.dialog)
	}
}

func TestHandlerAttachesChatPhotoToLastAddedPlace(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:   domain.LangRU,
		dialog: domain.Dialog{Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"}, PlaceName: "Тест", DraftID: "draft1"},
	}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "qadd", From: models.User{ID: 10}, Data: "apf:draft1"},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat:    models.Chat{ID: 10, Type: models.ChatTypePrivate},
		From:    &models.User{ID: 10},
		Photo:   []models.PhotoSize{{FileID: "ph_new"}},
		Caption: "Вкусно",
	}})
	var hint bool
	for _, c := range fb.listCalls() {
		if c.body["text"] == tr(domain.LangRU).photoForPlaceText {
			hint = true
		}
	}
	if !hint {
		t.Fatal("нет подсказки о прикреплении фото")
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "qrate", From: models.User{ID: 10}, Data: "spc:1:5"},
	})
	if cat.photos[1] != "ph_new" || cat.reviewTexts[1] != "Вкусно" {
		t.Fatalf("фото и отзыв не прикреплены к заведению: photos=%+v texts=%+v", cat.photos, cat.reviewTexts)
	}
}

func TestYandexReviewsErrorRestoresMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, admin: true, dialog: domain.Dialog{Step: domain.StepYandexReviews, TargetID: 1}}
	cat := &stubCatalog{yandexErr: fmt.Errorf("catalog down")}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10},
		Text: "https://yandex.ru/maps/org/shawarma/1/reviews/",
	}})

	if users.dialog.Step != domain.StepNone {
		t.Fatalf("шаг не сброшен после ошибки: %+v", users.dialog)
	}
	msg := tr(domain.LangRU)
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	if last.body["text"] != msg.internalErrorText {
		t.Fatalf("ожидалась ошибка: %+v", last)
	}
	if markup, _ := last.body["reply_markup"].(string); !strings.Contains(markup, msg.btnAddMenu) {
		t.Fatalf("нижняя панель не восстановлена после ошибки: %s", markup)
	}
}

func TestExpiredPlaceDraftRestoresMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, dialog: domain.Dialog{
		Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"},
		PlaceName: "Шаурма у Гиви", DraftID: "draft1",
	}}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q", From: models.User{ID: 10}, Data: "apf:draft2"},
	})

	if users.dialog.Step != domain.StepNone {
		t.Fatalf("просроченный черновик оставил шаг: %+v", users.dialog)
	}
	msg := tr(domain.LangRU)
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	if last.body["text"] != msg.placeDraftExpiredText {
		t.Fatalf("ожидалось сообщение о черновике: %+v", last)
	}
	if markup, _ := last.body["reply_markup"].(string); !strings.Contains(markup, msg.btnAddMenu) {
		t.Fatalf("нижняя панель не восстановлена после просрочки: %s", markup)
	}
}

func TestChooseCityAfterResetRestoresMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	h := New(&stubUsers{lang: domain.LangRU}, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10},
		Text: tr(domain.LangRU).btnChooseCity,
	}})

	msg := tr(domain.LangRU)
	for _, call := range fb.listCalls() {
		if call.body["text"] != msg.chooseCityText {
			continue
		}
		if markup, _ := call.body["reply_markup"].(string); strings.Contains(markup, msg.btnAddMenu) {
			return
		}
		t.Fatalf("нижняя панель не восстановлена: %s", call.body["reply_markup"])
	}
	t.Fatalf("нет сообщения о выборе города: %+v", fb.listCalls())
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

func TestHandlerFreeTextSearchFindsCity(t *testing.T) {
	fb := newFakeBotServer(t)
	h := New(&stubUsers{lang: domain.LangRU}, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10}, Text: "бат",
	}})
	calls := fb.listCalls()
	if len(calls) != 1 {
		t.Fatalf("ожидалось одно сообщение с городами без «ничего не нашлось»: %+v", calls)
	}
	markup, _ := calls[0].body["reply_markup"].(string)
	if !strings.Contains(markup, `"callback_data":"c:2"`) {
		t.Fatalf("нет кнопки города: %s", markup)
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

func TestHandlerProfilePicksMyCity(t *testing.T) {
	fb := newFakeBotServer(t)
	cat := &stubCatalog{}
	h := New(&stubUsers{lang: domain.LangRU}, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	from := models.User{ID: 10}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q", From: from, Data: "mycity"}})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	if markup := fmt.Sprint(last.body["reply_markup"]); last.method != "sendMessage" || !strings.Contains(markup, "usec:1") {
		t.Fatalf("ожидался выбор своего города: %+v", last)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q2", From: from, Data: "usec:1"}})
	if cat.preferred != 1 {
		t.Fatalf("город не сохранён: %d", cat.preferred)
	}
	calls = fb.listCalls()
	if last := calls[len(calls)-1]; !strings.Contains(fmt.Sprint(last.body["reply_markup"]), tr(domain.LangRU).btnBackMain) {
		t.Fatalf("после выбора города из профиля ожидалась нижняя панель профиля: %+v", last)
	}
}

func TestHandlerCitiesWidget(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	from := models.User{ID: 10}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q", From: from, Data: "cities"}})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	chatData, _ := last.body["chat_data"].(string)
	markup, _ := last.body["reply_markup"].(string)
	caption, _ := last.body["caption"].(string)
	if last.method != "sendWidget" || !strings.Contains(chatData, `"m":"k"`) || !strings.Contains(markup, `"nearby"`) || strings.Contains(caption, tr(domain.LangRU).osmShawarmaUncertain) {
		t.Fatalf("ожидался виджет городов: %+v", last)
	}
	for _, tc := range []struct {
		data, method, want string
	}{
		{data: "l:k:0:p:0:0", method: "answerWidgetQuery", want: "Тбилиси"},
		{data: "o:c:1", method: "sendMessage", want: "Тбилиси"},
	} {
		h.Handle(t.Context(), fb.bot, &models.Update{WidgetQuery: &models.WidgetQuery{ID: "w", From: from, Data: tc.data}})
		calls = fb.listCalls()
		last = calls[len(calls)-1]
		answer := fmt.Sprint(last.body["data"], last.body["text"])
		if last.method != tc.method || !strings.Contains(answer, tc.want) {
			t.Fatalf("%s: %+v", tc.data, last)
		}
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
	if len(calls) != 1 || !strings.Contains(calls[0].body["text"].(string), "Имя не видно") {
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
	if len(calls) != 3 || calls[2].method != "editMessageText" || !strings.Contains(calls[2].body["text"].(string), "Имя видно") {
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

func TestHandlerWidgetsButtonOnlyForAdminInProfile(t *testing.T) {
	for _, tt := range []struct {
		name     string
		adminIDs []int64
		want     bool
	}{
		{"админ", []int64{10}, true},
		{"обычный пользователь", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fb := newFakeBotServer(t)
			users := &stubUsers{lang: domain.LangRU, adminIDs: tt.adminIDs}
			h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
			h.Handle(t.Context(), fb.bot, &models.Update{
				Message: &models.Message{
					Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
					From: &models.User{ID: 10},
					Text: "/me",
				},
			})
			calls := fb.listCalls()
			if len(calls) != 1 {
				t.Fatalf("ожидался один ответ на /me: %+v", calls)
			}
			if got := strings.Contains(fmt.Sprint(calls[0].body["reply_markup"]), tr(domain.LangRU).btnWidgets); got != tt.want {
				t.Fatalf("кнопка виджетов в профиле = %v, ожидалось %v", got, tt.want)
			}

			fbMain := newFakeBotServer(t)
			h.Handle(t.Context(), fbMain.bot, &models.Update{
				Message: &models.Message{
					Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
					From: &models.User{ID: 10},
					Text: "/help",
				},
			})
			mainCalls := fbMain.listCalls()
			if len(mainCalls) != 1 || strings.Contains(fmt.Sprint(mainCalls[0].body["reply_markup"]), tr(domain.LangRU).btnWidgets) {
				t.Fatalf("кнопка виджетов не должна оставаться в главном меню: %+v", mainCalls)
			}
		})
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
		dialog: domain.Dialog{Step: domain.StepDishName, TargetID: 5},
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
			Text: strings.Repeat("a", 101),
		},
	})
	calls := fb.listCalls()
	if len(calls) != 1 || !strings.Contains(calls[0].body["text"].(string), tr(domain.LangEN).errNameTooLong) {
		t.Fatalf("ожидалась локализованная ошибка длины названия на EN: %+v", calls)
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
	if len(calls) != 7 || calls[2].method != "answerWidgetQuery" || calls[3].method != "editMessageWidgetData" ||
		calls[4].method != "editMessageCaption" || calls[5].method != "editMessageReplyMarkup" || calls[6].method != "sendMessage" {
		t.Fatalf("после оценки из виджета ожидались синхронизация виджета/подписи/кнопок и одно сообщение: %+v", calls)
	}
	if caption := fmt.Sprint(calls[4].body["caption"]); !strings.Contains(caption, "4.8") {
		t.Fatalf("обновлённая подпись виджета должна содержать новую оценку 4.8: %q", caption)
	}
	if editedMarkup := fmt.Sprint(calls[5].body["reply_markup"]); strings.Contains(editedMarkup, "sp:5:") || !strings.Contains(editedMarkup, "p:5") {
		t.Fatalf("обновлённые кнопки виджета не должны дублировать звёзды и должны сохранять возврат: %s", editedMarkup)
	}
	rawMarkup, _ := json.Marshal(calls[6].body["reply_markup"])
	if !strings.Contains(string(rawMarkup), "pd:5:0") || !strings.Contains(string(rawMarkup), "rvp:5") || !strings.Contains(string(rawMarkup), "p:5") {
		t.Fatalf("в сообщении после оценки заведения ожидались кнопки блюда, отзыва и возврата к карточке: %s", string(rawMarkup))
	}
}

func TestHandlerMergedPlaceButtonsUseTarget(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places:     []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
		mergedInto: map[int64]int64{9: 5},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "ad:9"}, domain.LangRU)
	if users.dialog.Step != domain.StepDishName || users.dialog.TargetID != 5 {
		t.Fatalf("блюдо из старой карточки дубля должно добавляться в основное заведение: %+v", users.dialog)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{
			ID:   "wq_merged",
			From: models.User{ID: 10},
			Data: "r:p:9:48",
		},
	})
	if _, stale := cat.placeScores[9]; stale || cat.placeScores[5] != 48 {
		t.Fatalf("оценка из старого виджета дубля должна сохраняться для основного заведения: %+v", cat.placeScores)
	}

	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "sp:9:4"}, domain.LangRU)
	if _, stale := cat.placeScores[9]; stale || cat.placeScores[5] != 40 {
		t.Fatalf("оценка кнопкой из старой карточки дубля должна сохраняться для основного заведения: %+v", cat.placeScores)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_sv_merged", From: models.User{ID: 10}, Data: "sv:9"},
	})
	if cat.saved[9] || !cat.saved[5] {
		t.Fatalf("закладка из старой карточки дубля должна ставиться на основное заведение: %+v", cat.saved)
	}

	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "xp:9"}, domain.LangRU)
	if _, left := cat.placeScores[5]; left {
		t.Fatalf("удаление оценки из старой карточки дубля должно удалять оценку основного заведения: %+v", cat.placeScores)
	}

	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "rvp:9"}, domain.LangRU)
	if users.dialog.Step != domain.StepPlaceReview {
		t.Fatalf("из старой карточки должен открываться шаг отзыва: %+v", users.dialog)
	}
	cat.places = []domain.Place{{ID: 7, Name: "Шаурма №2", CityID: 1, CityName: "Тбилиси"}}
	cat.mergedInto[5], cat.mergedInto[9] = 7, 7
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:  models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:  &models.User{ID: 10},
			Photo: []models.PhotoSize{{FileID: "review_photo"}},
		},
	})
	if cat.photos[7] != "review_photo" || len(cat.photos) != 1 || users.dialog.Step != "" {
		t.Fatalf("отзыв после повторного объединения должен сохраниться у текущего заведения и завершить диалог: фото %+v, диалог %+v", cat.photos, users.dialog)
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

	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "fgp:5:closed"}, domain.LangRU)
	calls = fb.listCalls()
	if len(calls) != 6 || calls[5].body["chat_id"] != "10" {
		t.Fatalf("повторная жалоба на ту же карточку не должна снова уведомлять администратора: %+v", calls)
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

	beforePlace := len(fb.listCalls())
	users.dialog = domain.Dialog{Step: domain.StepPlaceName, City: domain.City{ID: 1, Name: "Тбилиси"}}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: tr(domain.LangRU).btnAdd,
		},
	})
	h.onCallback(t.Context(), fb.bot, &models.CallbackQuery{From: models.User{ID: 10}, Data: "apf:" + users.dialog.DraftID}, domain.LangRU)
	var placeToAdmin []apiCall
	for _, c := range fb.listCalls()[beforePlace:] {
		if c.body["chat_id"] == "900" {
			placeToAdmin = append(placeToAdmin, c)
		}
	}
	if len(placeToAdmin) != 0 {
		t.Fatalf("новое заведение не должно уведомлять администратора: %+v", placeToAdmin)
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
	last := calls[len(calls)-1]
	if last.body["chat_id"] != "900" || !strings.Contains(last.body["text"].(string), "Шаурма №1") {
		t.Fatalf("ожидалось уведомление администратору 900 о новом фото в отзыве: %+v", last)
	}

	sendReviewPhoto := func(fileID string) []apiCall {
		before := len(fb.listCalls())
		users.dialog = domain.Dialog{Step: domain.StepPlaceReview, TargetID: 5}
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat:  models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From:  &models.User{ID: 10},
				Photo: []models.PhotoSize{{FileID: fileID}},
			},
		})
		var toAdmin []apiCall
		for _, c := range fb.listCalls()[before:] {
			if c.body["chat_id"] == "900" {
				toAdmin = append(toAdmin, c)
			}
		}
		return toAdmin
	}
	if got := sendReviewPhoto("ph_new"); len(got) != 0 {
		t.Fatalf("то же фото повторно не должно снова уведомлять администратора: %+v", got)
	}
	if got := sendReviewPhoto("ph_swap"); len(got) != 1 {
		t.Fatalf("замена фото должна уведомлять администратора: %+v", got)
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
	calls = fb.listCalls()
	hiddenMarkup, _ := json.Marshal(calls[len(calls)-1].body["reply_markup"])
	if !strings.Contains(string(hiddenMarkup), "unhp:5") {
		t.Fatalf("после скрытия ожидалась кнопка возврата unhp:5: %s", string(hiddenMarkup))
	}
}

func TestHandlerWidgetCompactButtonsAndSelectiveUnsupportedMark(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true, probe: false}
	cat := &stubCatalog{
		cityHasMapPlaces: true,
		places: []domain.Place{
			{ID: 5, CityID: 1, CityName: "Тбилиси", Name: "Шаурма №1", Rating: domain.Rating{Score: 48, Count: 12}},
		},
		dishes: []domain.Dish{
			{ID: 9, PlaceID: 5, Name: "Классическая", Rating: domain.Rating{Score: 47, Count: 3}},
		},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_sup", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls := fb.listCalls()
	supMarkup, _ := calls[len(calls)-1].body["reply_markup"].(string)
	if strings.Contains(supMarkup, "p:5") || strings.Contains(supMarkup, "cities") || !strings.Contains(supMarkup, "ct:1") || !strings.Contains(supMarkup, "city=1") || !strings.Contains(supMarkup, "lang=ru") {
		t.Fatalf("под компактным виджетом нужна кнопка открытия текстового списка: %s", supMarkup)
	}

	users.probe = true
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_probe", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls = fb.listCalls()
	probeMarkup, _ := calls[len(calls)-1].body["reply_markup"].(string)
	if strings.Contains(probeMarkup, "p:5") || !strings.Contains(probeMarkup, "ct:1") || !strings.Contains(probeMarkup, "city=1") {
		t.Fatalf("при доступной карте проба виджета должна показывать карту и кнопку списка без простыни мест: %s", probeMarkup)
	}

	cat.cityHasMapPlaces = false
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_probe_nomap", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls = fb.listCalls()
	probeNoMapMarkup, _ := calls[len(calls)-1].body["reply_markup"].(string)
	if !strings.Contains(probeNoMapMarkup, "p:5") || strings.Contains(probeNoMapMarkup, "web_app") {
		t.Fatalf("без карты проба виджета должна сразу содержать кнопки заведений: %s", probeNoMapMarkup)
	}
	cat.cityHasMapPlaces = true

	users.probe = false
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_text", From: models.User{ID: 10}, Data: "ct:1"},
	})
	calls = fb.listCalls()
	textCall := calls[len(calls)-1]
	if markup := fmt.Sprint(textCall.body["reply_markup"]); textCall.method != "sendMessage" ||
		!strings.Contains(markup, "p:5") || !strings.Contains(markup, `city=1\u0026lang=ru`) {
		t.Fatalf("кнопка должна открыть обычное сообщение с кнопками заведений: %+v", textCall)
	}

	users.useWidget = false
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_city_old", From: models.User{ID: 10}, Data: "c:1"},
	})
	calls = fb.listCalls()
	oldCall := calls[len(calls)-1]
	oldMarkup := fmt.Sprint(oldCall.body["reply_markup"])
	oldText := fmt.Sprint(oldCall.body["text"])
	if oldCall.method != "sendMessage" || strings.Contains(oldMarkup, "p:5") || strings.Contains(oldText, "Шаурма №1") ||
		strings.Contains(oldText, "Найдено") || !strings.Contains(oldMarkup, `"style":"primary"`) ||
		strings.Contains(oldMarkup, "ct:1") || !strings.Contains(oldMarkup, `city=1\u0026lang=ru`) {
		t.Fatalf("старый клиент при включённой карте должен получить компактную сводку только с кнопкой панели: %+v", oldCall)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_place_panel", From: models.User{ID: 10}, Data: "p:5"},
	})
	calls = fb.listCalls()
	panelPlaceCall := calls[len(calls)-1]
	panelPlaceMarkup := fmt.Sprint(panelPlaceCall.body["reply_markup"])
	if panelPlaceCall.method != "sendMessage" || !strings.Contains(panelPlaceMarkup, `lang=ru\u0026place=5`) ||
		!strings.Contains(panelPlaceMarkup, "spc:") || !strings.Contains(panelPlaceMarkup, "sv:5") {
		t.Fatalf("карточка заведения на старом клиенте при включённой панели должна показывать полную карточку с рейтингом и ссылкой на панель: %+v", panelPlaceCall)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_dish_panel", From: models.User{ID: 10}, Data: "d:9"},
	})
	calls = fb.listCalls()
	panelDishCall := calls[len(calls)-1]
	panelDishMarkup := fmt.Sprint(panelDishCall.body["reply_markup"])
	if panelDishCall.method != "sendMessage" || !strings.Contains(panelDishMarkup, `dish=9\u0026lang=ru\u0026place=5`) ||
		strings.Contains(panelDishMarkup, "mored:9") || !strings.Contains(panelDishMarkup, `"callback_data":"p:5"`) ||
		!strings.Contains(panelDishMarkup, "sdc:") {
		t.Fatalf("карточка блюда на старом клиенте при включённой панели должна вести в панель: %+v", panelDishCall)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "cb_city_expand",
			From: models.User{ID: 10},
			Data: "ct:1",
			Message: models.MaybeInaccessibleMessage{
				Message: &models.Message{
					ID:   77,
					Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
					Text: oldText,
				},
			},
		},
	})
	calls = fb.listCalls()
	expandCall := calls[len(calls)-1]
	if expandMarkup := fmt.Sprint(expandCall.body["reply_markup"]); expandCall.method != "editMessageText" ||
		!strings.Contains(expandMarkup, "p:5") || !strings.Contains(expandMarkup, `city=1\u0026lang=ru`) {
		t.Fatalf("нажатие Показать списком под текстовым сообщением должно раскрывать список в том же сообщении: %+v", expandCall)
	}
	users.useWidget = true

	cat.cityHasMapPlaces = false
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_no_map", From: models.User{ID: 10}, Data: "ct:1"},
	})
	calls = fb.listCalls()
	if markup := fmt.Sprint(calls[len(calls)-1].body["reply_markup"]); strings.Contains(markup, "web_app") {
		t.Fatalf("карта города без меток не должна открываться: %s", markup)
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
	if users.markedUnsupported != 0 {
		t.Fatalf("глобальная ошибка INPUT_MEDIA_WIDGET_NOT_ALLOWED не должна помечать пользователя как неподдерживаемого: %d", users.markedUnsupported)
	}
	if !h.widgetBreaker.status().Paused {
		t.Fatal("INPUT_MEDIA_WIDGET_NOT_ALLOWED должен включать глобальную паузу виджетов")
	}

	h.widgetBreaker.reset()
	fb.mu.Lock()
	fb.widgetErrStatus = http.StatusBadRequest
	fb.widgetErrDesc = "Bad Request: WIDGET_NOT_SUPPORTED"
	fb.mu.Unlock()
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_not_supported", From: models.User{ID: 10}, Data: "c:1"},
	})
	if users.markedUnsupported != 1 {
		t.Fatalf("явная неподдержка виджета должна помечать клиент как неподдерживаемый: %d", users.markedUnsupported)
	}
}

func TestHandlerNearbyWidgetTextList(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true, dialog: domain.Dialog{Step: domain.StepNearby}}
	cat := &stubCatalog{places: []domain.Place{{ID: 5, Name: "Шаурма №1", Distance: 240, Point: &domain.Point{Lat: 41.71, Lon: 44.82}}}}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			From:     &models.User{ID: 10},
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			Location: &models.Location{Latitude: 41.7151, Longitude: 44.8271},
		},
	})
	calls := fb.listCalls()
	widgetCall := calls[len(calls)-1]
	data := "nt:ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mapRef := "nearby=ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if markup := fmt.Sprint(widgetCall.body["reply_markup"]); widgetCall.method != "sendWidget" ||
		!strings.Contains(markup, data) || !strings.Contains(markup, mapRef) || strings.Contains(markup, "41.7151") {
		t.Fatalf("под виджетом нужна кнопка открытия списка по ссылке поиска: %+v", widgetCall)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "nearby_text", From: models.User{ID: 10}, Data: data},
	})
	calls = fb.listCalls()
	textCall := calls[len(calls)-1]
	if markup := fmt.Sprint(textCall.body["reply_markup"]); textCall.method != "sendMessage" ||
		!strings.Contains(markup, "p:5") || !strings.Contains(markup, `lang=ru\u0026`+mapRef) {
		t.Fatalf("ожидался текстовый список с кнопкой заведения: %+v", textCall)
	}
	for _, callback := range []string{data, "l:n:ABCDEFGHIJKLMNOPQRSTUVWXYZ:d:0:0"} {
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "nearby_other_user", From: models.User{ID: 11}, Data: callback},
		})
		calls = fb.listCalls()
		if last := calls[len(calls)-1]; last.body["text"] != tr(domain.LangRU).nearbyExpiredText {
			t.Fatalf("чужая ссылка должна отправлять к новому поиску: %+v", last)
		}
	}

	users.useWidget = false
	users.dialog = domain.Dialog{Step: domain.StepNearby}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			From:     &models.User{ID: 10},
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			Location: &models.Location{Latitude: 41.7151, Longitude: 44.8271},
		},
	})
	calls = fb.listCalls()
	oldNearby := calls[len(calls)-1]
	oldNearbyMarkup := fmt.Sprint(oldNearby.body["reply_markup"])
	oldNearbyText := fmt.Sprint(oldNearby.body["text"])
	if oldNearby.method != "sendMessage" || strings.Contains(oldNearbyMarkup, "p:5") || strings.Contains(oldNearbyText, "Шаурма №1") ||
		strings.Contains(oldNearbyText, "Найдено") || strings.Contains(oldNearbyText, "без оценок") || !strings.Contains(oldNearbyMarkup, `"style":"primary"`) ||
		strings.Contains(oldNearbyMarkup, data) || !strings.Contains(oldNearbyMarkup, mapRef) {
		t.Fatalf("старый клиент рядом с картой должен получить компактное сообщение только с кнопкой панели: %+v", oldNearby)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "nearby_old_expand",
			From: models.User{ID: 10},
			Data: data,
			Message: models.MaybeInaccessibleMessage{
				Message: &models.Message{
					ID:   88,
					Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
					Text: oldNearbyText,
				},
			},
		},
	})
	calls = fb.listCalls()
	expandedNearby := calls[len(calls)-1]
	if expandedMarkup := fmt.Sprint(expandedNearby.body["reply_markup"]); expandedNearby.method != "editMessageText" ||
		!strings.Contains(expandedMarkup, "p:5") || !strings.Contains(expandedMarkup, mapRef) {
		t.Fatalf("раскрытие списка рядом на старом клиенте должно править текущее сообщение: %+v", expandedNearby)
	}
}

func TestHandlerExpiredNearbyPointsToMenu(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	chat := models.Chat{ID: 10, Type: models.ChatTypePrivate}
	data := "l:n:ABCDEFGHIJKLMNOPQRSTUVWXYZ:p:0:1"
	from := models.User{ID: chat.ID}
	h.Handle(t.Context(), fb.bot, &models.Update{WidgetQuery: &models.WidgetQuery{
		ID: "nearby_expired_widget", From: from, Chat: &chat, MessageID: 42, Data: data,
	}})
	calls := fb.listCalls()
	if len(calls) != 1 || calls[0].method != "answerWidgetQuery" || !strings.Contains(fmt.Sprint(calls[0].body), tr(domain.LangRU).nearbyExpiredText) {
		t.Fatalf("истёкший виджет должен показать подсказку без новых сообщений: %+v", calls)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{
		ID: "nearby_expired_text", From: from, Data: data,
		Message: models.MaybeInaccessibleMessage{Message: &models.Message{ID: 43, Chat: chat, Text: "Рядом"}},
	}})
	calls = fb.listCalls()
	if last := calls[len(calls)-1]; last.method != "editMessageText" || last.body["message_id"] != "43" ||
		last.body["text"] != tr(domain.LangRU).nearbyExpiredText || strings.Contains(fmt.Sprint(last.body["reply_markup"]), `"callback_data":"nearby"`) {
		t.Fatalf("истёкший текстовый список должен обновиться на месте: %+v", last)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{
		ID: "nearby_restart", From: from, Data: "nearby",
	}})
	calls = fb.listCalls()
	if last := calls[len(calls)-1]; users.dialog.Step != domain.StepNearby || last.method != "sendMessage" ||
		!strings.Contains(fmt.Sprint(last.body["reply_markup"]), `"request_location":true`) {
		t.Fatalf("повтор должен запросить свежую геопозицию: %+v", last)
	}
}

func TestHandlerTextCatalogTabsAndPages(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{dishes: []domain.Dish{{ID: 101, Name: "Сырная шаурма", PlaceName: "Кафе & гриль"}}}
	for id := int64(1); id <= 21; id++ {
		cat.places = append(cat.places, domain.Place{ID: id, Name: fmt.Sprintf("Кафе %d", id)})
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithUsername("shavometrbot")
	message := &models.Message{ID: 42, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, Text: "Топ города"}
	click := func(data string) apiCall {
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "catalog_text", From: models.User{ID: 10}, Data: data,
				Message: models.MaybeInaccessibleMessage{Message: message}},
		})
		calls := fb.listCalls()
		return calls[len(calls)-1]
	}
	first := click("c:1")
	markup := fmt.Sprint(first.body["reply_markup"])
	if first.method != "sendMessage" || !strings.Contains(markup, "l:c:1:p:0:1") || !strings.Contains(markup, "l:c:1:d:0:0") || strings.Contains(markup, "p:6") {
		t.Fatalf("ожидалась первая текстовая страница с переключателями: %+v", first)
	}
	last := click("l:c:1:p:0:4")
	markup = fmt.Sprint(last.body["reply_markup"])
	if last.method != "editMessageText" || last.body["message_id"] != "42" || !strings.Contains(markup, "p:21") || !strings.Contains(markup, "l:c:1:p:0:3") ||
		strings.Contains(markup, "l:c:1:p:0:5") || !strings.Contains(fmt.Sprint(last.body["text"]), "21. Кафе 21") {
		t.Fatalf("21-е заведение должно быть доступно на последней странице: %+v", last)
	}
	dishes := click("l:c:1:d:1:0")
	markup = fmt.Sprint(dishes.body["reply_markup"])
	if dishes.method != "editMessageText" || dishes.body["message_id"] != "42" || !strings.Contains(fmt.Sprint(dishes.body["text"]), "Кафе &amp; гриль") ||
		!strings.Contains(markup, "d:101") || !strings.Contains(markup, "l:c:1:p:1:0") || strings.Contains(markup, "cities") {
		t.Fatalf("ожидалась текстовая вкладка блюд с кнопками: %+v", dishes)
	}
	fb.editTextErrDesc = "Bad Request: message is not modified"
	if same := click("l:c:1:d:1:0"); same.method != "editMessageText" {
		t.Fatalf("повторное нажатие не должно создавать сообщение: %+v", same)
	}
	fb.editTextErrDesc = "Bad Request: message can't be edited"
	if fallback := click("l:c:1:d:0:0"); fallback.method != "sendMessage" {
		t.Fatalf("недоступное редактирование должно открыть новый список: %+v", fallback)
	}
	fb.editTextErrDesc = ""
	message = &models.Message{ID: 44, Chat: message.Chat, Widget: &models.Widget{}, Caption: "Топ города"}
	if fallback := click("l:c:1:d:0:0"); fallback.method != "sendMessage" {
		t.Fatalf("обычные кнопки под пробным виджетом должны открыть текстовое сообщение: %+v", fallback)
	}
}

func TestHandlerMergeSimilarDishesCapAndAlbumReview(t *testing.T) {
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
	if !strings.Contains(cardText, "Блюдо 2") || strings.Contains(cardText, "Блюдо 3") || !strings.Contains(string(cardMarkup), "pd:5:0") {
		t.Fatalf("карточка должна показывать не более двух блюд и кнопку Все блюда (12): text=%s markup=%s", cardText, string(cardMarkup))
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

func TestHandlerWidgetModeOnlyForAdmin(t *testing.T) {
	from := models.User{ID: 10}
	panelMsg := &models.Message{ID: 77, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, Text: "панель"}
	for _, tc := range []struct {
		name       string
		admin      bool
		wantText   string
		wantMethod string
		wantMode   domain.WidgetMode
	}{
		{name: "не-админ получает тихий отказ", wantMethod: "answerCallbackQuery"},
		{name: "админ включает текст", admin: true, wantText: widgetModeOffName, wantMethod: "editMessageText", wantMode: domain.WidgetModeOff},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fb := newFakeBotServer(t)
			users := &stubUsers{lang: domain.LangRU, admin: tc.admin}
			h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
			h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
				Chat: models.Chat{ID: from.ID, Type: models.ChatTypePrivate}, From: &from, Text: "/widgets",
			}})
			before := len(fb.listCalls())
			h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{
				ID:      "q",
				From:    from,
				Data:    "wg:me:-1",
				Message: models.MaybeInaccessibleMessage{Message: panelMsg},
			}})
			calls := fb.listCalls()[before:]
			last := calls[len(calls)-1]
			if last.method != tc.wantMethod {
				t.Fatalf("последний вызов %s, ожидался %s: %+v", last.method, tc.wantMethod, calls)
			}
			if tc.wantText != "" {
				text, _ := last.body["text"].(string)
				if !strings.Contains(text, tc.wantText) {
					t.Fatalf("текст %q без %q", text, tc.wantText)
				}
			}
			if users.widgetMode != tc.wantMode {
				t.Fatalf("режим %d, ожидался %d", users.widgetMode, tc.wantMode)
			}
		})
	}
}

func TestHandlerYandexReviewsLinkOnlyForAdmin(t *testing.T) {
	place := domain.Place{ID: 1, Name: "Шаурма", CityName: "Тбилиси"}
	link := "https://yandex.ru/maps/org/shawarma/123456789/reviews/"
	from := models.User{ID: 10}
	newHandler := func(t *testing.T, admin bool, dialog domain.Dialog) (*Handler, *stubUsers, *stubCatalog, *fakeBotServer) {
		fb := newFakeBotServer(t)
		users := &stubUsers{lang: domain.LangRU, admin: admin, dialog: dialog}
		cat := &stubCatalog{places: []domain.Place{place}}
		return New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))), users, cat, fb
	}

	t.Run("не-админ не открывает форму", func(t *testing.T) {
		h, users, cat, fb := newHandler(t, false, domain.Dialog{})
		h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "q", From: from, Data: "yarev:1"}})
		calls := fb.listCalls()
		if last := calls[len(calls)-1]; last.body["text"] != statsForbiddenText {
			t.Fatalf("ожидался отказ: %+v", last)
		}
		if users.dialog.Step == domain.StepYandexReviews {
			t.Fatal("шаг ввода ссылки сохранён для не-админа")
		}
		if len(cat.yandexCalls) != 0 {
			t.Fatalf("ссылка сохранялась: %v", cat.yandexCalls)
		}
	})

	t.Run("не-админ с сохранённым шагом не меняет ссылку", func(t *testing.T) {
		h, users, cat, fb := newHandler(t, false, domain.Dialog{Step: domain.StepYandexReviews, TargetID: 1})
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: from.ID, Type: models.ChatTypePrivate}, From: &from, Text: link,
		}})
		if len(cat.yandexCalls) != 0 {
			t.Fatalf("ссылка сохранена без прав: %v", cat.yandexCalls)
		}
		calls := fb.listCalls()
		if last := calls[len(calls)-1]; last.body["text"] != statsForbiddenText {
			t.Fatalf("ожидался отказ: %+v", last)
		}
		if users.dialog.Step == domain.StepYandexReviews {
			t.Fatal("шаг не сброшен после отказа")
		}
	})

	t.Run("админ сохраняет ссылку", func(t *testing.T) {
		h, _, cat, fb := newHandler(t, true, domain.Dialog{Step: domain.StepYandexReviews, TargetID: 1})
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: from.ID, Type: models.ChatTypePrivate}, From: &from, Text: link,
		}})
		if len(cat.yandexCalls) != 1 || cat.yandexCalls[0] != [3]any{from.ID, int64(1), link} {
			t.Fatalf("ожидалась запись ссылки автором: %v", cat.yandexCalls)
		}
		if !strings.Contains(fmt.Sprint(fb.listCalls()), tr(domain.LangRU).yandexUpdatedText) {
			t.Fatal("нет подтверждения сохранения")
		}
	})
}

func TestHandlerNearbyReusesPointUntilRefreshOrCancel(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	from := models.User{ID: 10}
	send := func(text string, loc *models.Location) apiCall {
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: from.ID, Type: models.ChatTypePrivate},
			From: &from, Text: text, Location: loc,
		}})
		calls := fb.listCalls()
		return calls[len(calls)-1]
	}
	msg := tr(domain.LangRU)
	send(msg.btnNearby, nil)
	send("", &models.Location{Latitude: 41.64, Longitude: 41.63})
	if last := send(msg.btnNearby, nil); last.body["text"] != msg.nearbyEmpty {
		t.Fatalf("повтор пустого поиска должен использовать сохранённую точку: %+v", last)
	}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "refresh", From: from, Data: "nearby"}})
	calls := fb.listCalls()
	if last := calls[len(calls)-1]; last.body["text"] != msg.askNearbyText ||
		!strings.Contains(fmt.Sprint(last.body["reply_markup"]), `"request_location":true`) {
		t.Fatalf("обновление должно запросить точку: %+v", last)
	}
	if last := send(msg.btnNearby, nil); last.body["text"] != msg.askNearbyText {
		t.Fatalf("после запроса обновления прежняя точка должна быть забыта: %+v", last)
	}
	send("", &models.Location{Latitude: 42, Longitude: 44})
	if users.nearbyPoint.Lat != 42 {
		t.Fatal("новая точка не заменила предыдущую")
	}
	send("/cancel", nil)
	if last := send(msg.btnNearby, nil); last.body["text"] != msg.askNearbyText {
		t.Fatalf("после отмены требуется новая точка: %+v", last)
	}
}

func TestHandlerLocationConsentAndCityReuse(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	send := func(text string, loc *models.Location) {
		h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10}, Text: text, Location: loc,
		}})
	}
	tap := func(data string) {
		h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{ID: "tap", From: models.User{ID: 10}, Data: data}})
	}
	loc := &models.Location{Latitude: 41.64, Longitude: 41.63}
	send("/nearby", nil)
	if users.dialog.Step != domain.StepNearby || users.dialog.Point != nil || len(fb.listCalls()) != 1 {
		t.Fatalf("команда без точки должна открыть запрос геопозиции: %+v", users.dialog)
	}
	if keyboard := fmt.Sprint(fb.listCalls()[0].body["reply_markup"]); !strings.Contains(keyboard, tr(domain.LangRU).btnChooseCity) ||
		!strings.Contains(keyboard, "request_location") || strings.Contains(keyboard, tr(domain.LangRU).btnAddMenu) {
		t.Fatalf("ожидалась короткая клавиатура геопозиции: %s", keyboard)
	}
	send(tr(domain.LangRU).btnChooseCity, nil)
	calls := fb.listCalls()
	if reply := fmt.Sprint(calls[len(calls)-1].body["reply_markup"]); users.dialog.Step != domain.StepNone || !strings.Contains(reply, "c:1") {
		t.Fatalf("кнопка «Выбрать город» не открыла список из запроса геопозиции: %s", reply)
	}
	send("", loc)
	calls = fb.listCalls()
	if reply := fmt.Sprint(calls[len(calls)-1].body["reply_markup"]); !strings.Contains(reply, "cities") {
		t.Fatalf("геопозиция с кнопки меню должна сразу искать рядом: %s", reply)
	}
	if users.dialog.Step != domain.StepNone || users.dialog.Point != nil {
		t.Fatalf("поиск не должен сохранять точку в диалоге: %+v", users.dialog)
	}
	send("/add", nil)
	if users.dialog.Step != domain.StepPlaceCity {
		t.Fatalf("для нового пользователя нужен выбор города: %+v", users.dialog)
	}
	tap("addc:1")
	send("", loc)
	send("Новое заведение", nil)
	if len(cat.places) != 0 || users.dialog.Step != domain.StepConfirmPlace {
		t.Fatalf("точка не должна публиковаться без подтверждения: %+v", users.dialog)
	}
	tap("apf:" + users.dialog.DraftID)
	if len(cat.places) != 1 || cat.places[0].Point == nil || cat.places[0].Point.Lat != loc.Latitude {
		t.Fatalf("точка не сохранена после подтверждения: %+v", cat.places)
	}
	send("/add", nil)
	if users.dialog.Step != domain.StepPlaceWhere || users.dialog.City.ID != 1 {
		t.Fatalf("бот не подставил сохранённый город: %+v", users.dialog)
	}
	if calls := fb.listCalls(); !strings.Contains(fmt.Sprint(calls[len(calls)-1].body["text"]), "Напишите адрес для добавления") {
		t.Fatalf("подсказка добавления места должна явно называть добавление: %+v", calls[len(calls)-1])
	}
	tap("usec:2")
	send("/add", nil)
	if users.dialog.Step != domain.StepPlaceWhere || users.dialog.City.ID != 2 {
		t.Fatalf("город из профиля не подставился при добавлении: %+v", users.dialog)
	}

}

func TestHandlerDeleteOwnRating(t *testing.T) {
	tests := []struct {
		name          string
		card, ask, ok string
		review        string
	}{
		{name: "заведение", card: "p:5", ask: "xpask:5", ok: "xp:5", review: "rvp:5"},
		{name: "блюдо", card: "d:7", ask: "xdask:7", ok: "xd:7", review: "rvd:7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fb := newFakeBotServer(t)
			cat := &stubCatalog{
				places:      []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
				dishes:      []domain.Dish{{ID: 7, PlaceID: 5, Name: "Классика", PlaceName: "Шаурма №1"}},
				placeScores: map[int64]domain.Score{5: 40},
				dishScores:  map[int64]domain.Score{7: 45},
			}
			users := &stubUsers{lang: domain.LangRU}
			h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
			press := func(data string) string {
				before := len(fb.listCalls())
				h.Handle(t.Context(), fb.bot, &models.Update{
					CallbackQuery: &models.CallbackQuery{ID: "cb_" + data, From: models.User{ID: 10}, Data: data},
				})
				return fmt.Sprintf("%+v", fb.listCalls()[before:])
			}
			if card := press(tt.card); !strings.Contains(card, tt.ask) || !strings.Contains(card, tt.review) {
				t.Fatalf("в карточке нет кнопок отзыва и удаления: %s", card)
			}
			if press(tt.review); users.dialog.Step == "" {
				t.Fatal("кнопка отзыва не открыла шаг отзыва")
			}
			if confirm := press(tt.ask); !strings.Contains(confirm, `"`+tt.ok+`"`) {
				t.Fatalf("ожидалось подтверждение удаления: %s", confirm)
			}
			if len(cat.placeScores)+len(cat.dishScores) != 2 {
				t.Fatalf("оценка удалена до подтверждения: %+v, %+v", cat.placeScores, cat.dishScores)
			}
			after := press(tt.ok)
			deleted := tr(domain.LangRU).ratingDeletedText
			if len(cat.placeScores)+len(cat.dishScores) != 1 || !strings.Contains(after, deleted) || !strings.Contains(after, "Шаурма №1") || strings.Contains(after, tt.ask) {
				t.Fatalf("оценка не удалена, нет подтверждения с карточкой или кнопка осталась: %s", after)
			}
			if card := press(tt.card); strings.Contains(card, tt.ask) || strings.Contains(card, tt.review) {
				t.Fatalf("после удаления оценки кнопки отзыва и удаления пропадают: %s", card)
			}
			if users.dialog.Step != "" {
				t.Fatalf("шаг отзыва не сброшен после удаления оценки: %+v", users.dialog)
			}
			if again := press(tt.ok); !strings.Contains(again, deleted) || strings.Contains(again, tr(domain.LangRU).notFoundText) {
				t.Fatalf("повторное подтверждение должно отвечать как удаление: %s", again)
			}
		})
	}
}

func TestHandlerPlaceDeleteButtonVisibility(t *testing.T) {
	tests := []struct {
		name    string
		place   domain.Place
		foreign bool
		want    bool
	}{
		{name: "автор без оценок", place: domain.Place{ID: 5, Name: "Шаурма №1", CityName: "Тбилиси", CreatedBy: 10}, want: true},
		{name: "автор с одной оценкой", place: domain.Place{ID: 6, Name: "Шаурма №2", CityName: "Тбилиси", CreatedBy: 10, Rating: domain.Rating{Score: 40, Count: 1}}, want: true},
		{name: "чужая оценка", place: domain.Place{ID: 7, Name: "Шаурма №3", CityName: "Тбилиси", CreatedBy: 10, Rating: domain.Rating{Score: 40, Count: 1}}, foreign: true},
		{name: "больше одной оценки", place: domain.Place{ID: 8, Name: "Шаурма №4", CityName: "Тбилиси", CreatedBy: 10, Rating: domain.Rating{Score: 44, Count: 2}}},
		{name: "не автор", place: domain.Place{ID: 9, Name: "Шаурма №5", CityName: "Тбилиси", CreatedBy: 11}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fb := newFakeBotServer(t)
			users := &stubUsers{lang: domain.LangRU}
			cat := &stubCatalog{
				places:         []domain.Place{tt.place},
				foreignContent: map[int64]bool{tt.place.ID: tt.foreign},
			}
			h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
			h.Handle(t.Context(), fb.bot, &models.Update{
				CallbackQuery: &models.CallbackQuery{ID: "cb_card", From: models.User{ID: 10}, Data: "p:" + strconv.FormatInt(tt.place.ID, 10)},
			})
			calls := fb.listCalls()
			if len(calls) == 0 || calls[len(calls)-1].method != "sendMessage" {
				t.Fatalf("ожидалась карточка заведения: %+v", calls)
			}
			card := fmt.Sprint(calls[len(calls)-1].body["reply_markup"])
			if got := strings.Contains(card, "xplaceask:"); got != tt.want {
				t.Fatalf("кнопка удаления = %v, ожидалось %v: %s", got, tt.want, card)
			}
		})
	}
}

func TestHandlerDeletePlace(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{{
			ID: 5, Name: "Шаурма №1", CityName: "Тбилиси", CreatedBy: 10,
			Rating: domain.Rating{Score: 40, Count: 1},
		}},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	press := func(data string) string {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_" + data, From: models.User{ID: 10}, Data: data},
		})
		return fmt.Sprintf("%+v", fb.listCalls()[before:])
	}
	if card := press("p:5"); !strings.Contains(card, "xplaceask:5") {
		t.Fatalf("в карточке автора нет кнопки удаления: %s", card)
	}
	if confirm := press("xplaceask:5"); !strings.Contains(confirm, "xplace:5") || !strings.Contains(confirm, "Шаурма №1") {
		t.Fatalf("ожидалось подтверждение удаления: %s", confirm)
	}
	if len(cat.deletedPlaces) != 0 || len(cat.places) != 1 {
		t.Fatalf("заведение удалено до подтверждения: %+v", cat.places)
	}
	done := press("xplace:5")
	if !slices.Contains(cat.deletedPlaces, int64(5)) || len(cat.places) != 0 {
		t.Fatalf("заведение не удалено: calls=%+v places=%+v", cat.deletedPlaces, cat.places)
	}
	if !strings.Contains(done, tr(domain.LangRU).placeDeletedText) || strings.Contains(done, "xplaceask:5") {
		t.Fatalf("ожидалось сообщение об удалении без старой карточки: %s", done)
	}
	if users.dialog.Step != "" {
		t.Fatalf("диалог не сброшен после удаления: %+v", users.dialog)
	}
}

func TestHandlerDeletePlaceBlocked(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{
			{
				ID: 5, Name: "Шаурма №1", CityName: "Тбилиси", CreatedBy: 10,
				Rating: domain.Rating{Score: 40, Count: 1},
			},
			{ID: 6, Name: "Шаурма №2", CityName: "Тбилиси", CreatedBy: 11},
		},
		foreignContent: map[int64]bool{5: true},
		deletePlaceErr: domain.ErrForeignContent,
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	press := func(data string) string {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_" + data, From: models.User{ID: 10}, Data: data},
		})
		return fmt.Sprintf("%+v", fb.listCalls()[before:])
	}
	if blocked := press("xplaceask:5"); !strings.Contains(blocked, tr(domain.LangRU).placeDeleteBlockedText) || strings.Contains(blocked, "xplace:5") {
		t.Fatalf("ожидался отказ в удалении при чужой оценке: %s", blocked)
	}
	if blocked := press("xplace:5"); !strings.Contains(blocked, tr(domain.LangRU).placeDeleteBlockedText) || len(cat.deletedPlaces) != 0 {
		t.Fatalf("удаление должно быть отклонено при чужой оценке: %s", blocked)
	}
	if notFound := press("xplaceask:6"); !strings.Contains(notFound, tr(domain.LangRU).notFoundText) {
		t.Fatalf("чужое заведение должно отвечать как ненайденное: %s", notFound)
	}
}

func TestHandlerProfileMenuButton(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		fb := newFakeBotServer(t)
		users := &stubUsers{lang: lang}
		cat := &stubCatalog{
			places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
			userRatings: []domain.UserRating{
				{Place: true, ID: 5, Name: "Шаурма №1", Context: "Тбилиси", Score: 45},
				{Place: true, ID: 6, Name: "Шаурма №2", Context: "Тбилиси", Score: 44},
			},
			saved: map[int64]bool{5: true},
		}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
		press := func(text string) apiCall {
			before := len(fb.listCalls())
			h.Handle(t.Context(), fb.bot, &models.Update{
				Message: &models.Message{
					Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
					From: &models.User{ID: 10},
					Text: text,
				},
			})
			calls := fb.listCalls()[before:]
			if len(calls) != 1 {
				t.Fatalf("%s (%q): ожидался 1 вызов API, получено %+v", lang, text, calls)
			}
			return calls[0]
		}
		trL := tr(lang)
		profCall := press(trL.btnProfile)
		if markup := fmt.Sprint(profCall.body["reply_markup"]); strings.Contains(markup, trL.btnMap) || !strings.Contains(markup, trL.btnBackMain) {
			t.Fatalf("%s: кнопка меню не открыла нижнюю панель профиля: %+v", lang, profCall)
		}
		if call := press("/saved"); !strings.Contains(fmt.Sprint(call.body["text"]), "Шаурма №1") {
			t.Fatalf("%s: команда сохранённого не показала оценки и метки: %+v", lang, call)
		}
		toggleCall := press(trL.btnPublicNameOff)
		if !strings.Contains(fmt.Sprint(toggleCall.body["text"]), trL.toastPubNameOn) || !strings.Contains(fmt.Sprint(toggleCall.body["reply_markup"]), trL.btnPublicNameOn) {
			t.Fatalf("%s: переключение имени должно обновлять кнопку на %q: %+v", lang, trL.btnPublicNameOn, toggleCall)
		}
		toggleOffCall := press(trL.btnPublicNameOn)
		if !strings.Contains(fmt.Sprint(toggleOffCall.body["text"]), trL.toastPubNameOff) || !strings.Contains(fmt.Sprint(toggleOffCall.body["reply_markup"]), trL.btnPublicNameOff) {
			t.Fatalf("%s: повторное переключение имени должно возвращать %q: %+v", lang, trL.btnPublicNameOff, toggleOffCall)
		}
		if call := press(trL.btnMyCity); !strings.Contains(fmt.Sprint(call.body["reply_markup"]), "usec:1") {
			t.Fatalf("%s: кнопка города не открыла список выбора: %+v", lang, call)
		}
		if call := press(trL.btnLang); !strings.Contains(fmt.Sprint(call.body["reply_markup"]), "lang:ru:p") {
			t.Fatalf("%s: кнопка языка в профиле должна помечать возврат в профиль: %+v", lang, call)
		}
		backCall := press(trL.btnBackMain)
		if markup := fmt.Sprint(backCall.body["reply_markup"]); !strings.Contains(markup, trL.btnNearby) || !strings.Contains(markup, trL.btnProfile) {
			t.Fatalf("%s: кнопка Назад не вернула главное меню: %+v", lang, backCall)
		}
	}

	fb := newFakeBotServer(t)
	h := New(&stubUsers{lang: domain.LangRU}, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_lang_prof", From: models.User{ID: 10}, Data: "lang:en:p"},
	})
	calls := fb.listCalls()
	if last := calls[len(calls)-1]; !strings.Contains(fmt.Sprint(last.body["reply_markup"]), tr(domain.LangEN).btnBackMain) {
		t.Fatalf("смена языка из профиля должна оставлять в нижней панели профиля на новом языке: %+v", last)
	}
	beforeCmdLang := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_lang_cmd", From: models.User{ID: 10}, Data: "lang:ru"},
	})
	cmdCalls := fb.listCalls()[beforeCmdLang:]
	if last := cmdCalls[len(cmdCalls)-1]; !strings.Contains(fmt.Sprint(last.body["reply_markup"]), tr(domain.LangRU).btnNearby) {
		t.Fatalf("смена языка через /lang должна возвращать главное меню: %+v", last)
	}
}

func TestHandlerRatingReminders(t *testing.T) {
	fb := newFakeBotServer(t)
	cat := &stubCatalog{
		places:       []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
		dueReminders: []domain.RatingReminder{{UserID: 77, Lang: domain.LangKA, PlaceID: 5, PlaceName: "გლდანის შაურმა"}},
	}
	users := &stubUsers{lang: domain.LangRU}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	press := func(data string) apiCall {
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_" + data, From: models.User{ID: 10}, Data: data},
		})
		calls := fb.listCalls()
		return calls[len(calls)-1]
	}

	setCall := press("rm:5")
	if !cat.reminders[5] || !strings.Contains(fmt.Sprintf("%+v", setCall), `"rmx:5"`) || !strings.Contains(setCall.body["text"].(string), "2 часа") {
		t.Fatalf("ожидалось создание напоминания через 2 часа: %+v", setCall)
	}

	cat.reminderMorn = true
	mornCall := press("rm:5")
	if !strings.Contains(mornCall.body["text"].(string), "утром") {
		t.Fatalf("ожидалось утреннее напоминание: %+v", mornCall)
	}

	cancelCall := press("rmx:5")
	if cat.reminders[5] || cancelCall.body["text"] != tr(domain.LangRU).reminderCancelledText {
		t.Fatalf("ожидалась отмена напоминания: reminders=%+v call=%+v", cat.reminders, cancelCall)
	}

	cat.placeScores = map[int64]domain.Score{5: 45}
	alreadyRatedCall := press("rm:5")
	if cat.reminders[5] || !strings.Contains(alreadyRatedCall.body["text"].(string), "Шаурма №1") || strings.Contains(fmt.Sprintf("%+v", alreadyRatedCall), `"rmx:5"`) {
		t.Fatalf("для уже оценённого места ожидалась карточка без нового напоминания: %+v", alreadyRatedCall)
	}

	beforeDue := len(fb.listCalls())
	h.sendDueReminders(t.Context(), fb.bot)
	dueCalls := fb.listCalls()[beforeDue:]
	if len(dueCalls) != 1 || fmt.Sprint(dueCalls[0].body["chat_id"]) != "77" || !strings.Contains(dueCalls[0].body["text"].(string), "გლდანის შაურმა") || !strings.Contains(fmt.Sprintf("%+v", dueCalls[0]), `"rp:5"`) {
		t.Fatalf("неожиданная отправка отложенного напоминания: %+v", dueCalls)
	}
}

func TestHandlerBadgeUnlockNotifications(t *testing.T) {
	t.Run("button_rate_once", func(t *testing.T) {
		fb := newFakeBotServer(t)
		prof := domain.AuthorProfile{}
		users := &stubUsers{
			lang:      domain.LangRU,
			profileFn: func() domain.AuthorProfile { return prof },
		}
		cat := &stubCatalog{
			places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}},
		}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
		cat.placeScores = map[int64]domain.Score{}
		prof = domain.AuthorProfile{}
		h.WithBadgeAnimation("animation_file_id")

		step := 0
		users.profileFn = func() domain.AuthorProfile {
			step++
			if step == 1 {
				return domain.AuthorProfile{}
			}
			return domain.AuthorProfile{RatingsCount: 1, PioneeredCount: 1}
		}
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_sp1", From: models.User{ID: 10}, Data: "sp:5:5"},
		})
		calls := fb.listCalls()
		lastText, _ := calls[len(calls)-1].body["text"].(string)
		if lastText != "🎉 <b>Новый бейдж:</b> 🧭 Первооткрыватель" {
			t.Fatalf("ожидалось поздравление с открытием бейджа первооткрывателя: %+v", calls)
		}
		if got := calls[len(calls)-1].body["message_effect_id"]; got != badgeCelebrationEffectID {
			t.Fatalf("ожидался эффект поздравления: %v", got)
		}
		for _, call := range calls {
			if call.method == "sendAnimation" {
				t.Fatal("для бейджа первооткрывателя анимация не предусмотрена")
			}
		}

		beforeRepeat := len(calls)
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_sp2", From: models.User{ID: 10}, Data: "sp:5:4"},
		})
		repeatCalls := fb.listCalls()[beforeRepeat:]
		for _, c := range repeatCalls {
			if txt, _ := c.body["text"].(string); c.method == "sendAnimation" || strings.Contains(txt, "🎉") {
				t.Fatalf("повторное сохранение без нового бейджа не должно отправлять поздравление: %+v", repeatCalls)
			}
		}
		users.profileFn = func() domain.AuthorProfile {
			if cat.placeScores[5] > 0 {
				return domain.AuthorProfile{RatingsCount: 1, PioneeredCount: 1}
			}
			return domain.AuthorProfile{}
		}
		beforeRegain := len(fb.listCalls())
		for _, data := range []string{"xp:5", "sp:5:5"} {
			h.Handle(t.Context(), fb.bot, &models.Update{
				CallbackQuery: &models.CallbackQuery{ID: data, From: models.User{ID: 10}, Data: data},
			})
		}
		for _, c := range fb.listCalls()[beforeRegain:] {
			if txt, _ := c.body["text"].(string); strings.Contains(txt, "🎉") {
				t.Fatal("повторное получение бейджа не должно отправлять поздравление")
			}
		}
	})

	t.Run("widget_dish_rate", func(t *testing.T) {
		fb := newFakeBotServer(t)
		step := 0
		users := &stubUsers{
			lang:      domain.LangEN,
			useWidget: true,
			profileFn: func() domain.AuthorProfile {
				step++
				if step == 1 {
					return domain.AuthorProfile{DishRatingsCount: 4, CitiesRatedCount: 1}
				}
				return domain.AuthorProfile{DishRatingsCount: 5, CitiesRatedCount: 2}
			},
		}
		cat := &stubCatalog{
			dishes: []domain.Dish{{ID: 17, PlaceID: 5, PlaceName: "Shawarma #1", Name: "Classic"}},
		}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
		h.WithBadgeAnimation("animation_file_id")
		h.Handle(t.Context(), fb.bot, &models.Update{
			WidgetQuery: &models.WidgetQuery{
				ID:        "wq_d",
				From:      models.User{ID: 10},
				Chat:      &models.Chat{ID: 10, Type: models.ChatTypePrivate},
				MessageID: 1,
				Data:      "r:d:17:48",
			},
		})
		calls := fb.listCalls()
		lastText, _ := calls[len(calls)-1].body["text"].(string)
		if lastText != "🎉 <b>New badges:</b> 🍽 Menu critic · 🗺 Traveler" {
			t.Fatalf("ожидалось поздравление EN после оценки блюда через виджет: %+v", calls)
		}
		animation := calls[len(calls)-2]
		if animation.method != "sendAnimation" || animation.body["animation"] != "animation_file_id" {
			t.Fatalf("ожидалась анимация перед поздравлением: %+v", animation)
		}
	})

	t.Run("review_with_photo", func(t *testing.T) {
		fb := newFakeBotServer(t)
		step := 0
		users := &stubUsers{
			lang:   domain.LangKA,
			dialog: domain.Dialog{Step: domain.StepDishReview, TargetID: 17},
			profileFn: func() domain.AuthorProfile {
				step++
				if step == 1 {
					return domain.AuthorProfile{TextReviewsCount: 2}
				}
				return domain.AuthorProfile{PhotoReviewsCount: 1, TextReviewsCount: 3}
			},
		}
		cat := &stubCatalog{
			dishes: []domain.Dish{{ID: 17, PlaceID: 5, PlaceName: "შაურმა №1", Name: "კლასიკური"}},
		}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat:    models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From:    &models.User{ID: 10},
				Caption: "გემრიელია",
				Photo:   []models.PhotoSize{{FileID: "ph_ka"}},
			},
		})
		calls := fb.listCalls()
		lastText, _ := calls[len(calls)-1].body["text"].(string)
		if lastText != "🎉 <b>ახალი ნიშნები:</b> 📸 ფოტომონადირე · ✍️ მიმომხილველი" {
			t.Fatalf("ожидалось поздравление KA после сохранения отзыва с фото: %+v", calls)
		}
	})

	t.Run("create_place_mapper", func(t *testing.T) {
		fb := newFakeBotServer(t)
		step := 0
		users := &stubUsers{
			lang:   domain.LangRU,
			dialog: domain.Dialog{Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"}, PlaceName: "Новая точка", DraftID: "draft1"},
			profileFn: func() domain.AuthorProfile {
				step++
				if step == 1 {
					return domain.AuthorProfile{PlacesAdded: 2}
				}
				return domain.AuthorProfile{PlacesAdded: 3}
			},
		}
		cat := &stubCatalog{}
		h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_apf", From: models.User{ID: 10}, Data: "apf:draft1"},
		})
		calls := fb.listCalls()
		lastText, _ := calls[len(calls)-1].body["text"].(string)
		if lastText != "🎉 <b>Новый бейдж:</b> 📍 Картограф" {
			t.Fatalf("ожидалось поздравление с бейджем Картограф при добавлении 3-го заведения: %+v", calls)
		}
	})
}

func TestHandlerRateButtonsBackKeepsNearbyAndConfirmedWidgetHidesStars(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	users.SaveNearby(10, domain.Point{Lat: 41.7, Lon: 44.8})
	cat := &stubCatalog{
		places: []domain.Place{
			{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"},
			{ID: 6, Name: "Эталон", CityID: 1, CityName: "Тбилиси"},
		},
		dishes:      []domain.Dish{{ID: 7, PlaceID: 5, PlaceName: "Шаурма №1", CityID: 1, CityName: "Тбилиси", Name: "Классика"}},
		placeScores: map[int64]domain.Score{5: 40, 6: 45},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	tap := func(data string) apiCall {
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{ID: "cb_" + data, From: models.User{ID: 10}, Data: data},
		})
		calls := fb.listCalls()
		return calls[len(calls)-1]
	}

	plainRate := tap("rp:5")
	plainMarkup := fmt.Sprint(plainRate.body["reply_markup"])
	if plainRate.method != "sendMessage" || !strings.Contains(plainMarkup, "⭐4") || !strings.Contains(plainMarkup, `"style":"primary"`) ||
		!strings.Contains(plainMarkup, `"callback_data":"p:5"`) || strings.Contains(plainMarkup, `"callback_data":"x"`) {
		t.Fatalf("неожиданная клавиатура оценки без виджетов: %s", plainMarkup)
	}

	backCard := tap("p:5")
	if pt, ref := users.CurrentNearby(10); ref == "" || pt.Lat != 41.7 || !strings.Contains(fmt.Sprint(backCard.body["text"]), "Шаурма №1") {
		t.Fatalf("возврат к карточке из оценки должен открыть карточку и сохранить точку «Рядом»: pt=%+v ref=%q card=%+v", pt, ref, backCard)
	}

	users.useWidget = true
	users.probe = true
	probeWidget := tap("rp:5")
	probeMarkup := fmt.Sprint(probeWidget.body["reply_markup"])
	if probeWidget.method != "sendWidget" || !strings.Contains(probeMarkup, "sp:5:4") || !strings.Contains(probeMarkup, `"callback_data":"p:5"`) {
		t.Fatalf("при первой пробе виджета ряд звёзд 1–5 должен оставаться доступным: %+v", probeWidget)
	}

	users.probe = false
	confirmedPlace := tap("rp:5")
	confirmedPlaceMarkup := fmt.Sprint(confirmedPlace.body["reply_markup"])
	if confirmedPlace.method != "sendWidget" || strings.Contains(confirmedPlaceMarkup, "sp:5:") ||
		!strings.Contains(confirmedPlaceMarkup, `"callback_data":"p:5"`) {
		t.Fatalf("под подтверждённым виджетом места не должно быть дублирующего ряда 1–5: %+v", confirmedPlace)
	}

	confirmedDish := tap("rd:7")
	confirmedDishMarkup := fmt.Sprint(confirmedDish.body["reply_markup"])
	if confirmedDish.method != "sendWidget" || strings.Contains(confirmedDishMarkup, "sd:7:") || !strings.Contains(confirmedDishMarkup, `"callback_data":"d:7"`) {
		t.Fatalf("под подтверждённым виджетом блюда должна остаться только кнопка возврата к блюду: %+v", confirmedDish)
	}

	fb.mu.Lock()
	fb.widgetErrStatus = http.StatusBadRequest
	fb.widgetErrDesc = "Bad Request: INPUT_MEDIA_WIDGET_NOT_ALLOWED"
	fb.mu.Unlock()
	fallbackRate := tap("rp:5")
	fallbackMarkup := fmt.Sprint(fallbackRate.body["reply_markup"])
	if fallbackRate.method != "sendMessage" || !strings.Contains(fallbackMarkup, "sp:5:4") || !strings.Contains(fallbackMarkup, "⭐4") {
		t.Fatalf("при ошибке отправки виджета текстовый фоллбэк обязан вернуть ряд звёзд 1–5: %+v", fallbackRate)
	}
}

func TestHandlerTextRatingEditInPlace(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{
		places: []domain.Place{
			{ID: 1, Name: "Южная", CityID: 1, CityName: "Тбилиси"},
			{ID: 2, Name: "Северная", CityID: 1, CityName: "Тбилиси"},
			{ID: 5, Name: "Новинка", CityID: 1, CityName: "Тбилиси"},
		},
		dishes:      []domain.Dish{{ID: 7, PlaceID: 5, PlaceName: "Новинка", CityID: 1, CityName: "Тбилиси", Name: "Классика"}},
		placeScores: map[int64]domain.Score{1: 30, 2: 46},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	chat := models.Chat{ID: 10, Type: models.ChatTypePrivate}
	textMsg := &models.Message{ID: 50, Chat: chat, Text: "Оцени «Новинка» от 1 до 5"}

	tapOn := func(msg *models.Message, data string) []apiCall {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{
				ID:      "cb_" + data,
				From:    models.User{ID: 10},
				Data:    data,
				Message: models.MaybeInaccessibleMessage{Message: msg},
			},
		})
		return fb.listCalls()[before:]
	}

	badgeStep := 0
	users.profileFn = func() domain.AuthorProfile {
		badgeStep++
		if badgeStep == 1 {
			return domain.AuthorProfile{}
		}
		return domain.AuthorProfile{RatingsCount: 1, PioneeredCount: 1}
	}
	placeCalls := tapOn(textMsg, "sp:5:5")
	if len(placeCalls) != 3 || placeCalls[1].method != "editMessageText" || placeCalls[1].body["message_id"] != "50" ||
		!strings.Contains(fmt.Sprint(placeCalls[1].body["text"]), "5.0") ||
		placeCalls[2].method != "sendMessage" || !strings.Contains(fmt.Sprint(placeCalls[2].body["text"]), "🎉") {
		t.Fatalf("текстовая оценка места должна обновить исходное сообщение и отдельно прислать новый бейдж: %+v", placeCalls)
	}
	users.profileFn = nil

	dishMsg := &models.Message{ID: 51, Chat: chat, Text: "Оцени «Классика» от 1 до 5"}
	dishCalls := tapOn(dishMsg, "sd:7:4")
	if len(dishCalls) != 2 || dishCalls[1].method != "editMessageText" || dishCalls[1].body["message_id"] != "51" ||
		!strings.Contains(fmt.Sprint(dishCalls[1].body["text"]), "4.0") {
		t.Fatalf("текстовая оценка блюда должна обновиться в том же сообщении: %+v", dishCalls)
	}

	widgetMsg := &models.Message{ID: 60, Chat: chat, Widget: &models.Widget{}, Caption: "Оцени «Новинка»"}
	wCalls := tapOn(widgetMsg, "sp:5:4")
	if len(wCalls) != 2 || wCalls[1].method != "sendMessage" {
		t.Fatalf("кнопка под виджетом должна отправлять новое текстовое сообщение: %+v", wCalls)
	}

	fb.mu.Lock()
	fb.editTextErrDesc = "Bad Request: message is not modified"
	fb.mu.Unlock()
	notModCalls := tapOn(textMsg, "sp:5:4")
	if len(notModCalls) != 2 || notModCalls[1].method != "editMessageText" {
		t.Fatalf("ответ message is not modified не должен порождать дубликат sendMessage: %+v", notModCalls)
	}

	fb.mu.Lock()
	fb.editTextErrDesc = "Bad Request: message can't be edited"
	fb.mu.Unlock()
	fCalls := tapOn(textMsg, "sp:5:5")
	if len(fCalls) != 3 || fCalls[1].method != "editMessageText" || fCalls[2].method != "sendMessage" {
		t.Fatalf("при невозможности редактирования ожидался фоллбэк на sendMessage: %+v", fCalls)
	}

	fb.mu.Lock()
	fb.editTextStatus = http.StatusInternalServerError
	fb.editTextErrDesc = "Internal Server Error"
	fb.mu.Unlock()
	saveTransient := tapOn(textMsg, "sp:5:3")
	if len(saveTransient) != 3 || saveTransient[1].method != "editMessageText" || saveTransient[2].method != "sendMessage" || cat.placeScores[5] != 30 {
		t.Fatalf("после записи оценки в базу сбой editMessageText (500) обязан доставить подтверждение через sendMessage: %+v", saveTransient)
	}
}

func TestHandlerCardInlineStars(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	ratedAt := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	cat := &stubCatalog{
		places: []domain.Place{
			{
				ID:          5,
				Name:        "Новинка",
				CityID:      1,
				CityName:    "Тбилиси",
				Rating:      domain.Rating{Score: 45, Count: 2},
				LastRatedAt: &ratedAt,
			},
			{
				ID:       6,
				Name:     "С фото",
				CityID:   1,
				CityName: "Тбилиси",
				Reviews:  []domain.Review{{UserID: 1, Score: 50, Text: "Топ", PhotoFileID: "ph_place"}},
			},
			{
				ID:       8,
				Name:     strings.Repeat("а", maxCaptionRunes),
				CityID:   1,
				CityName: "Тбилиси",
			},
		},
		dishes: []domain.Dish{
			{ID: 7, PlaceID: 5, PlaceName: "Новинка", CityID: 1, CityName: "Тбилиси", Name: "Классика"},
			{ID: 9, PlaceID: 6, PlaceName: "С фото", CityID: 1, CityName: "Тбилиси", Name: "С сыром", Reviews: []domain.Review{{UserID: 1, Score: 50, Text: "Вкусно", PhotoFileID: "ph_dish"}}},
		},
		mergedInto: map[int64]int64{15: 5},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	chat := models.Chat{ID: 10, Type: models.ChatTypePrivate}

	tap := func(msg *models.Message, data string) []apiCall {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			CallbackQuery: &models.CallbackQuery{
				ID:      "cb_" + data,
				From:    models.User{ID: 10},
				Data:    data,
				Message: models.MaybeInaccessibleMessage{Message: msg},
			},
		})
		return fb.listCalls()[before:]
	}

	widgetPlace := tap(nil, "p:5")
	widgetDish := tap(nil, "d:7")
	if !strings.Contains(fmt.Sprint(widgetPlace[1].body["reply_markup"]), `"rp:5"`) || strings.Contains(fmt.Sprint(widgetPlace[1].body["reply_markup"]), `"spc:5:1"`) {
		t.Fatalf("клиент с виджетом должен сохранять кнопку rp:5 на карточке места: %+v", widgetPlace)
	}
	if !strings.Contains(fmt.Sprint(widgetDish[1].body["reply_markup"]), `"rd:7"`) || strings.Contains(fmt.Sprint(widgetDish[1].body["reply_markup"]), `"sdc:7:1"`) {
		t.Fatalf("клиент с виджетом должен сохранять кнопку rd:7 на карточке блюда: %+v", widgetDish)
	}

	users.useWidget = false
	plainPlace := tap(nil, "p:5")
	plainDish := tap(nil, "d:7")
	if !strings.Contains(fmt.Sprint(plainPlace[1].body["reply_markup"]), `"spc:5:1"`) || strings.Contains(fmt.Sprint(plainPlace[1].body["reply_markup"]), `"rp:5"`) {
		t.Fatalf("клиент без виджета должен получать звёзды spc на карточке места: %+v", plainPlace)
	}
	if !strings.Contains(fmt.Sprint(plainDish[1].body["reply_markup"]), `"sdc:7:1"`) || strings.Contains(fmt.Sprint(plainDish[1].body["reply_markup"]), `"rd:7"`) {
		t.Fatalf("клиент без виджета должен получать звёзды sdc на карточке блюда: %+v", plainDish)
	}

	textPlaceMsg := &models.Message{ID: 70, Chat: chat, Text: "Новинка"}
	placeCalls := tap(textPlaceMsg, "spc:15:4")
	if len(placeCalls) != 2 || placeCalls[0].method != "answerCallbackQuery" ||
		placeCalls[0].body["text"] != "✅ Оценка 4.0 сохранена" ||
		placeCalls[1].method != "editMessageText" || placeCalls[1].body["message_id"] != "70" {
		t.Fatalf("ожидались toast и editMessageText карточки места: %+v", placeCalls)
	}
	if cat.placeScores[5] != 40 {
		t.Fatalf("ожидалось сохранение оценки по целевому ID 5 после merge: %+v", cat.placeScores)
	}
	placeText := fmt.Sprint(placeCalls[1].body["text"])
	placeMarkup := fmt.Sprint(placeCalls[1].body["reply_markup"])
	if !strings.Contains(placeText, "Моя оценка: <b>4.0</b>") || !strings.Contains(placeMarkup, `"rvp:5"`) || !strings.Contains(placeMarkup, `"spc:5:4"`) || !strings.Contains(placeMarkup, `"style":"primary"`) {
		t.Fatalf("карточка места не обновила оценку, стиль или кнопку rvp: text=%s markup=%s", placeText, placeMarkup)
	}

	textDishMsg := &models.Message{ID: 71, Chat: chat, Text: "Классика"}
	dishCalls := tap(textDishMsg, "sdc:7:5")
	if len(dishCalls) != 2 || dishCalls[0].method != "answerCallbackQuery" ||
		dishCalls[0].body["text"] != "✅ Оценка 5.0 сохранена" ||
		dishCalls[1].method != "editMessageText" || dishCalls[1].body["message_id"] != "71" {
		t.Fatalf("ожидались toast и editMessageText карточки блюда: %+v", dishCalls)
	}
	if cat.dishScores[7] != 50 {
		t.Fatalf("ожидалось сохранение оценки блюда 7: %+v", cat.dishScores)
	}
	dishText := fmt.Sprint(dishCalls[1].body["text"])
	dishMarkup := fmt.Sprint(dishCalls[1].body["reply_markup"])
	if !strings.Contains(dishText, "Моя оценка: <b>5.0</b>") || !strings.Contains(dishMarkup, `"rvd:7"`) || !strings.Contains(dishMarkup, `"sdc:7:5"`) || !strings.Contains(dishMarkup, `"style":"primary"`) {
		t.Fatalf("карточка блюда не обновила оценку, стиль или кнопку rvd: text=%s markup=%s", dishText, dishMarkup)
	}

	photoPlaceMsg := &models.Message{ID: 72, Chat: chat, Caption: "С фото"}
	photoPlaceCalls := tap(photoPlaceMsg, "spc:6:3")
	if len(photoPlaceCalls) != 2 || photoPlaceCalls[0].method != "answerCallbackQuery" ||
		photoPlaceCalls[0].body["text"] != "✅ Оценка 3.0 сохранена" ||
		photoPlaceCalls[1].method != "editMessageCaption" || photoPlaceCalls[1].body["message_id"] != "72" {
		t.Fatalf("ожидались toast и editMessageCaption фото-карточки места: %+v", photoPlaceCalls)
	}
	photoCaption := fmt.Sprint(photoPlaceCalls[1].body["caption"])
	photoMarkup := fmt.Sprint(photoPlaceCalls[1].body["reply_markup"])
	if !strings.Contains(photoCaption, "Моя оценка: <b>3.0</b>") || !strings.Contains(photoMarkup, `"rvp:6"`) || !strings.Contains(photoMarkup, `"style":"primary"`) {
		t.Fatalf("подпись фото-карточки места не обновилась: caption=%s markup=%s", photoCaption, photoMarkup)
	}

	photoDishMsg := &models.Message{ID: 73, Chat: chat, Caption: "С сыром"}
	photoDishCalls := tap(photoDishMsg, "sdc:9:2")
	if len(photoDishCalls) != 2 || photoDishCalls[1].method != "editMessageCaption" ||
		!strings.Contains(fmt.Sprint(photoDishCalls[1].body["caption"]), "Моя оценка: <b>2.0</b>") ||
		!strings.Contains(fmt.Sprint(photoDishCalls[1].body["reply_markup"]), `"rvd:9"`) {
		t.Fatalf("ожидалось обновление editMessageCaption фото-карточки блюда: %+v", photoDishCalls)
	}

	fb.mu.Lock()
	fb.rejectTgTime = true
	fb.mu.Unlock()
	tgTimeCalls := tap(textPlaceMsg, "spc:5:5")
	if len(tgTimeCalls) != 3 || tgTimeCalls[1].method != "editMessageText" || tgTimeCalls[2].method != "editMessageText" ||
		strings.Contains(fmt.Sprint(tgTimeCalls[2].body["text"]), "<tg-time") {
		t.Fatalf("при отказе tg-time ожидался повтор editMessageText без тега tg-time: %+v", tgTimeCalls)
	}
	fb.mu.Lock()
	fb.rejectTgTime = false
	fb.editTextErrDesc = "Bad Request: message is not modified"
	fb.mu.Unlock()
	notModCalls := tap(textPlaceMsg, "spc:5:4")
	if len(notModCalls) != 2 || notModCalls[1].method != "editMessageText" {
		t.Fatalf("message is not modified не должен вызывать фоллбэк sendMessage: %+v", notModCalls)
	}

	fb.mu.Lock()
	fb.editTextErrDesc = "Bad Request: message can't be edited"
	fb.editCaptionErrDesc = "Bad Request: message can't be edited"
	fb.mu.Unlock()
	textFallback := tap(textDishMsg, "sdc:7:4")
	if len(textFallback) != 3 || textFallback[1].method != "editMessageText" || textFallback[2].method != "sendMessage" ||
		!strings.Contains(fmt.Sprint(textFallback[2].body["text"]), "Оценка 4.0 сохранена") ||
		!strings.Contains(fmt.Sprint(textFallback[2].body["reply_markup"]), `"rvd:7"`) {
		t.Fatalf("при сбое editMessageText ожидался фоллбэк rateSavedView: %+v", textFallback)
	}
	capFallback := tap(photoDishMsg, "sdc:9:4")
	if len(capFallback) != 3 || capFallback[1].method != "editMessageCaption" || capFallback[2].method != "sendMessage" ||
		!strings.Contains(fmt.Sprint(capFallback[2].body["text"]), "Оценка 4.0 сохранена") ||
		!strings.Contains(fmt.Sprint(capFallback[2].body["reply_markup"]), `"rvd:9"`) {
		t.Fatalf("при сбое editMessageCaption ожидался фоллбэк rateSavedView: %+v", capFallback)
	}

	fb.mu.Lock()
	fb.editTextErrDesc = ""
	fb.editCaptionErrDesc = ""
	fb.mu.Unlock()
	longPhotoMsg := &models.Message{ID: 74, Chat: chat, Caption: "Слишком длинная подпись"}
	longCapFallback := tap(longPhotoMsg, "spc:8:5")
	if len(longCapFallback) != 2 || longCapFallback[1].method != "sendMessage" ||
		!strings.Contains(fmt.Sprint(longCapFallback[1].body["text"]), "Оценка 5.0 сохранена") {
		t.Fatalf("при превышении maxCaptionRunes ожидался фоллбэк без editMessageCaption: %+v", longCapFallback)
	}

	badgeStep := 0
	users.profileFn = func() domain.AuthorProfile {
		badgeStep++
		if badgeStep == 1 {
			return domain.AuthorProfile{}
		}
		return domain.AuthorProfile{RatingsCount: 1, PioneeredCount: 1}
	}
	badgeCalls := tap(textPlaceMsg, "spc:5:5")
	if len(badgeCalls) != 3 || badgeCalls[1].method != "editMessageText" || badgeCalls[2].method != "sendMessage" || !strings.Contains(fmt.Sprint(badgeCalls[2].body["text"]), "🎉") {
		t.Fatalf("ожидалось отдельное уведомление о новом бейдже: %+v", badgeCalls)
	}
	users.profileFn = nil

	delPlaceCalls := tap(textPlaceMsg, "spc:5:5")
	if len(delPlaceCalls) != 2 || delPlaceCalls[0].method != "answerCallbackQuery" ||
		delPlaceCalls[0].body["text"] != tr(domain.LangRU).ratingDeletedText ||
		delPlaceCalls[1].method != "editMessageText" ||
		cat.placeScores[5] != 0 ||
		strings.Contains(fmt.Sprint(delPlaceCalls[1].body["text"]), "Моя оценка:") ||
		strings.Contains(fmt.Sprint(delPlaceCalls[1].body["reply_markup"]), `"style":"primary"`) {
		t.Fatalf("повторное нажатие на ту же оценку места должно удалять её на месте: calls=%+v scores=%+v", delPlaceCalls, cat.placeScores)
	}

	delDishCalls := tap(photoDishMsg, "sdc:9:4")
	if len(delDishCalls) != 2 || delDishCalls[0].method != "answerCallbackQuery" ||
		delDishCalls[0].body["text"] != tr(domain.LangRU).ratingDeletedText ||
		delDishCalls[1].method != "editMessageCaption" ||
		cat.dishScores[9] != 0 ||
		strings.Contains(fmt.Sprint(delDishCalls[1].body["caption"]), "Моя оценка:") {
		t.Fatalf("повторное нажатие на ту же оценку блюда должно удалять её на фото-карточке: calls=%+v scores=%+v", delDishCalls, cat.dishScores)
	}

	for _, badData := range []string{"spc:5:0", "spc:5:6", "spc:0:3", "sdc:7:bad"} {
		badCalls := tap(textPlaceMsg, badData)
		if len(badCalls) != 1 || badCalls[0].method != "answerCallbackQuery" || badCalls[0].body["text"] != nil {
			t.Fatalf("некорректный callback %s должен отвечать пустым answerCallbackQuery: %+v", badData, badCalls)
		}
	}

	errCalls := tap(textPlaceMsg, "spc:999:3")
	if len(errCalls) != 2 || errCalls[0].method != "answerCallbackQuery" || errCalls[0].body["text"] != nil || errCalls[1].method != "sendMessage" {
		t.Fatalf("ошибка каталога должна отвечать пустым answerCallbackQuery и отправлять ошибку: %+v", errCalls)
	}
}

func TestColdProfileUsesTextWhenPhotoRequestIsSlow(t *testing.T) {
	fb := newFakeBotServer(t)
	fb.sendPhotoWait = true
	users := &stubUsers{lang: domain.LangRU, dialog: domain.Dialog{Step: domain.StepPlaceName}}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).
		WithMapURL("https://map.example.test/").WithProfilePhoto([]byte("jpeg"))
	h.cacheProfilePhotoID("cached_photo")

	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	h.Handle(ctx, fb.bot, &models.Update{Message: &models.Message{
		Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
		From: &models.User{ID: 10},
		Text: tr(domain.LangRU).btnProfile,
	}})

	calls := fb.listCalls()
	if len(calls) != 2 || calls[0].method != "sendPhoto" || calls[0].body["photo"] != "cached_photo" ||
		calls[1].method != "sendMessage" || !strings.Contains(fmt.Sprint(calls[1].body["text"]), "Твой профиль") ||
		!strings.Contains(fmt.Sprint(calls[1].body["reply_markup"]), tr(domain.LangRU).btnBackMain) {
		t.Fatalf("slow optional photo should not delay profile text or send a menu API request: %+v", calls)
	}
	if ctx.Err() != nil || users.dialog.Step != domain.StepNone || h.cachedProfilePhotoID() != "cached_photo" {
		t.Fatalf("expected usable request, cleared dialog, unchanged cache: %v, %+v, %q", ctx.Err(), users.dialog, h.cachedProfilePhotoID())
	}
}

func TestHandlerProfilePhoto(t *testing.T) {
	fb := newFakeBotServer(t)
	fb.sendPhotoFileID = "logo_file_1"
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).WithProfilePhoto([]byte("jpeg-bytes"))

	openProfile := func() []apiCall {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From: &models.User{ID: 10},
				Text: tr(domain.LangRU).btnProfile,
			},
		})
		return fb.listCalls()[before:]
	}

	first := openProfile()
	if len(first) != 1 || first[0].method != "sendPhoto" || first[0].body["photo_filename"] != "logo.jpg" ||
		!strings.Contains(fmt.Sprint(first[0].body["caption"]), "Твой профиль") ||
		strings.Contains(fmt.Sprint(first[0].body["reply_markup"]), tr(domain.LangRU).btnMap) {
		t.Fatalf("первый показ профиля должен загрузить logo.jpg с подписью и нижней клавиатурой: %+v", first)
	}

	second := openProfile()
	if len(second) != 1 || second[0].method != "sendPhoto" || second[0].body["photo"] != "logo_file_1" || second[0].body["photo_filename"] != nil {
		t.Fatalf("повторный показ профиля должен использовать кэшированный file_id: %+v", second)
	}

	fb.mu.Lock()
	fb.sendPhotoFileID = "logo_file_2"
	fb.sendPhotoErrFn = func(body map[string]any) string {
		if body["photo"] == "logo_file_1" {
			return "Bad Request: wrong file identifier"
		}
		return ""
	}
	fb.mu.Unlock()

	recovered := openProfile()
	if len(recovered) != 2 || recovered[0].method != "sendPhoto" || recovered[0].body["photo"] != "logo_file_1" ||
		recovered[1].method != "sendPhoto" || recovered[1].body["photo_filename"] != "logo.jpg" ||
		h.cachedProfilePhotoID() != "logo_file_2" {
		t.Fatalf("при устаревшем file_id ожидалась повторная загрузка и обновление кэша: calls=%+v cached=%q", recovered, h.cachedProfilePhotoID())
	}

	fb.mu.Lock()
	fb.sendPhotoErrFn = nil
	fb.mu.Unlock()

	beforeToggle := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:   "q_pub_photo",
			From: models.User{ID: 10},
			Data: "pubname",
			Message: models.MaybeInaccessibleMessage{
				Type: models.MaybeInaccessibleMessageTypeMessage,
				Message: &models.Message{
					ID:      88,
					Date:    1,
					Chat:    models.Chat{ID: 10, Type: models.ChatTypePrivate},
					Caption: "👤 Твой профиль в Шавометре",
					Photo:   []models.PhotoSize{{FileID: "logo_file_2"}},
				},
			},
		},
	})
	toggleCalls := fb.listCalls()[beforeToggle:]
	if len(toggleCalls) != 2 || toggleCalls[0].method != "answerCallbackQuery" ||
		toggleCalls[1].method != "editMessageCaption" ||
		!strings.Contains(fmt.Sprint(toggleCalls[1].body["caption"]), "Имя видно") ||
		toggleCalls[1].body["reply_markup"] != nil {
		t.Fatalf("переключение имени на старом фото-профиле должно обновлять editMessageCaption без inline-кнопок: %+v", toggleCalls)
	}

	fb.mu.Lock()
	fb.sendPhotoErrFn = func(map[string]any) string {
		return "Bad Request: photo upload failed"
	}
	fb.mu.Unlock()

	fallback := openProfile()
	lastFallback := fallback[len(fallback)-1]
	if len(fallback) != 3 || lastFallback.method != "sendMessage" || !strings.Contains(fmt.Sprint(lastFallback.body["text"]), "Твой профиль") {
		t.Fatalf("при ошибке sendPhoto ожидался фоллбэк на текст: %+v", fallback)
	}
}

func TestUserMainMenuCompact(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		for _, useWidget := range []bool{true, false} {
			users := &stubUsers{lang: lang, useWidget: useWidget}
			h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
			menu := h.userMainMenu(t.Context(), 10, lang)
			if len(menu.Keyboard) != 1 || len(menu.Keyboard[0]) != 3 {
				t.Fatalf("%s, widget=%t: ожидался один ряд из трёх кнопок: %+v", lang, useWidget, menu.Keyboard)
			}
			msg := tr(lang)
			row := menu.Keyboard[0]
			if row[0].Text != msg.btnAddMenu || row[1].Text != msg.btnRandomPlace || row[2].Text != msg.btnProfile ||
				row[0].WebApp != nil || row[2].WebApp != nil || (row[1].WebApp != nil) == useWidget ||
				row[0].RequestLocation || row[1].RequestLocation || row[2].RequestLocation {
				t.Fatalf("%s, widget=%t: неожиданные кнопки: %+v", lang, useWidget, row)
			}
		}
	}
}

func TestHandlerMenuButtonAndCleanNearbyPanelOnly(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true, admin: true}
	cat := &stubCatalog{places: []domain.Place{{ID: 5, Name: "Шаурма №1", Distance: 150, Point: &domain.Point{Lat: 41.71, Lon: 44.82}}}}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")

	sendBack := func() []apiCall {
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From: &models.User{ID: 10},
				Text: tr(domain.LangRU).btnBackMain,
			},
		})
		return fb.listCalls()[before:]
	}

	widgetCalls := sendBack()
	widgetMarkup := fmt.Sprint(widgetCalls[len(widgetCalls)-1].body["reply_markup"])
	if len(widgetCalls) != 2 || widgetCalls[0].method != "setChatMenuButton" ||
		!strings.Contains(fmt.Sprint(widgetCalls[0].body["menu_button"]), `"type":"default"`) ||
		widgetCalls[1].method != "sendMessage" ||
		strings.Contains(widgetMarkup, "mode=nearby") || strings.Contains(widgetMarkup, tr(domain.LangRU).btnNearby) ||
		strings.Contains(widgetMarkup, `"request_location":true`) || !strings.Contains(widgetMarkup, tr(domain.LangRU).btnRandomPlace) {
		t.Fatalf("сохраняется основная кнопка Telegram, дублирующего поиска снизу нет: %+v", widgetCalls)
	}

	users.useWidget = false
	oldCalls := sendBack()
	ruMsg := tr(domain.LangRU)
	oldMarkup := fmt.Sprint(oldCalls[0].body["reply_markup"])
	if len(oldCalls) != 1 || oldCalls[0].method != "sendMessage" ||
		strings.Contains(oldMarkup, ruMsg.btnNearby) ||
		strings.Contains(oldMarkup, "mode=nearby") ||
		strings.Contains(oldMarkup, `"request_location":true`) ||
		!strings.Contains(oldMarkup, ruMsg.btnAddMenu) ||
		!strings.Contains(oldMarkup, ruMsg.btnProfile) ||
		!strings.Contains(oldMarkup, "view=discover") {
		t.Fatalf("клиент без виджетов сохраняет Мэтч, добавление и профиль без дублирования поиска: %+v", oldCalls)
	}

	repeatCalls := sendBack()
	if len(repeatCalls) != 1 || repeatCalls[0].method != "sendMessage" {
		t.Fatalf("повторный запрос не должен повторно вызывать setChatMenuButton: %+v", repeatCalls)
	}

	beforeLoc := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:     &models.User{ID: 10},
			Location: &models.Location{Latitude: 41.7151, Longitude: 44.8271},
		},
	})
	locCalls := fb.listCalls()[beforeLoc:]
	if len(locCalls) != 1 || locCalls[0].method != "sendMessage" ||
		strings.Contains(fmt.Sprint(locCalls[0].body["text"]), "Найдено") ||
		strings.Contains(fmt.Sprint(locCalls[0].body["text"]), "без оценок") ||
		!strings.Contains(fmt.Sprint(locCalls[0].body["reply_markup"]), `"style":"primary"`) ||
		!strings.Contains(fmt.Sprint(locCalls[0].body["reply_markup"]), "nearby=") {
		t.Fatalf("геопозиция из меню без виджетов должна слать одно чистое сообщение с синей кнопкой карты: %+v", locCalls)
	}

	beforeLang := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_lang", From: models.User{ID: 10}, Data: "lang:en"},
	})
	langCalls := fb.listCalls()[beforeLang:]
	enMsg := tr(domain.LangEN)
	hasMenuCall := false
	hasEnReplyWithoutNearby := false
	for _, c := range langCalls {
		if c.method == "setChatMenuButton" {
			hasMenuCall = true
		}
		if c.method == "sendMessage" {
			markup := fmt.Sprint(c.body["reply_markup"])
			if !strings.Contains(markup, enMsg.btnNearby) && strings.Contains(markup, "lang=en") {
				hasEnReplyWithoutNearby = true
			}
		}
	}
	if hasMenuCall || !hasEnReplyWithoutNearby {
		t.Fatalf("смена языка должна обновить Мэтч на lang=en, не возвращая дубликат поиска: %+v", langCalls)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/cancel",
		},
	})
	beforeNearby := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: "/nearby",
		},
	})
	nearbyCalls := fb.listCalls()[beforeNearby:]
	if len(nearbyCalls) != 1 || nearbyCalls[0].body["text"] != enMsg.askNearbyText ||
		!strings.Contains(fmt.Sprint(nearbyCalls[0].body["reply_markup"]), `"request_location":true`) {
		t.Fatalf("команда /nearby должна оставаться рабочим запасным вариантом: %+v", nearbyCalls)
	}

	users.useWidget = true
	beforeMode := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb_wmode", From: models.User{ID: 10}, Data: "wmode:2"},
	})
	modeCalls := fb.listCalls()[beforeMode:]
	hasMenuCall = false
	for _, c := range modeCalls {
		if c.method == "setChatMenuButton" {
			hasMenuCall = true
		}
	}
	if hasMenuCall {
		t.Fatalf("переключение режима не должно снова трогать MenuButton: %+v", modeCalls)
	}

	fbNoMap := newFakeBotServer(t)
	hNoMap := New(&stubUsers{lang: domain.LangRU, useWidget: false}, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	hNoMap.Handle(t.Context(), fbNoMap.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: ruMsg.btnBackMain,
		},
	})
	noMapCalls := fbNoMap.listCalls()
	if len(noMapCalls) != 1 || noMapCalls[0].method != "sendMessage" ||
		!strings.Contains(fmt.Sprint(noMapCalls[0].body["reply_markup"]), ruMsg.btnNearby) ||
		!strings.Contains(fmt.Sprint(noMapCalls[0].body["reply_markup"]), `"request_location":true`) {
		t.Fatalf("без MAP_PUBLIC_URL клиент без виджетов должен сохранять кнопку рядом в меню: %+v", noMapCalls)
	}
}

func TestHandlerMapCityFallbackOpensCityList(t *testing.T) {
	fb := newFakeBotServer(t)
	h := New(&stubUsers{lang: domain.LangRU}, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).
		WithMapURL("https://map.example.test/")
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat:     models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From:     &models.User{ID: 10},
			Text:     "/start map_cities",
			Entities: []models.MessageEntity{{Type: models.MessageEntityTypeBotCommand, Offset: 0, Length: 6}},
		},
	})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	if last.method != "sendMessage" || !strings.Contains(fmt.Sprint(last.body["reply_markup"]), "Тбилиси") ||
		strings.Contains(fmt.Sprint(last.body["reply_markup"]), `"request_location":true`) {
		t.Fatalf("ссылка выбора города должна открыть список без запроса геопозиции: %+v", calls)
	}
}

func TestWidgetBreakerAndEnvSwitch(t *testing.T) {
	fb := newFakeBotServer(t)
	fb.widgetErrStatus = http.StatusBadRequest
	fb.widgetErrDesc = "Bad Request: INPUT_MEDIA_WIDGET_NOT_ALLOWED"
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	cat := &stubCatalog{places: []domain.Place{{ID: 1, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}}}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	h.widgetBreaker.now = func() time.Time { return now }

	countSendWidget := func(calls []apiCall) int {
		n := 0
		for _, c := range calls {
			if c.method == "sendWidget" {
				n++
			}
		}
		return n
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb1", From: models.User{ID: 10}, Data: "c:1"},
	})
	firstCalls := fb.listCalls()
	if countSendWidget(firstCalls) != 1 || firstCalls[len(firstCalls)-1].method != "sendMessage" {
		t.Fatalf("первая попытка должна ударить в sendWidget и откатиться в текст: %+v", firstCalls)
	}
	if users.markedUnsupported != 0 || !h.widgetBreaker.status().Paused {
		t.Fatalf("INPUT_MEDIA_WIDGET_NOT_ALLOWED должен открыть глобальную паузу без пометки клиента: marked=%d status=%+v", users.markedUnsupported, h.widgetBreaker.status())
	}

	beforePaused := len(fb.listCalls())
	now = now.Add(time.Hour)
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb2", From: models.User{ID: 10}, Data: "c:1"},
	})
	pausedCalls := fb.listCalls()[beforePaused:]
	if countSendWidget(pausedCalls) != 0 || pausedCalls[len(pausedCalls)-1].method != "sendMessage" {
		t.Fatalf("во время паузы sendWidget не должен вызываться: %+v", pausedCalls)
	}

	fb.mu.Lock()
	fb.widgetErrStatus = 0
	fb.widgetErrDesc = ""
	fb.mu.Unlock()
	now = now.Add(5 * time.Hour)
	beforeProbe := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb3", From: models.User{ID: 10}, Data: "c:1"},
	})
	probeCalls := fb.listCalls()[beforeProbe:]
	if countSendWidget(probeCalls) != 1 || probeCalls[len(probeCalls)-1].method != "sendWidget" || h.widgetBreaker.status().Paused {
		t.Fatalf("после 6 часов проба должна оживить виджеты: calls=%+v status=%+v", probeCalls, h.widgetBreaker.status())
	}

	hDisabled := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithWidgetsDisabled(true)
	beforeDisabled := len(fb.listCalls())
	hDisabled.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "cb4", From: models.User{ID: 10}, Data: "c:1"},
	})
	disabledCalls := fb.listCalls()[beforeDisabled:]
	if countSendWidget(disabledCalls) != 0 || disabledCalls[len(disabledCalls)-1].method != "sendMessage" {
		t.Fatalf("при WIDGETS_DISABLED=true виджеты не должны отправляться: %+v", disabledCalls)
	}
	if !hDisabled.inlineCardStars(t.Context(), 10) {
		t.Fatal("при WIDGETS_DISABLED=true карточки должны переходить в резервный режим")
	}
}

func TestHandlerAdminWidgetStatusAndRecheck(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:           domain.LangRU,
		admin:          true,
		widgetMode:     domain.WidgetModeAuto,
		webAppVersion:  "9.6",
		unseenFallback: true,
	}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).WithWidgetsDisabled(false)
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	h.widgetBreaker.now = func() time.Time { return now }
	h.widgetBreaker.record(false, true)

	from := models.User{ID: 10}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &from, Text: "/widgets"},
	})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	text := fmt.Sprint(last.body["text"])
	markup := fmt.Sprint(last.body["reply_markup"])
	for _, want := range []string{widgetModeAutoName, "9.6", "UnseenFallback: <b>да</b>", "INPUT_MEDIA_WIDGET_NOT_ALLOWED", "6 ч"} {
		if !strings.Contains(text, want) {
			t.Fatalf("в админ-статусе /widgets отсутствует %q: %s", want, text)
		}
	}
	if !strings.Contains(markup, `"callback_data":"wg:recheck"`) {
		t.Fatalf("при активной паузе нужна кнопка «Проверить снова»: %s", markup)
	}
	if !strings.Contains(markup, `"callback_data":"wg:all:0"`) || !strings.Contains(markup, `"callback_data":"wg:me:-1"`) {
		t.Fatalf("в карточке нет строк личного и глобального режима: %s", markup)
	}

	panelMsg := &models.Message{ID: 77, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, Text: text}
	beforeRecheck := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{
			ID:      "cb_recheck",
			From:    from,
			Data:    "wg:recheck",
			Message: models.MaybeInaccessibleMessage{Message: panelMsg},
		},
	})
	recheckCalls := fb.listCalls()[beforeRecheck:]
	if h.widgetBreaker.status().Paused || users.resetAdminWidgetChecks != 1 {
		t.Fatalf("кнопка «Проверить снова» должна сбросить паузу и пробу: paused=%v resets=%d", h.widgetBreaker.status().Paused, users.resetAdminWidgetChecks)
	}
	var editedText, editedMarkup string
	answerCount := 0
	answeredWithToast := false
	for _, c := range recheckCalls {
		if c.method == "editMessageText" {
			editedText = fmt.Sprint(c.body["text"])
			editedMarkup = fmt.Sprint(c.body["reply_markup"])
		}
		if c.method == "answerCallbackQuery" {
			answerCount++
			if strings.Contains(fmt.Sprint(c.body["text"]), widgetPauseResetToast) {
				answeredWithToast = true
			}
		}
	}
	if answerCount != 1 || !answeredWithToast || strings.Contains(editedText, "INPUT_MEDIA_WIDGET_NOT_ALLOWED") || !strings.Contains(editedText, "UnseenFallback: <b>нет</b>") || strings.Contains(editedMarkup, "wg:recheck") {
		t.Fatalf("после сброса нужен 1 answerCallbackQuery с тостом и обновлённый статус без паузы: answers=%d toast=%v text=%q markup=%q", answerCount, answeredWithToast, editedText, editedMarkup)
	}
}

func TestHandlerGlobalWidgetModeResetsPause(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, admin: true, widgetGlobalMode: domain.WidgetModeOff}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	now := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	h.widgetBreaker.now = func() time.Time { return now }
	h.widgetBreaker.record(false, true)
	from := models.User{ID: 10}
	panelMsg := &models.Message{ID: 78, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, Text: "панель"}
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &from, Text: "/widgets"},
	})
	before := len(fb.listCalls())
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:      "cb_global",
		From:    from,
		Data:    "wg:all:0",
		Message: models.MaybeInaccessibleMessage{Message: panelMsg},
	}})
	if h.widgetBreaker.status().Paused {
		t.Fatal("«Всем авто» должен сбрасывать паузу")
	}
	if users.widgetGlobalMode != domain.WidgetModeAuto {
		t.Fatalf("глобальный режим %d, ожидался %d", users.widgetGlobalMode, domain.WidgetModeAuto)
	}
	if calls := fb.listCalls()[before:]; len(calls) == 0 || calls[len(calls)-1].method != "editMessageText" {
		t.Fatalf("карточка не обновлена: %+v", calls)
	}
}

func TestHandlerGlobalWidgetModeForbidden(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, widgetGlobalMode: domain.WidgetModeOff}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	from := models.User{ID: 10}
	panelMsg := &models.Message{ID: 79, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, Text: "панель"}
	h.Handle(t.Context(), fb.bot, &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:      "cb_forged",
		From:    from,
		Data:    "wg:all:1",
		Message: models.MaybeInaccessibleMessage{Message: panelMsg},
	}})
	calls := fb.listCalls()
	if len(calls) != 1 || calls[0].method != "answerCallbackQuery" {
		t.Fatalf("не-админ должен получить только тихий ответ: %+v", calls)
	}
	if users.widgetGlobalMode != domain.WidgetModeOff {
		t.Fatalf("не-админ изменил глобальный режим: %d", users.widgetGlobalMode)
	}
}

func TestWidgetQueryOwnershipAndNonPrivateIgnored(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU}
	cat := &stubCatalog{places: []domain.Place{{ID: 5, Name: "Шаурма №1", CityID: 1, CityName: "Тбилиси"}}}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil)))

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{
			ID:        "wq_group",
			From:      models.User{ID: 10},
			Chat:      &models.Chat{ID: -100, Type: models.ChatTypeGroup},
			MessageID: 1,
			Data:      "r:p:5:45",
		},
	})
	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{
			ID:        "wq_foreign",
			From:      models.User{ID: 10},
			Chat:      &models.Chat{ID: 99, Type: models.ChatTypePrivate},
			MessageID: 1,
			Data:      "r:p:5:45",
		},
	})
	if cat.placeScores[5] != 0 {
		t.Fatalf("чужой или групповой запрос виджета не должен сохранять оценку: %v", cat.placeScores[5])
	}
	calls := fb.listCalls()
	if len(calls) != 2 || calls[0].method != "answerWidgetQuery" || calls[1].method != "answerWidgetQuery" {
		t.Fatalf("отклонение запроса виджета должно только закрывать callback виджета: %+v", calls)
	}
}

func TestPublicNameTextsExplicit(t *testing.T) {
	texts := tr(domain.LangRU)
	if texts.toastPubNameOn != "🧭 Твоё имя видно другим в оценках и отзывах" ||
		texts.toastPubNameOff != "🙈 Твоё имя скрыто от других в оценках и отзывах" {
		t.Fatalf("неожиданные подсказки показ имени: %q / %q", texts.toastPubNameOn, texts.toastPubNameOff)
	}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		if !strings.Contains(tr(lang).profileText, "%s") || !strings.Contains(tr(lang).profileText, "👁") {
			t.Fatalf("%s: в профиле должна быть строка про имя", lang)
		}
	}
}

func TestHandlerSavedMergedButtonRoutes(t *testing.T) {
	press := func(t *testing.T, h *Handler, fb *fakeBotServer) apiCall {
		t.Helper()
		before := len(fb.listCalls())
		h.Handle(t.Context(), fb.bot, &models.Update{
			Message: &models.Message{
				Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
				From: &models.User{ID: 10},
				Text: "/saved",
			},
		})
		calls := fb.listCalls()[before:]
		if len(calls) == 0 {
			t.Fatalf("ожидался ответ на команду сохранённого: %+v", calls)
		}
		return calls[len(calls)-1]
	}
	cat := &stubCatalog{
		places:      []domain.Place{{ID: 5, Name: "Шаурма №1", CityName: "Тбилиси"}},
		userRatings: []domain.UserRating{{Place: true, ID: 5, Name: "Шаурма №1", Context: "Тбилиси", Score: 45}},
		saved:       map[int64]bool{5: true},
	}

	cat.preferred = 1
	fb := newFakeBotServer(t)
	widget := New(&stubUsers{lang: domain.LangRU, useWidget: true}, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).
		WithMapURL("https://map.example.test/")
	call := press(t, widget, fb)
	markup := fmt.Sprint(call.body["reply_markup"])
	if call.method != "sendMessage" || !strings.Contains(markup, "view=saved") || !strings.Contains(markup, "lang=ru") ||
		!strings.Contains(markup, "city=1") || !strings.Contains(markup, "web_app") {
		t.Fatalf("клиент с виджетами должен открывать панель сохранённого: %+v", call)
	}

	fb = newFakeBotServer(t)
	plain := New(&stubUsers{lang: domain.LangRU}, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	call = press(t, plain, fb)
	markup = fmt.Sprint(call.body["reply_markup"])
	if call.method != "sendMessage" || !strings.Contains(markup, "view=saved") || !strings.Contains(markup, "lang=ru") ||
		!strings.Contains(markup, "city=1") || !strings.Contains(markup, "web_app") {
		t.Fatalf("без виджета кнопка должна открывать панель сохранённого: %+v", call)
	}

	fb = newFakeBotServer(t)
	cat.preferred = 0
	plain = New(&stubUsers{lang: domain.LangRU}, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	call = press(t, plain, fb)
	if !strings.Contains(fmt.Sprint(call.body["reply_markup"]), "usec:1") ||
		strings.Contains(fmt.Sprint(call.body["reply_markup"]), "web_app") {
		t.Fatalf("без выбранного города нужно предложить выбрать его: %+v", call)
	}

	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		menu := mainMenuFor(lang)
		for _, row := range menu.Keyboard {
			for _, btn := range row {
				if isSavedButton(btn.Text) {
					t.Fatalf("%s: кнопка сохранённого не должна оставаться в главном меню: %+v", lang, menu.Keyboard)
				}
			}
		}
	}
}

func TestHandlerCreatePlaceMapBridgeSingleButton(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{
		lang:     domain.LangRU,
		adminIDs: []int64{900},
		dialog:   domain.Dialog{Step: domain.StepConfirmPlace, City: domain.City{ID: 1, Name: "Тбилиси"}, PlaceName: "Шаурма у Гиви", DraftID: "draft1"},
	}
	h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	h.Handle(t.Context(), fb.bot, &models.Update{
		CallbackQuery: &models.CallbackQuery{ID: "q", From: models.User{ID: 10}, Data: "apf:" + users.dialog.DraftID},
	})
	var sent []apiCall
	for _, c := range fb.listCalls() {
		if c.body["chat_id"] == "900" {
			t.Fatalf("новое заведение не должно уведомлять администратора: %+v", c)
		}
		if c.method == "sendMessage" {
			sent = append(sent, c)
		}
	}
	if len(sent) != 1 {
		t.Fatalf("ожидался один мост-сообщение: %+v", sent)
	}
	markup := fmt.Sprint(sent[0].body["reply_markup"])
	if !strings.Contains(markup, "place=1") || !strings.Contains(markup, "lang=ru") || !strings.Contains(markup, "web_app") {
		t.Fatalf("мост должен вести в панель с place: %s", markup)
	}
	if strings.Contains(markup, "callback_data") || strings.Contains(markup, "rm:") || strings.Contains(markup, tr(domain.LangRU).btnModOpenPlace) {
		t.Fatalf("в мосте не должно быть других кнопок: %s", markup)
	}
}

func TestHandlerRandomWidgetNoRatingWrite(t *testing.T) {
	fb := newFakeBotServer(t)
	users := &stubUsers{lang: domain.LangRU, useWidget: true}
	cat := &stubCatalog{
		randomPlaces: []domain.Place{
			{ID: 1, Name: "Первое", CityName: "Тбилиси"},
			{ID: 2, Name: "Второе", CityName: "Батуми"},
		},
		placeScores: map[int64]domain.Score{},
	}
	h := New(users, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: tr(domain.LangRU).btnRandomPlace,
		},
	})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	chatData, _ := last.body["chat_data"].(string)
	htmlDoc, _ := last.body["html"].(string)
	if last.method != "sendWidget" || !strings.Contains(chatData, `"k":"r"`) || !strings.Contains(chatData, "Первое") || !strings.Contains(htmlDoc, `rnd:`) {
		t.Fatalf("ожидался виджет случайного места: %+v", last)
	}

	h.Handle(t.Context(), fb.bot, &models.Update{
		WidgetQuery: &models.WidgetQuery{ID: "wq", From: models.User{ID: 10}, Data: "rnd:1"},
	})
	calls = fb.listCalls()
	last = calls[len(calls)-1]
	answer := fmt.Sprint(last.body["data"], last.body["text"])
	if last.method != "answerWidgetQuery" || !strings.Contains(answer, "Второе") || strings.Contains(answer, "Первое") {
		t.Fatalf("следующее место должно заменить текущее: %+v", last)
	}
	if len(cat.randomExclude) != 1 || cat.randomExclude[0] != 1 {
		t.Fatalf("следующее место должно исключать текущее: %+v", cat.randomExclude)
	}
	if len(cat.placeScores) != 0 {
		t.Fatalf("свайп не должен писать оценки в БД: %+v", cat.placeScores)
	}
}

func TestHandlerRandomPlacePanelForTextClient(t *testing.T) {
	fb := newFakeBotServer(t)
	h := New(&stubUsers{lang: domain.LangRU}, &stubCatalog{preferred: 1}, slog.New(slog.NewTextHandler(io.Discard, nil))).WithMapURL("https://map.example.test/")
	h.Handle(t.Context(), fb.bot, &models.Update{
		Message: &models.Message{
			Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate},
			From: &models.User{ID: 10},
			Text: tr(domain.LangRU).btnRandomPlace,
		},
	})
	calls := fb.listCalls()
	last := calls[len(calls)-1]
	markup := fmt.Sprint(last.body["reply_markup"])
	if last.method != "sendMessage" || !strings.Contains(markup, "view=discover") || !strings.Contains(markup, "lang=ru") ||
		!strings.Contains(markup, "city=1") || !strings.Contains(markup, "cityName=") {
		t.Fatalf("текстовый клиент должен получить панель discover с городом: %+v", last)
	}
}

func TestHandlerMenuSavedPanelAndMatchRouting(t *testing.T) {
	for _, useWidget := range []bool{false, true} {
		cat := &stubCatalog{preferred: 1}
		h := New(&stubUsers{lang: domain.LangRU, useWidget: useWidget}, cat, slog.New(slog.NewTextHandler(io.Discard, nil))).
			WithMapURL("https://map.example.test/")
		menu := h.userMainMenu(t.Context(), 10, domain.LangRU)
		if len(menu.Keyboard) != 1 || len(menu.Keyboard[0]) != 3 {
			t.Fatalf("ожидался один ряд с Мэтчем посередине: %+v", menu.Keyboard)
		}
		match := menu.Keyboard[0][1]
		if match.Text != "💌 Мэтч" {
			t.Fatalf("кнопка должна называться «Мэтч» у клиента useWidget=%v: %+v", useWidget, match)
		}
		if useWidget {
			if match.WebApp != nil {
				t.Fatalf("для клиентов с виджетами Мэтч должен остаться виджетом: %+v", match)
			}
		} else if match.WebApp == nil || !strings.Contains(match.WebApp.URL, "view=discover") ||
			!strings.Contains(match.WebApp.URL, "lang=ru") || !strings.Contains(match.WebApp.URL, "city=1") ||
			!strings.Contains(match.WebApp.URL, "cityName=") {
			t.Fatalf("Мэтч должен открывать панель у клиента useWidget=%v: %+v", useWidget, match)
		}
		for _, row := range menu.Keyboard {
			for _, btn := range row {
				if isSavedButton(btn.Text) {
					t.Fatalf("Сохранённые не должны дублировать фильтр в панели у клиента useWidget=%v: %+v", useWidget, btn)
				}
			}
		}
	}
}

func TestHandlerAddButtonOpensPanelWithChatFallback(t *testing.T) {
	const mapURL = "https://map.example.test/map/"
	for _, tc := range []struct {
		name, url, text string
		chatType        models.ChatType
		lang            domain.Lang
		panel           bool
	}{
		{"menu", mapURL, tr(domain.LangRU).btnAddMenu, models.ChatTypePrivate, domain.LangRU, true},
		{"old menu", mapURL, tr(domain.LangEN).btnAdd, models.ChatTypePrivate, domain.LangEN, true},
		{"georgian menu", mapURL, tr(domain.LangKA).btnAddMenu, models.ChatTypePrivate, domain.LangKA, true},
		{"start", mapURL, "/start", models.ChatTypePrivate, domain.LangRU, true},
		{"command", mapURL, "/add", models.ChatTypePrivate, domain.LangRU, false},
		{"unconfigured", "", tr(domain.LangRU).btnAddMenu, models.ChatTypePrivate, domain.LangRU, false},
		{"insecure URL", "http://map.example.test/map/", tr(domain.LangRU).btnAddMenu, models.ChatTypePrivate, domain.LangRU, false},
		{"group", mapURL, tr(domain.LangRU).btnAddMenu, models.ChatTypeGroup, domain.LangRU, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fb := newFakeBotServer(t)
			users := &stubUsers{lang: tc.lang}
			h := New(users, &stubCatalog{}, slog.New(slog.NewTextHandler(io.Discard, nil))).
				WithMapURL(tc.url)
			h.Handle(t.Context(), fb.bot, &models.Update{Message: &models.Message{
				Chat: models.Chat{ID: 10, Type: tc.chatType}, From: &models.User{ID: 10}, Text: tc.text,
			}})
			calls := fb.listCalls()
			if tc.chatType != models.ChatTypePrivate {
				if len(calls) != 0 {
					t.Fatalf("не должен отвечать в группе: %+v", calls)
				}
				return
			}
			if len(calls) == 0 || calls[len(calls)-1].method != "sendMessage" {
				t.Fatalf("не отправлено сообщение: %+v", calls)
			}
			last := calls[len(calls)-1]
			markup, _ := last.body["reply_markup"].(string)
			if !tc.panel {
				if strings.Contains(markup, "web_app") || users.dialog.Step != domain.StepPlaceCity {
					t.Fatalf("не запущен чатовый сценарий: %+v, %s", users.dialog, markup)
				}
				return
			}
			var keyboard models.InlineKeyboardMarkup
			if err := json.Unmarshal([]byte(markup), &keyboard); err != nil {
				t.Fatalf("некорректная клавиатура: %v", err)
			}
			if len(keyboard.InlineKeyboard) != 1 || len(keyboard.InlineKeyboard[0]) != 1 {
				t.Fatalf("ожидалась одна inline-кнопка: %s", markup)
			}
			btn := keyboard.InlineKeyboard[0][0]
			want := mapURL + "?lang=" + string(tc.lang) + "&view=add"
			caption := tr(tc.lang).btnOpenAdd
			if tc.text == "/start" {
				caption = tr(tc.lang).btnAddMenu
				if len(calls) < 2 || calls[len(calls)-2].body["text"] != tr(tc.lang).welcomeText {
					t.Fatalf("потеряно приветствие с основным меню: %+v", calls)
				}
			}
			if btn.WebApp == nil || btn.WebApp.URL != want || btn.Text != caption ||
				!strings.Contains(fmt.Sprint(last.body["text"]), "/add") || users.dialog.Step != domain.StepNone {
				t.Fatalf("не открыта форма из авторизованной inline-кнопки: %+v, %s", users.dialog, markup)
			}
		})
	}
}
