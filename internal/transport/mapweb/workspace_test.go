package mapweb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func (c *catalogFixture) City(_ context.Context, id int64) (domain.City, error) {
	if id == 2 {
		return domain.City{ID: 2, Name: "Тбилиси"}, nil
	}
	return domain.City{}, domain.ErrNotFound
}

func (c *catalogFixture) CitiesPage(_ context.Context, page, _ int) ([]domain.CityStat, int, int, error) {
	return []domain.CityStat{{City: domain.City{ID: 2, Name: "Тбилиси"}}}, page, 41, nil
}

func (c *catalogFixture) FindCities(_ context.Context, query string) ([]domain.CityStat, error) {
	if query == "Бату" {
		return []domain.CityStat{{City: domain.City{ID: 35, Name: "Батуми"}}}, nil
	}
	return nil, nil
}

func (c *catalogFixture) PreferredCity(_ context.Context, actor int64) (domain.City, error) {
	c.workspaceActor = actor
	return domain.City{ID: 35, Name: "Батуми"}, nil
}

func (c *catalogFixture) AddPlace(_ context.Context, actor, city int64, name, address string, point *domain.Point) (int64, error) {
	c.workspaceActor, c.addedPlaceCity, c.addedPlaceName, c.addedPlaceAddress, c.addedPoint = actor, city, name, address, point
	return 7, c.actionErr
}

func (c *catalogFixture) UserRatings(_ context.Context, actor int64) ([]domain.UserRating, error) {
	c.workspaceActor = actor
	return []domain.UserRating{{ID: 6, PlaceID: 8, Score: 45, Name: "Классика", Context: "Шаурма"}}, nil
}

func (c *catalogFixture) SavedPlaces(_ context.Context, actor int64) ([]domain.Place, error) {
	c.workspaceActor = actor
	return []domain.Place{{ID: 33, Name: "Тест", Address: "Арбат 1"}}, nil
}

func (u *userFixture) Profile(_ context.Context, actor int64) (domain.AuthorProfile, error) {
	u.workspaceActor = actor
	return domain.AuthorProfile{RatingsCount: 7, PioneeredCount: 1, PublicName: u.workspacePublicName}, nil
}

func (u *userFixture) ResolveLang(_ context.Context, actor int64, fallback string) domain.Lang {
	u.workspaceActor = actor
	if u.workspaceLanguage != "" {
		return u.workspaceLanguage
	}
	return domain.DetectLang(fallback)
}

func (u *userFixture) SetLang(_ context.Context, actor int64, code string) (domain.Lang, error) {
	u.workspaceActor = actor
	lang, err := domain.ParseLang(code)
	if err == nil {
		u.workspaceLanguage = lang
	}
	return lang, err
}

func (u *userFixture) SetPublicName(_ context.Context, actor int64, enabled bool) error {
	u.workspaceActor = actor
	u.workspacePublicName = enabled
	return nil
}

func TestWorkspaceRequiresSignedIdentity(t *testing.T) {
	c, u := &catalogFixture{}, &userFixture{}
	h := New(fstest.MapFS{}, c, u, "testbot", "testtoken", nil)
	for _, row := range []struct {
		method, path string
	}{
		{http.MethodGet, "/api/cities"},
		{http.MethodPost, "/api/city"},
		{http.MethodPost, "/api/places"},
		{http.MethodGet, "/api/profile"},
		{http.MethodPost, "/api/profile"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(row.method, row.path+"?user_id=42", nil))
		if w.Code != http.StatusUnauthorized || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %s: got %d, %q", row.method, row.path, w.Code, w.Header().Get("Cache-Control"))
		}
	}
	if c.workspaceActor != 0 || u.workspaceActor != 0 || len(u.registered) != 0 {
		t.Fatal("anonymous request reached user data")
	}
}

func TestWorkspaceCityListAndPreference(t *testing.T) {
	c, u := &catalogFixture{}, &userFixture{}
	h := New(fstest.MapFS{}, c, u, "testbot", "testtoken", nil)
	do := workspaceRequest(t, h)
	for _, row := range []struct {
		path        string
		city        int64
		page, pages int
	}{
		{"/api/cities", 2, 1, 3},
		{"/api/cities?page=2", 2, 2, 3},
		{"/api/cities?q=Бату", 35, 1, 1},
	} {
		w := do(http.MethodGet, row.path, "")
		var got workspaceCities
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK ||
			got.PreferredID != 35 || got.Preferred == nil || got.Preferred.Name != "Батуми" || len(got.Cities) != 1 ||
			got.Cities[0].ID != row.city || got.Page != row.page || got.Pages != row.pages || c.workspaceActor != 42 {
			t.Fatalf("%s: %d %s %v", row.path, w.Code, w.Body, err)
		}
	}
	if w := do(http.MethodPost, "/api/city", `{"city_id":2,"user_id":999}`); w.Code != http.StatusBadRequest {
		t.Fatalf("accepted user identity in payload: %d", w.Code)
	}
	if w := do(http.MethodPost, "/api/city", `{"city_id":2}`); w.Code != http.StatusOK || c.preferredUser != 42 || c.preferredCity != 2 {
		t.Fatalf("city preference not set for the signed user: %d %s", w.Code, w.Body)
	}
}

func TestWorkspaceProfileUsesOnlyAuthenticatedAuthor(t *testing.T) {
	c, u := &catalogFixture{}, &userFixture{}
	h := New(fstest.MapFS{}, c, u, "testbot", "testtoken", nil)
	do := workspaceRequest(t, h)
	for _, body := range []string{
		`{"public_name":true,"user_id":999}`, `{"language":"it"}`, `{"public_name":true,"language":"en"}`, `{}`,
	} {
		if w := do(http.MethodPost, "/api/profile", body); w.Code != http.StatusBadRequest || u.workspaceActor != 0 {
			t.Fatalf("invalid payload accepted: %s: %d %s", body, w.Code, w.Body)
		}
	}
	for _, body := range []string{`{"public_name":true}`, `{"public_name":true}`, `{"language":"en"}`} {
		if w := do(http.MethodPost, "/api/profile", body); w.Code != http.StatusOK || u.workspaceActor != 42 {
			t.Fatalf("profile update: %d %s", w.Code, w.Body)
		}
	}
	w := do(http.MethodGet, "/api/profile?user_id=999", "")
	var got workspaceProfile
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK ||
		got.Language != domain.LangEN || !got.PublicName || got.RatingsCount != 7 || got.PreferredID != 35 ||
		len(got.Badges) == 0 || got.Badges[0] != int(domain.BadgePioneer) ||
		len(got.Ratings) != 1 || got.Ratings[0].Kind != "dish" || got.Ratings[0].PlaceID != 8 ||
		len(got.Saved) != 1 || got.Saved[0].ID != 33 || u.workspaceActor != 42 || c.workspaceActor != 42 {
		t.Fatalf("profile: %d %s %v", w.Code, w.Body, err)
	}
}

func TestWorkspacePublishesPlaceForSignedAuthorOnly(t *testing.T) {
	for _, row := range []struct {
		body string
		want int
	}{
		{`{"city_id":2,"name":"Тест","user_id":999}`, http.StatusBadRequest},
		{`{"city_id":999,"name":"Тест"}`, http.StatusNotFound},
		{`{"city_id":2,"name":"  "}`, http.StatusBadRequest},
		{`{"city_id":2,"name":"Тест","lat":41.7,"lon":44.8}`, http.StatusBadRequest},
		{`{"city_id":2,"name":"Тест","lat":41.7,"confirmed_point":true}`, http.StatusBadRequest},
		{`{"city_id":2,"name":"Тест","lat":95,"lon":44.8,"confirmed_point":true}`, http.StatusBadRequest},
		{`{"city_id":2,"name":"Тест","address":"Адрес","lat":41.7,"lon":44.8,"confirmed_point":true}`, http.StatusOK},
	} {
		c, u := &catalogFixture{}, &userFixture{}
		h := New(fstest.MapFS{}, c, u, "testbot", "testtoken", nil)
		w := workspaceRequest(t, h)(http.MethodPost, "/api/places", row.body)
		if w.Code != row.want {
			t.Errorf("%s: got %d want %d", row.body, w.Code, row.want)
		}
		if row.want == http.StatusOK {
			if c.workspaceActor != 42 || c.addedPlaceCity != 2 || c.addedPlaceName != "Тест" ||
				c.addedPlaceAddress != "Адрес" || c.addedPoint == nil ||
				*c.addedPoint != (domain.Point{Lat: 41.7, Lon: 44.8}) || !strings.Contains(w.Body.String(), `"id":7`) {
				t.Fatalf("unexpected place mutation: %d %s %d %v", w.Code, w.Body, c.workspaceActor, c.addedPoint)
			}
		} else if c.workspaceActor != 0 || len(u.registered) != 0 {
			t.Fatalf("rejected payload reached a mutation: %s", row.body)
		}
	}
}

func workspaceRequest(t *testing.T, h http.Handler) func(string, string, string) *httptest.ResponseRecorder {
	t.Helper()
	signed := signInitData(t, "testtoken", fmt.Sprintf(`{"id":%d,"first_name":"A","language_code":"ru"}`, 42), time.Now())
	return func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Telegram-Init-Data", signed)
		h.ServeHTTP(w, req)
		return w
	}
}
