package mapweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type catalogFixture struct {
	nearbyCalls   int
	scores        map[int64]domain.Score
	scoresErr     error
	rateErr       error
	deleteErr     error
	placeErr      error
	place         domain.Place
	ratedUserID   int64
	ratedPlaceID  int64
	ratedScore    domain.Score
	rateCalls     int
	deletedUserID int64
	deletedPlace  int64
	deleteCalls   int
}

func (c *catalogFixture) CityMap(_ context.Context, id int64) (domain.City, []domain.Place, error) {
	if id == 4 {
		return domain.City{Name: "Город без точек"}, []domain.Place{{ID: 1}}, nil
	}
	if id != 2 {
		return domain.City{}, nil, domain.ErrNotFound
	}
	places := []domain.Place{{ID: 900, Name: "В каталоге, без точки"}, {ID: 901, Name: "ფუდმენი", Aliases: []string{"Foodman"}}}
	for id := int64(105); id > 0; id-- {
		places = append(places, domain.Place{
			ID: id, CityID: 2, Name: "Шаурма", Point: &domain.Point{Lat: 40.003, Lon: 45.004},
			Rating: domain.Rating{Score: 46, Count: 2}, PioneerName: "Личное поле",
		})
	}
	return domain.City{Name: "Тбилиси"}, places, nil
}

func (c *catalogFixture) Nearby(_ context.Context, p domain.Point) ([]domain.Place, bool, error) {
	c.nearbyCalls++
	if p != (domain.Point{Lat: 40.001, Lon: 45.002}) {
		return nil, false, domain.ErrNotFound
	}
	return []domain.Place{
		{ID: 1, CityID: 2, Distance: 0},
		{ID: 111, CityID: 3, Distance: 150},
		{ID: 2, CityID: 2, Distance: 250},
	}, false, nil
}

func (c *catalogFixture) Place(_ context.Context, id int64) (domain.Place, []domain.Dish, error) {
	if c.placeErr != nil {
		return domain.Place{}, nil, c.placeErr
	}
	if c.place.ID != 0 {
		return c.place, nil, nil
	}
	return domain.Place{ID: id, Rating: domain.Rating{Score: 45, Count: 3}}, nil, nil
}

func (c *catalogFixture) RatePlace(_ context.Context, userID, placeID int64, score domain.Score) error {
	c.rateCalls++
	c.ratedUserID = userID
	c.ratedPlaceID = placeID
	c.ratedScore = score
	return c.rateErr
}

func (c *catalogFixture) DeletePlaceRating(_ context.Context, userID, placeID int64) error {
	c.deleteCalls++
	c.deletedUserID = userID
	c.deletedPlace = placeID
	return c.deleteErr
}

func (c *catalogFixture) UserPlaceScores(_ context.Context, _ int64) (map[int64]domain.Score, error) {
	if c.scoresErr != nil {
		return nil, c.scoresErr
	}
	return c.scores, nil
}

type userFixture struct {
	point       func(int64, string) (domain.Point, bool)
	registerErr error
	registered  []domain.User
	payloads    []string
	events      []string
	eventDetail string
	eventFlag   bool
}

func (u *userFixture) NearbyPoint(userID int64, ref string) (domain.Point, bool) {
	if u.point == nil {
		return domain.Point{}, false
	}
	return u.point(userID, ref)
}

func (u *userFixture) Register(_ context.Context, user domain.User, payload string) (domain.Lang, bool, error) {
	u.registered = append(u.registered, user)
	u.payloads = append(u.payloads, payload)
	if u.registerErr != nil {
		return "", false, u.registerErr
	}
	return domain.LangRU, false, nil
}

func (u *userFixture) RecordEvent(_ context.Context, _ int64, event, detail string, flag bool) error {
	u.events = append(u.events, event)
	u.eventDetail = detail
	u.eventFlag = flag
	return nil
}

func signInitData(t *testing.T, token, userJSON string, issued time.Time) string {
	t.Helper()
	date := strconv.FormatInt(issued.Unix(), 10)
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	hash := hmac.New(sha256.New, secret.Sum(nil))
	_, _ = hash.Write([]byte("auth_date=" + date + "\nsignature=test\nuser=" + userJSON))
	return url.Values{"auth_date": {date}, "signature": {"test"}, "user": {userJSON}, "hash": {hex.EncodeToString(hash.Sum(nil))}}.Encode()
}

func TestMapAccessAndResponse(t *testing.T) {
	const token = "123:fixture"
	cat := &catalogFixture{scores: map[int64]domain.Score{1: 50, 105: 40}}
	users := &userFixture{
		point: func(userID int64, ref string) (domain.Point, bool) {
			return domain.Point{Lat: 40.001, Lon: 45.002}, userID == 42 && ref == "fixture"
		},
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, users, "shavometrbot", token)
	now := time.Now()
	signed := func(id string, issued time.Time) string {
		return signInitData(t, token, `{"id":`+id+`,"first_name":"A+B %20"}`, issued)
	}
	valid := signed("42", now)
	cases := []struct {
		name, path, data string
		status           int
	}{
		{"city without position", "?city=2", "", 200},
		{"city with valid auth", "?city=2", valid, 200},
		{"city with invalid auth", "?city=2", "invalid", 200},
		{"city with old auth", "?city=2", signed("42", now.Add(-time.Hour)), 200},
		{"empty city", "?city=4", "", 200},
		{"unknown city", "?city=999", "", 404},
		{"mixed selectors", "?nearby=fixture&city=2", valid, 400},
		{"no signature", "?nearby=fixture", "", 401},
		{"changed signature", "?nearby=fixture", strings.Replace(valid, "user=", "user=x", 1), 401},
		{"duplicate signed field", "?nearby=fixture", valid + "&auth_date=1", 401},
		{"old signature", "?nearby=fixture", signed("42", now.Add(-time.Hour)), 401},
		{"future signature", "?nearby=fixture", signed("42", now.Add(time.Hour)), 401},
		{"different viewer", "?nearby=fixture", signed("44", now), 410},
		{"expired reference", "?nearby=expired", valid, 410},
		{"nearby", "?nearby=fixture", valid, 200},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/places"+test.path, nil)
			req.Header.Set("X-Telegram-Init-Data", test.data)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != test.status || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if res.Code != http.StatusOK {
				return
			}
			var data placesResponse
			if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil || data.BotUsername != "shavometrbot" {
				t.Fatalf("invalid map result: %s (%v)", res.Body, err)
			}
			if test.name == "empty city" {
				if data.City != "Город без точек" || data.Places == nil || len(data.Places) != 0 {
					t.Fatalf("incorrect empty city: %s", res.Body)
				}
				return
			}
			if data.City != "Тбилиси" || len(data.Places) != 107 || data.Places[0].Score != 46 ||
				data.Places[0].Lat == nil || *data.Places[0].Lat != 40.003 ||
				data.Places[105].ID != 900 || data.Places[105].Lat != nil || data.Places[105].Lon != nil ||
				data.Places[106].ID != 901 || data.Places[106].LatinName != "Foodman" ||
				strings.Contains(res.Body.String(), "40.001") ||
				strings.Contains(res.Body.String(), "Личное поле") {
				t.Fatalf("incorrect map data: city=%q, count=%d", data.City, len(data.Places))
			}
			switch test.name {
			case "nearby":
				first, second := data.Places[0], data.Places[1]
				if first.ID != 1 || first.Distance == nil || *first.Distance != 0 || first.MyScore != 50 ||
					second.ID != 2 || second.Distance == nil || *second.Distance != 250 || second.MyScore != 0 || data.Places[2].Distance != nil {
					t.Fatalf("nearby markers must go first with my_score, got %+v", data.Places[:3])
				}
			case "city with valid auth":
				if data.Places[0].ID != 105 || data.Places[0].MyScore != 40 || data.Places[1].MyScore != 0 {
					t.Fatalf("city with auth should include my_score: %+v", data.Places[:2])
				}
			default:
				if data.Places[0].ID != 105 || data.Places[0].Distance != nil || data.Places[0].MyScore != 0 {
					t.Fatalf("city without valid auth should have no distances or my_score: %+v", data.Places[0])
				}
			}
		})
	}
	if cat.nearbyCalls != 1 {
		t.Fatalf("nearby searches=%d, want 1", cat.nearbyCalls)
	}

	cat.scoresErr = errors.New("db error")
	req := httptest.NewRequest("GET", "/api/places?city=2", nil)
	req.Header.Set("X-Telegram-Init-Data", valid)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("scores failure should not break city map, got %d: %s", res.Code, res.Body)
	}
}

func TestRatePlace(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"en"}`, now)
	expired := signInitData(t, token, `{"id":42,"first_name":"Костя"}`, now.Add(-time.Hour))

	cases := []struct {
		name        string
		data        string
		body        string
		registerErr error
		rateErr     error
		placeErr    error
		place       domain.Place
		wantStatus  int
		wantScore   domain.Score
		wantCount   int
		wantMyScore domain.Score
		wantUncert  bool
	}{
		{name: "no auth", body: `{"place_id":10,"score":40}`, wantStatus: 401},
		{name: "expired auth", data: expired, body: `{"place_id":10,"score":40}`, wantStatus: 401},
		{name: "invalid auth", data: strings.Replace(valid, "user=", "user=x", 1), body: `{"place_id":10,"score":40}`, wantStatus: 401},
		{name: "body too large", data: valid, body: strings.Repeat(" ", 1025), wantStatus: 413},
		{name: "unknown field", data: valid, body: `{"place_id":10,"score":40,"extra":1}`, wantStatus: 400},
		{name: "trailing json", data: valid, body: `{"place_id":10,"score":40}{"a":1}`, wantStatus: 400},
		{name: "bad json", data: valid, body: `{`, wantStatus: 400},
		{name: "zero place", data: valid, body: `{"place_id":0,"score":40}`, wantStatus: 400},
		{name: "score too low", data: valid, body: `{"place_id":10,"score":5}`, wantStatus: 400},
		{name: "score too high", data: valid, body: `{"place_id":10,"score":60}`, wantStatus: 400},
		{name: "score not multiple of 10", data: valid, body: `{"place_id":10,"score":45}`, wantStatus: 400},
		{name: "float score rejected", data: valid, body: `{"place_id":10,"score":45.5}`, wantStatus: 400},
		{name: "register failure", data: valid, body: `{"place_id":10,"score":40}`, registerErr: errors.New("db"), wantStatus: 503},
		{name: "place not found", data: valid, body: `{"place_id":10,"score":40}`, rateErr: domain.ErrNotFound, wantStatus: 404},
		{name: "rate limit", data: valid, body: `{"place_id":10,"score":40}`, rateErr: domain.ErrRateLimit, wantStatus: 429},
		{name: "validation err", data: valid, body: `{"place_id":10,"score":40}`, rateErr: domain.ErrValidation, wantStatus: 400},
		{name: "rate db err", data: valid, body: `{"place_id":10,"score":40}`, rateErr: errors.New("db"), wantStatus: 503},
		{name: "place load not found", data: valid, body: `{"place_id":10,"score":40}`, placeErr: domain.ErrNotFound, wantStatus: 404},
		{name: "place load db err", data: valid, body: `{"place_id":10,"score":40}`, placeErr: errors.New("db"), wantStatus: 503},
		{
			name:        "success",
			data:        valid,
			body:        `{"place_id":10,"score":50}`,
			place:       domain.Place{ID: 10, OSMID: 99, Rating: domain.Rating{Score: 47, Count: 4}, FirstRatedAt: &now},
			wantStatus:  200,
			wantScore:   47,
			wantCount:   4,
			wantMyScore: 50,
			wantUncert:  false,
		},
		{
			name:        "uncertain place",
			data:        valid,
			body:        `{"place_id":10,"score":30}`,
			place:       domain.Place{ID: 10, OSMID: 99, Rating: domain.Rating{Score: 30, Count: 1}},
			wantStatus:  200,
			wantScore:   30,
			wantCount:   1,
			wantMyScore: 30,
			wantUncert:  true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{
				rateErr:  tc.rateErr,
				placeErr: tc.placeErr,
				place:    tc.place,
			}
			users := &userFixture{registerErr: tc.registerErr}
			handler := New(assets, cat, users, "shavometrbot", token)
			req := httptest.NewRequest("POST", "/api/rate", strings.NewReader(tc.body))
			if tc.data != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.data)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.wantStatus || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d (want %d) cache=%q body=%s", res.Code, tc.wantStatus, res.Header().Get("Cache-Control"), res.Body)
			}
			if res.Code != http.StatusOK {
				return
			}
			var got rateResponse
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal response: %v (%s)", err, res.Body)
			}
			if got.PlaceID != 10 || got.Score != tc.wantScore || got.Count != tc.wantCount ||
				got.MyScore != tc.wantMyScore || got.Uncertain != tc.wantUncert {
				t.Fatalf("unexpected response: %+v", got)
			}
			if len(users.registered) != 1 || users.registered[0] != (domain.User{
				ID: 42, Username: "kostya", FirstName: "Костя", LanguageCode: "en",
			}) || users.payloads[0] != "src_map" {
				t.Fatalf("unexpected registration: %+v payloads=%v", users.registered, users.payloads)
			}
			if cat.rateCalls != 1 || cat.ratedUserID != 42 || cat.ratedPlaceID != 10 || cat.ratedScore != tc.wantMyScore {
				t.Fatalf("unexpected RatePlace call: calls=%d user=%d place=%d score=%d", cat.rateCalls, cat.ratedUserID, cat.ratedPlaceID, cat.ratedScore)
			}
			if len(users.events) != 1 || users.events[0] != domain.EventRatingSaved || users.eventDetail != "map" || users.eventFlag {
				t.Fatalf("unexpected event: %v detail=%q flag=%v", users.events, users.eventDetail, users.eventFlag)
			}
		})
	}
}

func TestDeletePlaceRating(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, now)
	expired := signInitData(t, token, `{"id":42,"first_name":"Костя"}`, now.Add(-time.Hour))

	cases := []struct {
		name        string
		data        string
		query       string
		registerErr error
		deleteErr   error
		placeErr    error
		place       domain.Place
		wantStatus  int
		wantScore   domain.Score
		wantCount   int
		wantUncert  bool
	}{
		{name: "no auth", query: "?place_id=10", wantStatus: 401},
		{name: "expired auth", data: expired, query: "?place_id=10", wantStatus: 401},
		{name: "missing place_id", data: valid, query: "", wantStatus: 400},
		{name: "invalid place_id", data: valid, query: "?place_id=0", wantStatus: 400},
		{name: "register failure", data: valid, query: "?place_id=10", registerErr: errors.New("db"), wantStatus: 503},
		{name: "delete db err", data: valid, query: "?place_id=10", deleteErr: errors.New("db"), wantStatus: 503},
		{name: "place not found", data: valid, query: "?place_id=10", deleteErr: domain.ErrNotFound, placeErr: domain.ErrNotFound, wantStatus: 404},
		{
			name:       "already absent rating returns updated place",
			data:       valid,
			query:      "?place_id=10",
			deleteErr:  domain.ErrNotFound,
			place:      domain.Place{ID: 10, OSMID: 99, Rating: domain.Rating{Score: 0, Count: 0}},
			wantStatus: 200,
			wantUncert: true,
		},
		{
			name:       "success",
			data:       valid,
			query:      "?place_id=10",
			place:      domain.Place{ID: 10, OSMID: 99, Rating: domain.Rating{Score: 44, Count: 2}, FirstRatedAt: &now},
			wantStatus: 200,
			wantScore:  44,
			wantCount:  2,
			wantUncert: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{
				deleteErr: tc.deleteErr,
				placeErr:  tc.placeErr,
				place:     tc.place,
			}
			users := &userFixture{registerErr: tc.registerErr}
			handler := New(assets, cat, users, "shavometrbot", token)
			req := httptest.NewRequest("DELETE", "/api/rate"+tc.query, nil)
			if tc.data != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.data)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.wantStatus || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d (want %d) cache=%q body=%s", res.Code, tc.wantStatus, res.Header().Get("Cache-Control"), res.Body)
			}
			if res.Code != http.StatusOK {
				return
			}
			var got rateResponse
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatalf("unmarshal response: %v (%s)", err, res.Body)
			}
			if got.PlaceID != 10 || got.Score != tc.wantScore || got.Count != tc.wantCount || got.MyScore != 0 || got.Uncertain != tc.wantUncert {
				t.Fatalf("unexpected response: %+v", got)
			}
			if cat.deleteCalls != 1 || cat.deletedUserID != 42 || cat.deletedPlace != 10 {
				t.Fatalf("unexpected DeletePlaceRating call: calls=%d user=%d place=%d", cat.deleteCalls, cat.deletedUserID, cat.deletedPlace)
			}
		})
	}
}

func TestPrivacyPageIsPublic(t *testing.T) {
	assets := fstest.MapFS{
		"privacy.html": {Data: []byte("<h1>privacy</h1>")},
		"privacy.css":  {Data: []byte("body{}")},
	}
	handler := New(assets, &catalogFixture{}, nil, "shavometrbot", "123:fixture")
	for path, want := range map[string]string{"/privacy": "<h1>privacy</h1>", "/privacy.css": "body{}"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != http.StatusOK || res.Body.String() != want {
			t.Fatalf("%s: status=%d body=%s", path, res.Code, res.Body)
		}
	}
}
