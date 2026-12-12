package mapweb

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type catalogFixture struct {
	workspaceActor    int64
	addedPlaceCity    int64
	addedPlaceName    string
	addedPlaceAddress string
	addedPoint        *domain.Point
	nearbyCalls       int
	preferredUser     int64
	preferredCity     int64
	setCityErr        error
	scores            map[int64]domain.Score
	dishScores        map[int64]domain.Score
	scoresErr         error
	rateErr           error
	deleteErr         error
	placeErr          error
	dishErr           error
	actionErr         error
	place             domain.Place
	dishes            []domain.Dish
	dish              domain.Dish
	saved             bool
	ratedUserID       int64
	ratedPlaceID      int64
	ratedDishID       int64
	ratedScore        domain.Score
	rateCalls         int
	deletedUserID     int64
	deletedPlace      int64
	deletedDish       int64
	deleteCalls       int
	hiddenUserID      int64
	hiddenPlace       int64
	hiddenDish        int64
	hideCalls         int
	hideErr           error
	addedDishName     string
	addedPrice        string
	reviewText        string
	savedPhoto        string
	savedClearPhoto   bool
	savedIDs          map[int64]bool
	savedIDsErr       error
	randomPlaces      []domain.Place
	randomErr         error
	randomExclude     []int64
	randomLimit       int
	foreign           bool
	foreignErr        error
	updatedPlace      int64
	updatedBy         int64
	updatedName       *string
	updatedAddress    *string
	updatedCityID     *int64
	updatedPoint      *domain.Point
	updateErr         error
	placeDeleteErr    error
	likeCounts        map[int64]domain.PlaceLikeCounts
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

func (c *catalogFixture) SetPreferredCity(_ context.Context, userID, cityID int64) error {
	c.preferredUser = userID
	c.preferredCity = cityID
	return c.setCityErr
}

func (c *catalogFixture) Place(_ context.Context, id int64) (domain.Place, []domain.Dish, error) {
	if c.placeErr != nil {
		return domain.Place{}, nil, c.placeErr
	}
	if c.place.ID != 0 {
		return c.place, c.dishes, nil
	}
	return domain.Place{ID: id, Rating: domain.Rating{Score: 45, Count: 3}}, c.dishes, nil
}

func (c *catalogFixture) Dish(_ context.Context, id int64) (domain.Dish, error) {
	if c.dishErr != nil {
		return domain.Dish{}, c.dishErr
	}
	if c.dish.ID != 0 {
		return c.dish, nil
	}
	return domain.Dish{ID: id, Name: "Классика", Rating: domain.Rating{Score: 44, Count: 2}}, nil
}

func (c *catalogFixture) AddDish(_ context.Context, _, _ int64, name, price string) (int64, error) {
	if c.actionErr != nil {
		return 0, c.actionErr
	}
	c.addedDishName, c.addedPrice = name, price
	return 77, nil
}

func (c *catalogFixture) UpdateDishPrice(_ context.Context, _, _ int64, price string) error {
	if c.actionErr != nil {
		return c.actionErr
	}
	c.addedPrice = price
	return nil
}

func (c *catalogFixture) RatePlace(_ context.Context, userID, placeID int64, score domain.Score) error {
	c.rateCalls++
	c.ratedUserID = userID
	c.ratedPlaceID = placeID
	c.ratedScore = score
	return c.rateErr
}

func (c *catalogFixture) RateDish(_ context.Context, userID, dishID int64, score domain.Score) error {
	c.rateCalls++
	c.ratedUserID = userID
	c.ratedDishID = dishID
	c.ratedScore = score
	return c.rateErr
}

func (c *catalogFixture) DeletePlaceRating(_ context.Context, userID, placeID int64) error {
	c.deleteCalls++
	c.deletedUserID = userID
	c.deletedPlace = placeID
	return c.deleteErr
}

func (c *catalogFixture) DeleteDishRating(_ context.Context, userID, dishID int64) error {
	c.deleteCalls++
	c.deletedUserID = userID
	c.deletedDish = dishID
	return c.deleteErr
}

func (c *catalogFixture) DeleteDish(_ context.Context, userID, dishID int64) error {
	c.deleteCalls++
	c.deletedUserID = userID
	c.deletedDish = dishID
	return c.deleteErr
}

func (c *catalogFixture) HidePlaceReview(_ context.Context, placeID, userID int64) error {
	c.hideCalls++
	c.hiddenUserID = userID
	c.hiddenPlace = placeID
	return c.hideErr
}

func (c *catalogFixture) HideDishReview(_ context.Context, dishID, userID int64) error {
	c.hideCalls++
	c.hiddenUserID = userID
	c.hiddenDish = dishID
	return c.hideErr
}

func upsertFixtureReview(reviews []domain.Review, userID int64, text string) []domain.Review {
	for i := range reviews {
		if reviews[i].UserID == userID {
			reviews[i].Text = text
			return reviews
		}
	}
	return append(reviews, domain.Review{UserID: userID, Score: 50, Text: text})
}

func (c *catalogFixture) SavePlaceReview(_ context.Context, userID, _ int64, review, photo string, clearPhoto bool) (bool, error) {
	if c.actionErr != nil {
		return false, c.actionErr
	}
	c.reviewText, c.savedPhoto, c.savedClearPhoto = review, photo, clearPhoto
	c.place.Reviews = upsertFixtureReview(c.place.Reviews, userID, review)
	return false, nil
}

func (c *catalogFixture) SaveDishReview(_ context.Context, userID, _ int64, review, photo string, clearPhoto bool) (bool, error) {
	if c.actionErr != nil {
		return false, c.actionErr
	}
	c.reviewText, c.savedPhoto, c.savedClearPhoto = review, photo, clearPhoto
	c.dish.Reviews = upsertFixtureReview(c.dish.Reviews, userID, review)
	return false, nil
}

func (c *catalogFixture) ToggleSavedPlace(_ context.Context, _, _ int64) (bool, error) {
	if c.actionErr != nil {
		return false, c.actionErr
	}
	c.saved = !c.saved
	return c.saved, nil
}

func (c *catalogFixture) IsPlaceSaved(_ context.Context, _, _ int64) (bool, error) {
	return c.saved, nil
}

func (c *catalogFixture) UserPlaceScore(_ context.Context, _, placeID int64) (domain.Score, error) {
	return c.scores[placeID], nil
}

func (c *catalogFixture) UserPlaceScores(_ context.Context, _ int64) (map[int64]domain.Score, error) {
	if c.scoresErr != nil {
		return nil, c.scoresErr
	}
	return c.scores, nil
}

func (c *catalogFixture) UserDishScore(_ context.Context, _, dishID int64) (domain.Score, error) {
	return c.dishScores[dishID], nil
}

func (c *catalogFixture) UserPlaceDishScores(_ context.Context, _, _ int64) (map[int64]domain.Score, error) {
	return c.dishScores, nil
}

func (c *catalogFixture) EditPlace(_ context.Context, userID, placeID int64, edit catalog.PlaceEdit) error {
	if c.updateErr != nil {
		return c.updateErr
	}
	c.updatedPlace, c.updatedBy = placeID, userID
	c.updatedName, c.updatedAddress, c.updatedCityID = edit.Name, edit.Address, edit.CityID
	if edit.Lat != nil && edit.Lon != nil {
		c.updatedPoint = &domain.Point{Lat: *edit.Lat, Lon: *edit.Lon}
	}
	return nil
}

func (c *catalogFixture) DeletePlace(_ context.Context, userID, placeID int64) error {
	if c.placeDeleteErr != nil {
		return c.placeDeleteErr
	}
	c.deletedPlace, c.deletedUserID = placeID, userID
	return nil
}

func (c *catalogFixture) HasForeignPlaceContent(_ context.Context, _, _ int64) (bool, error) {
	return c.foreign, c.foreignErr
}

func (c *catalogFixture) SetPlaceLike(_ context.Context, _, _ int64, _ int8) error { return nil }
func (c *catalogFixture) RemovePlaceLike(_ context.Context, _, _ int64) error      { return nil }

func (c *catalogFixture) PhotoExists(_ context.Context, fileID string) (bool, error) {
	return strings.HasPrefix(fileID, "file_"), nil
}

func (c *catalogFixture) SavedPlaceIDs(_ context.Context, _ int64, ids []int64) (map[int64]bool, error) {
	if c.savedIDsErr != nil {
		return nil, c.savedIDsErr
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if c.savedIDs[id] {
			out[id] = true
		}
	}
	return out, nil
}

func (c *catalogFixture) RandomRatedPlaces(_ context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error) {
	c.ratedUserID = userID
	c.randomExclude = exclude
	c.randomLimit = limit
	if c.randomErr != nil {
		return nil, c.randomErr
	}
	return c.randomPlaces, nil
}

func (c *catalogFixture) UserMatchStats(_ context.Context, _ int64) (domain.MatchStats, error) {
	return domain.MatchStats{Likes: 1, Dislikes: 2, Ratings: 3}, nil
}

func (c *catalogFixture) GlobalMatchStats(_ context.Context) (domain.MatchStats, error) {
	return domain.MatchStats{Likes: 10, Dislikes: 20, Ratings: 30}, nil
}

func (c *catalogFixture) PlaceLikeCountsBulk(_ context.Context, placeIDs []int64) (map[int64]domain.PlaceLikeCounts, error) {
	if c.likeCounts == nil {
		return nil, nil
	}
	out := make(map[int64]domain.PlaceLikeCounts, len(placeIDs))
	for _, id := range placeIDs {
		if counts, ok := c.likeCounts[id]; ok {
			out[id] = counts
		}
	}
	return out, nil
}

func (c *catalogFixture) PlaceLikeRanking(_ context.Context, _ int64, global bool, _ int64) ([]domain.PlaceLikeRank, error) {
	if global {
		return []domain.PlaceLikeRank{{PlaceID: 1, Name: "Top", CityName: "T", Likes: 10, Dislikes: 2}}, nil
	}
	return []domain.PlaceLikeRank{{PlaceID: 2, Name: "Liked", CityName: "T", Likes: 1, Dislikes: 0}}, nil
}

type photoFixture struct {
	uploadErr    error
	bytesErr     error
	fileID       string
	data         []byte
	contentType  string
	uploadedUser int64
	uploadedName string
	uploadedData []byte
}

func (p *photoFixture) Upload(_ context.Context, userID int64, filename string, data []byte) (string, error) {
	if p.uploadErr != nil {
		return "", p.uploadErr
	}
	p.uploadedUser, p.uploadedName, p.uploadedData = userID, filename, data
	if p.fileID == "" {
		return "file_from_upload", nil
	}
	return p.fileID, nil
}

func (p *photoFixture) Bytes(_ context.Context, fileID string) ([]byte, string, error) {
	if p.bytesErr != nil {
		return nil, "", p.bytesErr
	}
	contentType := p.contentType
	if contentType == "" {
		contentType = "image/jpeg"
	}
	return p.data, contentType, nil
}

type userFixture struct {
	workspaceActor      int64
	workspacePublicName bool
	workspaceLanguage   domain.Lang
	point               func(int64, string) (domain.Point, bool)
	registerErr         error
	registered          []domain.User
	payloads            []string
	events              []string
	eventDetail         string
	eventFlag           bool
	miniAppOpened       []struct {
		userID  int64
		version string
	}
}

func (u *userFixture) User(_ context.Context, userID int64) (domain.User, bool, error) {
	if userID <= 0 {
		return domain.User{}, false, nil
	}
	return domain.User{ID: userID, FirstName: "Test", LanguageCode: "ru"}, true, nil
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

func (u *userFixture) RecordMiniAppOpen(_ context.Context, userID int64, version string) error {
	u.miniAppOpened = append(u.miniAppOpened, struct {
		userID  int64
		version string
	}{userID: userID, version: version})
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
	handler := New(assets, cat, users, "shavometrbot", token, nil)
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
		{name: "both place and dish rejected", data: valid, body: `{"place_id":10,"dish_id":2,"score":45}`, wantStatus: 400},
		{name: "tenths score valid", data: valid, body: `{"place_id":10,"score":45}`, place: domain.Place{ID: 10, Rating: domain.Rating{Score: 45, Count: 1}}, wantStatus: 200, wantScore: 45, wantCount: 1, wantMyScore: 45, wantUncert: false},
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
			handler := New(assets, cat, users, "shavometrbot", token, nil)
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
			handler := New(assets, cat, users, "shavometrbot", token, nil)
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
	handler := New(assets, &catalogFixture{}, nil, "shavometrbot", "123:fixture", nil)
	for path, want := range map[string]string{"/privacy": "<h1>privacy</h1>", "/privacy.css": "body{}"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != http.StatusOK || res.Body.String() != want {
			t.Fatalf("%s: status=%d body=%s", path, res.Code, res.Body)
		}
	}
}

func TestLandingPageIsPublic(t *testing.T) {
	assets := fstest.MapFS{
		"landing.html":    {Data: []byte("<h1>landing</h1>")},
		"landing.en.html": {Data: []byte("<h1>English landing</h1>")},
		"landing.css":     {Data: []byte("body{}")},
		"logo.jpg":        {Data: []byte("logo")},
	}
	handler := New(assets, &catalogFixture{}, nil, "shavometrbot", "123:fixture", nil)
	for path, want := range map[string]string{"/landing": "<h1>landing</h1>", "/landing-en": "<h1>English landing</h1>", "/landing.css": "body{}", "/logo.jpg": "logo"} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != http.StatusOK || res.Body.String() != want {
			t.Fatalf("%s: status=%d body=%s", path, res.Code, res.Body)
		}
	}
}

func TestPlaceDetailAndPanelActions(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, now)
	cat := &catalogFixture{
		scores:     map[int64]domain.Score{10: 43},
		dishScores: map[int64]domain.Score{5: 47},
		saved:      true,
		place: domain.Place{
			ID:               10,
			CityID:           2,
			CityName:         "Тбилиси",
			Name:             "Шаурма №1",
			Address:          "Руставели 1",
			PioneerName:      "Костя",
			YandexReviewsURL: "https://yandex.ru/maps/org/shaurma/1/reviews/",
			Rating:           domain.Rating{Score: 46, Count: 4},
			Reviews:          []domain.Review{{Author: "Анна", Score: 50, Text: "Топ"}},
		},
		dishes: []domain.Dish{
			{
				ID:     5,
				Name:   "Классическая",
				Price:  &domain.Money{Minor: 1400, Currency: "GEL", Digits: 2},
				Rating: domain.Rating{Score: 48, Count: 2},
			},
		},
	}
	users := &userFixture{}
	handler := New(assets, cat, users, "shavometrbot", token, nil)

	res := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/place?id=10", nil)
	req.Header.Set("X-Telegram-Init-Data", valid)
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/place status=%d body=%s", res.Code, res.Body)
	}
	var detail placeDetailResponse
	if err := json.Unmarshal(res.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.CityID != 2 || detail.Place.MyScore != 43 || !detail.Saved || len(detail.Dishes) != 1 || detail.Dishes[0].MyScore != 47 || detail.Dishes[0].Price != "14 ₾" {
		t.Fatalf("неожиданный ответ /api/place: %+v", detail)
	}

	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.Header.Set("X-Telegram-Init-Data", valid)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		return rec
	}

	if rec := post("/api/rate", `{"dish_id":5,"score":46}`); rec.Code != http.StatusOK || cat.ratedDishID != 5 || cat.ratedScore != 46 {
		t.Fatalf("оценка блюда в панели: code=%d dish=%d score=%d body=%s", rec.Code, cat.ratedDishID, cat.ratedScore, rec.Body)
	}
	delReq := httptest.NewRequest("DELETE", "/api/rate?dish_id=5", nil)
	delReq.Header.Set("X-Telegram-Init-Data", valid)
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK || cat.deletedDish != 5 {
		t.Fatalf("удаление оценки блюда: code=%d dish=%d body=%s", delRec.Code, cat.deletedDish, delRec.Body)
	}
	for _, path := range []string{"/api/dish", "/api/dish?dish_id=0", "/api/dish?dish_id=abc"} {
		badReq := httptest.NewRequest("DELETE", path, nil)
		badReq.Header.Set("X-Telegram-Init-Data", valid)
		badRec := httptest.NewRecorder()
		handler.ServeHTTP(badRec, badReq)
		if badRec.Code != http.StatusBadRequest {
			t.Fatalf("%s: ожидался 400, получено %d", path, badRec.Code)
		}
	}
	dishDelReq := httptest.NewRequest("DELETE", "/api/dish?dish_id=6", nil)
	dishDelReq.Header.Set("X-Telegram-Init-Data", valid)
	dishDelRec := httptest.NewRecorder()
	handler.ServeHTTP(dishDelRec, dishDelReq)
	if dishDelRec.Code != http.StatusOK || cat.deletedDish != 6 || cat.deletedUserID != 42 {
		t.Fatalf("удаление блюда: code=%d dish=%d user=%d body=%s", dishDelRec.Code, cat.deletedDish, cat.deletedUserID, dishDelRec.Body)
	}
	if rec := post("/api/place/save", `{"place_id":10}`); rec.Code != http.StatusOK || cat.saved {
		t.Fatalf("переключение закладки: code=%d saved=%v body=%s", rec.Code, cat.saved, rec.Body)
	}
	if rec := post("/api/dishes", `{"place_id":10,"name":"Сырная","price":"16"}`); rec.Code != http.StatusOK || cat.addedDishName != "Сырная" || cat.addedPrice != "16" {
		t.Fatalf("добавление блюда: code=%d name=%q price=%q body=%s", rec.Code, cat.addedDishName, cat.addedPrice, rec.Body)
	}
	if rec := post("/api/dishes/price", `{"dish_id":5,"price":"15.50"}`); rec.Code != http.StatusOK || cat.addedPrice != "15.50" {
		t.Fatalf("обновление цены: code=%d price=%q body=%s", rec.Code, cat.addedPrice, rec.Body)
	}
	if rec := post("/api/review", `{"place_id":10,"text":"Отличный лаваш"}`); rec.Code != http.StatusOK || cat.reviewText != "Отличный лаваш" {
		t.Fatalf("отзыв на заведение: code=%d text=%q body=%s", rec.Code, cat.reviewText, rec.Body)
	}
	if rec := post("/api/review", `{"place_id":10,"clear_photo":true}`); rec.Code != http.StatusOK || !cat.savedClearPhoto {
		t.Fatalf("очистка фото отзыва: code=%d clear=%v body=%s", rec.Code, cat.savedClearPhoto, rec.Body)
	}
	if rec := post("/api/review", `{"place_id":10}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("отзыв без текста и без очистки фото: code=%d", rec.Code)
	}
}

func TestNearbyPlacesEndpoint(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, now)
	cat := &catalogFixture{scores: map[int64]domain.Score{1: 45}}
	handler := New(assets, cat, nil, "shavometrbot", token, nil)

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest("POST", "/api/nearby", strings.NewReader(`{"lat":40.001,"lon":45.002}`)))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("без initData ожидался 401, получено %d", unauth.Code)
	}

	for _, bad := range []string{`{}`, `{"lat":40.0}`, `{"lat":95,"lon":45}`, `{"lat":40,"lon":-181}`} {
		req := httptest.NewRequest("POST", "/api/nearby", strings.NewReader(bad))
		req.Header.Set("X-Telegram-Init-Data", valid)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("некорректные координаты %s: ожидался 400, получено %d", bad, rec.Code)
		}
	}

	req := httptest.NewRequest("POST", "/api/nearby", strings.NewReader(`{"lat":40.001,"lon":45.002}`))
	req.Header.Set("X-Telegram-Init-Data", valid)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/nearby status=%d body=%s", rec.Code, rec.Body)
	}
	var resp placesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.City != "Тбилиси" || len(resp.Places) < 2 || resp.Places[0].ID != 1 || resp.Places[0].MyScore != 45 || resp.Places[0].Distance == nil || *resp.Places[0].Distance != 0 {
		t.Fatalf("неожиданный ответ POST /api/nearby: %+v", resp)
	}
	if cat.preferredUser != 42 || cat.preferredCity != 2 {
		t.Fatalf("сохранённый город: user=%d city=%d, хотим 42 и 2", cat.preferredUser, cat.preferredCity)
	}

	cat.preferredCity = 4
	req = httptest.NewRequest("POST", "/api/nearby", strings.NewReader(`{"lat":40.001,"lon":45.002,"keep_city":true}`))
	req.Header.Set("X-Telegram-Init-Data", valid)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || cat.preferredCity != 4 {
		t.Fatalf("геопоиск не должен менять выбранный город: status=%d city=%d", rec.Code, cat.preferredCity)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || resp.City != "Тбилиси" {
		t.Fatalf("геопоиск должен вернуть фактический город: city=%q err=%v", resp.City, err)
	}

}

func assertReviewMineJSON(t *testing.T, reviews []map[string]any, wantMine []bool) {
	t.Helper()
	if len(reviews) != len(wantMine) {
		t.Fatalf("review count=%d want=%d (%+v)", len(reviews), len(wantMine), reviews)
	}
	for i, rv := range reviews {
		if _, hasUserID := rv["user_id"]; hasUserID {
			t.Fatalf("review %d must not expose user_id: %+v", i, rv)
		}
		val, hasMine := rv["mine"]
		if wantMine[i] {
			if !hasMine || val != true {
				t.Fatalf("review %d expected mine:true, got %+v", i, rv)
			}
		} else if hasMine {
			t.Fatalf("review %d expected omitted mine, got %+v", i, rv)
		}
	}
}

func TestReviewMineFlag(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, now)
	placeReviews := []domain.Review{
		{UserID: 42, Author: "Костя", Score: 50, Text: "Мой отзыв"},
		{UserID: 99, Author: "Анна", Score: 45, Text: "Чужой отзыв"},
		{UserID: 0, Author: "Аноним", Score: 40, Text: "Без id"},
	}
	dishReviews := []domain.Review{
		{UserID: 99, Author: "Анна", Score: 44, Text: "Чужое блюдо"},
		{UserID: 42, Author: "Костя", Score: 48, Text: "Моё блюдо"},
	}
	cat := &catalogFixture{
		place: domain.Place{
			ID:      10,
			Name:    "Шаурма №1",
			Rating:  domain.Rating{Score: 46, Count: 3},
			Reviews: placeReviews,
		},
		dishes: []domain.Dish{
			{
				ID:      5,
				Name:    "Классическая",
				Rating:  domain.Rating{Score: 47, Count: 2},
				Reviews: dishReviews,
			},
		},
		dish: domain.Dish{
			ID:      5,
			Name:    "Классическая",
			Rating:  domain.Rating{Score: 47, Count: 2},
			Reviews: dishReviews,
		},
	}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)

	t.Run("GET /api/place authenticated", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/place?id=10", nil)
		req.Header.Set("X-Telegram-Init-Data", valid)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		var raw struct {
			Reviews []map[string]any `json:"reviews"`
			Dishes  []struct {
				Reviews []map[string]any `json:"reviews"`
			} `json:"dishes"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		assertReviewMineJSON(t, raw.Reviews, []bool{true, false, false})
		if len(raw.Dishes) != 1 {
			t.Fatalf("dishes=%d want 1", len(raw.Dishes))
		}
		assertReviewMineJSON(t, raw.Dishes[0].Reviews, []bool{false, true})
	})

	t.Run("GET /api/place unauthenticated", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/place?id=10", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		var raw struct {
			Reviews []map[string]any `json:"reviews"`
			Dishes  []struct {
				Reviews []map[string]any `json:"reviews"`
			} `json:"dishes"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		assertReviewMineJSON(t, raw.Reviews, []bool{false, false, false})
		if len(raw.Dishes) != 1 {
			t.Fatalf("dishes=%d want 1", len(raw.Dishes))
		}
		assertReviewMineJSON(t, raw.Dishes[0].Reviews, []bool{false, false})
	})

	t.Run("POST /api/review place and dish", func(t *testing.T) {
		cases := []struct {
			name     string
			body     string
			wantText string
			wantMine []bool
		}{
			{
				name:     "place review",
				body:     `{"place_id":10,"text":"Обновлённый отзыв"}`,
				wantText: "Обновлённый отзыв",
				wantMine: []bool{true, false, false},
			},
			{
				name:     "dish review",
				body:     `{"dish_id":5,"text":"Обновлённое блюдо"}`,
				wantText: "Обновлённое блюдо",
				wantMine: []bool{false, true},
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest("POST", "/api/review", strings.NewReader(tc.body))
				req.Header.Set("X-Telegram-Init-Data", valid)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
				}
				var raw struct {
					Reviews []map[string]any `json:"reviews"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
					t.Fatal(err)
				}
				assertReviewMineJSON(t, raw.Reviews, tc.wantMine)
				var resp reviewResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatal(err)
				}
				found := false
				for _, rv := range resp.Reviews {
					if rv.Mine && rv.Text == tc.wantText {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected viewer review with text %q and mine=true, got %+v", tc.wantText, resp.Reviews)
				}
			})
		}
	})
}

func assertMapPlaceAliases(t *testing.T, place mapPlace, wantContains []string) {
	t.Helper()
	seen := make(map[string]bool, len(place.Aliases))
	for _, alias := range place.Aliases {
		if strings.TrimSpace(alias) == "" {
			t.Fatalf("place %d has blank alias in %+v", place.ID, place.Aliases)
		}
		if strings.EqualFold(alias, place.Name) || (place.LatinName != "" && strings.EqualFold(alias, place.LatinName)) {
			t.Fatalf("place %d alias %q duplicates name %q or en_name %q", place.ID, alias, place.Name, place.LatinName)
		}
		key := strings.ToLower(alias)
		if seen[key] {
			t.Fatalf("place %d has duplicate alias %q in %+v", place.ID, alias, place.Aliases)
		}
		seen[key] = true
	}
	for _, want := range wantContains {
		if !seen[strings.ToLower(want)] {
			t.Fatalf("place %d aliases %+v missing %q", place.ID, place.Aliases, want)
		}
	}
}

func TestPlaceAliasesJSON(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	now := time.Now()
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, now)
	cat := &catalogFixture{
		place: domain.Place{
			ID:      901,
			Name:    "ფუდმენი",
			Aliases: []string{"Foodman", "foodman", "Фудмен", "  ", "ფუდმენი"},
			Rating:  domain.Rating{Score: 46, Count: 3},
		},
	}
	handler := New(assets, cat, nil, "shavometrbot", token, nil)

	wantLatin := domain.GeorgianToLatin("ფუდმენი")
	wantCyr := domain.GeorgianToCyrillic("ფუდმენი")

	checkPlacesList := func(t *testing.T, body []byte) {
		t.Helper()
		var resp placesResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			t.Fatal(err)
		}
		var raw struct {
			Places []map[string]any `json:"places"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			t.Fatal(err)
		}
		found900, found901 := false, false
		for i, p := range resp.Places {
			switch p.ID {
			case 900:
				found900 = true
				if _, hasAliases := raw.Places[i]["aliases"]; hasAliases {
					t.Fatalf("place 900 without aliases should omit aliases field: %+v", raw.Places[i])
				}
			case 901:
				found901 = true
				if p.LatinName != "Foodman" {
					t.Fatalf("place 901 en_name=%q want Foodman", p.LatinName)
				}
				assertMapPlaceAliases(t, p, []string{wantLatin, wantCyr})
			}
		}
		if !found900 || !found901 {
			t.Fatalf("missing expected places in response: 900=%v 901=%v", found900, found901)
		}
	}

	t.Run("GET /api/places", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/places?city=2", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		checkPlacesList(t, rec.Body.Bytes())
	})

	t.Run("POST /api/nearby", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/api/nearby", strings.NewReader(`{"lat":40.001,"lon":45.002}`))
		req.Header.Set("X-Telegram-Init-Data", valid)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		checkPlacesList(t, rec.Body.Bytes())
	})

	t.Run("GET /api/place", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/api/place?id=901", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
		}
		var detail placeDetailResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
			t.Fatal(err)
		}
		if detail.Place.LatinName != "Foodman" {
			t.Fatalf("place 901 en_name=%q want Foodman", detail.Place.LatinName)
		}
		assertMapPlaceAliases(t, detail.Place, []string{"Фудмен", wantLatin, wantCyr})
	})
}

func TestMiniAppClientVersionSync(t *testing.T) {
	const token = "123:fixture"
	cat := &catalogFixture{}
	users := &userFixture{}
	handler := New(fstest.MapFS{}, cat, users, "shavometrbot", token, nil)
	valid := signInitData(t, token, `{"id":42,"first_name":"Test"}`, time.Now())

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest("POST", "/api/client", strings.NewReader(`{"version":"9.6"}`)))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("ожидался 401 без initData, получено %d", unauth.Code)
	}

	req := httptest.NewRequest("POST", "/api/client", strings.NewReader(`{"version":"9.6"}`))
	req.Header.Set("X-Telegram-Init-Data", valid)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/client: %d %s", rec.Code, rec.Body)
	}
	if len(users.miniAppOpened) != 1 || users.miniAppOpened[0].userID != 42 || users.miniAppOpened[0].version != "9.6" {
		t.Fatalf("неожиданный вызов RecordMiniAppOpen: %+v", users.miniAppOpened)
	}

	headerReq := httptest.NewRequest("GET", "/api/places?city=2", nil)
	headerReq.Header.Set("X-Telegram-Init-Data", valid)
	headerReq.Header.Set("X-Telegram-WebApp-Version", "10.4")
	headerRec := httptest.NewRecorder()
	handler.ServeHTTP(headerRec, headerReq)
	if headerRec.Code != http.StatusOK {
		t.Fatalf("GET /api/places: %d", headerRec.Code)
	}
	if len(users.miniAppOpened) != 2 || users.miniAppOpened[1].version != "10.4" {
		t.Fatalf("ожидалась фиксация X-Telegram-WebApp-Version: %+v", users.miniAppOpened)
	}
}

func TestDeleteReviewText(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, time.Now())

	cases := []struct {
		name       string
		data       string
		query      string
		hideErr    error
		wantStatus int
		wantPlace  int64
		wantDish   int64
	}{
		{name: "no auth", query: "?place_id=10", wantStatus: http.StatusUnauthorized},
		{name: "no ids", data: valid, query: "", wantStatus: http.StatusBadRequest},
		{name: "both ids", data: valid, query: "?place_id=10&dish_id=5", wantStatus: http.StatusBadRequest},
		{name: "invalid dish id", data: valid, query: "?dish_id=0", wantStatus: http.StatusBadRequest},
		{name: "db err", data: valid, query: "?place_id=10", hideErr: errors.New("db"), wantStatus: http.StatusServiceUnavailable},
		{name: "place", data: valid, query: "?place_id=10", wantStatus: http.StatusOK, wantPlace: 10},
		{name: "dish", data: valid, query: "?dish_id=5", wantStatus: http.StatusOK, wantDish: 5},
		{name: "already hidden", data: valid, query: "?dish_id=5", hideErr: domain.ErrNotFound, wantStatus: http.StatusOK, wantDish: 5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{
				hideErr: tc.hideErr,
				place:   domain.Place{ID: 10, Reviews: []domain.Review{{UserID: 42, Score: 50}}},
				dish:    domain.Dish{ID: 5, Reviews: []domain.Review{{UserID: 42, Score: 50}}},
			}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("DELETE", "/api/review"+tc.query, nil)
			if tc.data != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.data)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.wantStatus, rec.Body)
			}
			if rec.Code != http.StatusOK {
				return
			}
			if cat.hideCalls != 1 || cat.hiddenUserID != 42 || cat.hiddenPlace != tc.wantPlace || cat.hiddenDish != tc.wantDish || cat.deleteCalls != 0 {
				t.Fatalf("unexpected hide call: calls=%d user=%d place=%d dish=%d delete=%d", cat.hideCalls, cat.hiddenUserID, cat.hiddenPlace, cat.hiddenDish, cat.deleteCalls)
			}
			var resp reviewResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatal(err)
			}
			if len(resp.Reviews) != 1 || !resp.Reviews[0].Mine || resp.Reviews[0].Score != 50 {
				t.Fatalf("unexpected reviews: %+v", resp.Reviews)
			}
		})
	}
}

func TestDeleteDishEndpoint(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, time.Now())

	cases := []struct {
		name       string
		data       string
		query      string
		deleteErr  error
		wantStatus int
	}{
		{name: "no auth", query: "?dish_id=5", wantStatus: http.StatusUnauthorized},
		{name: "missing id", data: valid, query: "", wantStatus: http.StatusBadRequest},
		{name: "invalid id", data: valid, query: "?dish_id=0", wantStatus: http.StatusBadRequest},
		{name: "db err", data: valid, query: "?dish_id=5", deleteErr: errors.New("db"), wantStatus: http.StatusServiceUnavailable},
		{name: "success", data: valid, query: "?dish_id=5", wantStatus: http.StatusOK},
		{name: "already hidden", data: valid, query: "?dish_id=5", deleteErr: domain.ErrNotFound, wantStatus: http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{deleteErr: tc.deleteErr}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("DELETE", "/api/dish"+tc.query, nil)
			if tc.data != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.data)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.wantStatus, rec.Body)
			}
			if rec.Code != http.StatusOK {
				return
			}
			if cat.deleteCalls != 1 || cat.deletedUserID != 42 || cat.deletedDish != 5 {
				t.Fatalf("unexpected DeleteDish call: calls=%d user=%d dish=%d", cat.deleteCalls, cat.deletedUserID, cat.deletedDish)
			}
			var resp struct {
				Deleted bool `json:"deleted"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || !resp.Deleted {
				t.Fatalf("unexpected response: %s (%v)", rec.Body, err)
			}
		})
	}
}

func TestDishMineFlag(t *testing.T) {
	const token = "123:fixture"
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	valid := signInitData(t, token, `{"id":42,"username":"kostya","first_name":"Костя","language_code":"ru"}`, time.Now())
	cat := &catalogFixture{
		place: domain.Place{ID: 10, Name: "Шаурма"},
		dishes: []domain.Dish{
			{ID: 5, CreatedBy: 42, Name: "Моё блюдо"},
			{ID: 6, CreatedBy: 99, Name: "Чужое блюдо"},
		},
	}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
	req := httptest.NewRequest("GET", "/api/place?id=10", nil)
	req.Header.Set("X-Telegram-Init-Data", valid)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	var detail placeDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.Dishes) != 2 || !detail.Dishes[0].Mine || detail.Dishes[1].Mine {
		t.Fatalf("unexpected mine flags: %+v", detail.Dishes)
	}
}

func TestPlacesSavedFlag(t *testing.T) {
	const token = "123:fixture"
	cat := &catalogFixture{savedIDs: map[int64]bool{105: true, 901: true}}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
	signed := signInitData(t, token, `{"id":42,"first_name":"A"}`, time.Now())
	req := httptest.NewRequest("GET", "/api/places?city=2", nil)
	req.Header.Set("X-Telegram-Init-Data", signed)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body)
	}
	var data placesResponse
	if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	byID := map[int64]bool{}
	for _, place := range data.Places {
		byID[place.ID] = place.Saved
	}
	if !byID[105] || byID[1] {
		t.Fatalf("saved flag не выставлен: %+v", byID)
	}
	nearbyReq := httptest.NewRequest("POST", "/api/nearby", strings.NewReader(`{"lat":40.001,"lon":45.002}`))
	nearbyReq.Header.Set("X-Telegram-Init-Data", signed)
	nearbyRes := httptest.NewRecorder()
	handler.ServeHTTP(nearbyRes, nearbyReq)
	if nearbyRes.Code != http.StatusOK {
		t.Fatalf("nearby status=%d body=%s", nearbyRes.Code, nearbyRes.Body)
	}
	var nearby placesResponse
	if err := json.Unmarshal(nearbyRes.Body.Bytes(), &nearby); err != nil {
		t.Fatal(err)
	}
	if len(nearby.Places) == 0 || nearby.Places[0].Saved {
		t.Fatalf("в nearby saved должен быть false для несохранённого места: %+v", nearby.Places)
	}
}

func TestPlacesLikeCounts(t *testing.T) {
	const token = "123:fixture"
	cat := &catalogFixture{likeCounts: map[int64]domain.PlaceLikeCounts{
		105: {Likes: 3, Dislikes: 1},
		901: {Likes: 2},
	}}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
	signed := signInitData(t, token, `{"id":42,"first_name":"A"}`, time.Now())

	listReq := httptest.NewRequest("GET", "/api/places?city=2", nil)
	listReq.Header.Set("X-Telegram-Init-Data", signed)
	listRes := httptest.NewRecorder()
	handler.ServeHTTP(listRes, listReq)
	if listRes.Code != http.StatusOK {
		t.Fatalf("places status=%d body=%s", listRes.Code, listRes.Body)
	}
	var list placesResponse
	if err := json.Unmarshal(listRes.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	byID := make(map[int64]mapPlace, len(list.Places))
	for _, place := range list.Places {
		byID[place.ID] = place
	}
	if got := byID[105]; got.Likes != 3 || got.Dislikes != 1 {
		t.Fatalf("лайки места в списке: %+v", got)
	}
	if got := byID[901]; got.Likes != 2 || got.Dislikes != 0 {
		t.Fatalf("лайки места без дизлайков: %+v", got)
	}
	if got := byID[1]; got.Likes != 0 || got.Dislikes != 0 {
		t.Fatalf("место без лайков: %+v", got)
	}

	detailReq := httptest.NewRequest("GET", "/api/place?id=105", nil)
	detailReq.Header.Set("X-Telegram-Init-Data", signed)
	detailRes := httptest.NewRecorder()
	handler.ServeHTTP(detailRes, detailReq)
	if detailRes.Code != http.StatusOK {
		t.Fatalf("place status=%d body=%s", detailRes.Code, detailRes.Body)
	}
	var detail placeDetailResponse
	if err := json.Unmarshal(detailRes.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Place.Likes != 3 || detail.Place.Dislikes != 1 {
		t.Fatalf("лайки в карточке: %+v", detail.Place)
	}
}

func TestDiscover(t *testing.T) {
	const token = "123:fixture"
	newCat := func() *catalogFixture {
		return &catalogFixture{
			randomPlaces: []domain.Place{{ID: 901, Name: "ფუდმენი", Aliases: []string{"Foodman"}}, {ID: 900, Name: "В каталоге"}},
			savedIDs:     map[int64]bool{901: true},
		}
	}
	signed := signInitData(t, token, `{"id":42,"first_name":"A"}`, time.Now())
	for _, tc := range []struct {
		name    string
		query   string
		status  int
		limit   int
		exclude []int64
	}{
		{"defaults", "", http.StatusOK, 20, nil},
		{"explicit limit and exclude", "?exclude=5,%208,7&limit=3", http.StatusOK, 3, []int64{5, 8, 7}},
		{"limit zero", "?limit=0", http.StatusBadRequest, 0, nil},
		{"limit too high", "?limit=51", http.StatusBadRequest, 0, nil},
		{"limit not a number", "?limit=abc", http.StatusBadRequest, 0, nil},
		{"exclude invalid", "?exclude=5,x", http.StatusBadRequest, 0, nil},
		{"exclude zero", "?exclude=0", http.StatusBadRequest, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := newCat()
			assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("GET", "/api/discover"+tc.query, nil)
			req.Header.Set("X-Telegram-Init-Data", signed)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status != http.StatusOK {
				return
			}
			if cat.randomLimit != tc.limit || strings.Join(fmtSprintInts(cat.randomExclude), ",") != strings.Join(fmtSprintInts(tc.exclude), ",") {
				t.Fatalf("repo args: exclude=%v limit=%d", cat.randomExclude, cat.randomLimit)
			}
			var data placesResponse
			if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if data.BotUsername != "shavometrbot" || len(data.Places) != 2 || !data.Places[0].Saved || data.Places[1].Saved {
				t.Fatalf("discover response: %+v", data)
			}
		})
	}
	cat := newCat()
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("GET", "/api/discover", nil))
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("без initData discover должен отдать 401, получено %d", res.Code)
	}
}

func TestDiscoverWithPanelToken(t *testing.T) {
	const token = "123:fixture"
	key := NewSigningKey(token)
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	valid := PanelToken(key, 42, time.Now())
	parts := strings.Split(valid, ".")
	tampered := "43." + parts[1] + "." + parts[2]
	for _, tc := range []struct {
		name   string
		header string
		status int
	}{
		{"valid", valid, http.StatusOK},
		{"missing", "", http.StatusUnauthorized},
		{"expired", panelToken(key, 42, time.Now().Add(-time.Hour).Unix()), http.StatusUnauthorized},
		{"foreign signature", tampered, http.StatusUnauthorized},
		{"wrong key", PanelToken(NewSigningKey("999:other"), 42, time.Now()), http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{randomPlaces: []domain.Place{{ID: 901, Name: "ფუდმენი"}}}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("GET", "/api/discover", nil)
			if tc.header != "" {
				req.Header.Set(panelTokenHeader, tc.header)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d want %d body=%s", res.Code, tc.status, res.Body)
			}
			if tc.status == http.StatusOK && cat.ratedUserID != 42 {
				t.Fatalf("panel token user=%d, want 42", cat.ratedUserID)
			}
		})
	}
}

func fmtSprintInts(values []int64) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strconv.FormatInt(v, 10))
	}
	return out
}

func TestPlaceEdit(t *testing.T) {
	const token = "123:fixture"
	signed := func(id string) string { return signInitData(t, token, `{"id":`+id+`,"first_name":"A"}`, time.Now()) }
	for _, tc := range []struct {
		name   string
		body   string
		signed string
		update error
		status int
	}{
		{"без авторизации", `{"place_id":55}`, "", nil, http.StatusUnauthorized},
		{"некорректный JSON", `{`, signed("42"), nil, http.StatusBadRequest},
		{"без place_id", `{"name":"Новое"}`, signed("42"), nil, http.StatusBadRequest},
		{"нулевой place_id", `{"place_id":0}`, signed("42"), nil, http.StatusBadRequest},
		{"полукоординаты", `{"place_id":55,"lat":41.7}`, signed("42"), nil, http.StatusBadRequest},
		{"ошибка валидации сервиса", `{"place_id":55,"name":"Ш"}`, signed("42"), domain.ValidationError(domain.ErrNameTooLong120), http.StatusBadRequest},
		{"чужое заведение", `{"place_id":55,"name":"Шаурма"}`, signed("42"), domain.ErrNotFound, http.StatusNotFound},
		{"чужие строки", `{"place_id":55,"name":"Шаурма"}`, signed("42"), domain.ErrForeignContent, http.StatusForbidden},
		{"ошибка сервиса", `{"place_id":55,"name":"Шаурма"}`, signed("42"), errors.New("db failure"), http.StatusServiceUnavailable},
		{"успешная правка", `{"place_id":55,"name":"Новая шаурма","lat":41.7,"lon":44.8}`, signed("42"), nil, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{
				place:     domain.Place{ID: 55, CreatedBy: 42, Name: "Шаурма", Rating: domain.Rating{Score: 45, Count: 2}},
				updateErr: tc.update,
			}
			assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("POST", "/api/place/edit", strings.NewReader(tc.body))
			if tc.signed != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.signed)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status != http.StatusOK {
				return
			}
			if cat.updatedPlace != 55 || cat.updatedBy != 42 {
				t.Fatalf("обновление заведения: id=%d user=%d", cat.updatedPlace, cat.updatedBy)
			}
			if cat.updatedName == nil || *cat.updatedName != "Новая шаурма" || cat.updatedPoint == nil || cat.updatedPoint.Lat != 41.7 {
				t.Fatalf("правка не проброшена: name=%v point=%+v", cat.updatedName, cat.updatedPoint)
			}
			var data placeDetailResponse
			if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if data.Place.ID != 55 || !data.CanEdit {
				t.Fatalf("ответ правки: %+v", data)
			}
		})
	}
}

func TestPlaceDelete(t *testing.T) {
	const token = "123:fixture"
	signed := signInitData(t, token, `{"id":42,"first_name":"A"}`, time.Now())
	for _, tc := range []struct {
		name      string
		query     string
		signed    string
		deleteErr error
		status    int
	}{
		{"без авторизации", "?place_id=55", "", nil, http.StatusUnauthorized},
		{"без place_id", "", signed, nil, http.StatusBadRequest},
		{"нулевой place_id", "?place_id=0", signed, nil, http.StatusBadRequest},
		{"не число", "?place_id=abc", signed, nil, http.StatusBadRequest},
		{"лишний параметр", "?place_id=55&x=1", signed, nil, http.StatusBadRequest},
		{"чужое или отсутствующее", "?place_id=55", signed, domain.ErrNotFound, http.StatusNotFound},
		{"есть чужие строки", "?place_id=55", signed, domain.ErrForeignContent, http.StatusForbidden},
		{"ошибка сервиса", "?place_id=55", signed, errors.New("db failure"), http.StatusServiceUnavailable},
		{"успешное удаление", "?place_id=55", signed, nil, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{placeDeleteErr: tc.deleteErr}
			assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
			handler := New(assets, cat, &userFixture{}, "shavometrbot", token, nil)
			req := httptest.NewRequest("DELETE", "/api/place"+tc.query, nil)
			if tc.signed != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.signed)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status != http.StatusOK {
				return
			}
			if cat.deletedPlace != 55 || cat.deletedUserID != 42 {
				t.Fatalf("удаление: id=%d user=%d", cat.deletedPlace, cat.deletedUserID)
			}
			if !strings.Contains(res.Body.String(), `"deleted":true`) {
				t.Fatalf("ответ: %s", res.Body)
			}
		})
	}
}

func TestPlaceDetailCanEditCanDeletePhoto(t *testing.T) {
	const token = "123:fixture"
	newHandler := func(foreign bool, reviews int) (http.Handler, *catalogFixture) {
		cat := &catalogFixture{
			place:   domain.Place{ID: 55, CreatedBy: 42, CityName: "Тбилиси", Name: "Шаурма", Rating: domain.Rating{Score: 45, Count: reviews}, Reviews: []domain.Review{{UserID: 43, Author: "А", Score: 44, Text: "Вкусно", PhotoFileID: "photo_77"}}},
			foreign: foreign,
		}
		assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
		return New(assets, cat, &userFixture{}, "shavometrbot", token, nil), cat
	}
	signed := func(id string) string { return signInitData(t, token, `{"id":`+id+`,"first_name":"A"}`, time.Now()) }
	for _, tc := range []struct {
		name, id   string
		foreign    bool
		reviews    int
		wantEdit   bool
		wantDelete bool
	}{
		{"владелец без чужих строк", "42", false, 1, true, true},
		{"владелец с чужими строками", "42", true, 1, false, false},
		{"владелец с несколькими оценками", "42", false, 2, true, false},
		{"не владелец", "44", false, 1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler, _ := newHandler(tc.foreign, tc.reviews)
			req := httptest.NewRequest("GET", "/api/place?id=55", nil)
			req.Header.Set("X-Telegram-Init-Data", signed(tc.id))
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			var data placeDetailResponse
			if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if data.CanEdit != tc.wantEdit || data.CanDelete != tc.wantDelete {
				t.Fatalf("can_edit=%v can_delete=%v: %+v", data.CanEdit, data.CanDelete, data)
			}
			if len(data.Reviews) != 1 || data.Reviews[0].PhotoFileID != "photo_77" {
				t.Fatalf("фото отзыва не проброшено: %+v", data.Reviews)
			}
		})
	}
	handler, _ := newHandler(false, 1)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("GET", "/api/place?id=55", nil))
	var data placeDetailResponse
	if err := json.Unmarshal(res.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if data.CanEdit || data.CanDelete || data.Saved {
		t.Fatalf("без initData can_edit/can_delete/saved должны быть false: %+v", data)
	}
}

func photoMultipart(t *testing.T, fields map[string]string, filename, contentType string, data []byte) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", `form-data; name="photo"; filename="`+filename+`"`)
		header.Set("Content-Type", contentType)
		part, err := w.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

var testJPEG = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}

var testPNG = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}

var testWEBP = []byte{'R', 'I', 'F', 'F', 0x10, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}

func TestPhotoUpload(t *testing.T) {
	const token = "123:fixture"
	signed := func(id string) string { return signInitData(t, token, `{"id":`+id+`,"first_name":"A"}`, time.Now()) }
	for _, tc := range []struct {
		name      string
		fields    map[string]string
		filename  string
		declared  string
		data      []byte
		photos    *photoFixture
		actionErr error
		signed    string
		status    int
	}{
		{"без авторизации", map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{}, nil, "", http.StatusUnauthorized},
		{"нет места и блюда", map[string]string{}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{}, nil, signed("42"), http.StatusBadRequest},
		{"и место и блюдо", map[string]string{"place_id": "55", "dish_id": "7"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{}, nil, signed("42"), http.StatusBadRequest},
		{"некорректное place_id", map[string]string{"place_id": "x"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{}, nil, signed("42"), http.StatusBadRequest},
		{"без файла", map[string]string{"place_id": "55"}, "", "image/jpeg", nil, &photoFixture{}, nil, signed("42"), http.StatusBadRequest},
		{"тип не совпал", map[string]string{"place_id": "55"}, "photo.jpg", "image/gif", testJPEG, &photoFixture{}, nil, signed("42"), http.StatusUnsupportedMediaType},
		{"магические байты не совпали", map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", testPNG, &photoFixture{}, nil, signed("42"), http.StatusUnsupportedMediaType},
		{"расширение не совпало", map[string]string{"place_id": "55"}, "photo.png", "image/jpeg", testJPEG, &photoFixture{}, nil, signed("42"), http.StatusUnsupportedMediaType},
		{"подмена имени файла", map[string]string{"place_id": "55"}, "../../photo.php.jpg", "image/jpeg", testJPEG, &photoFixture{fileID: "file_123"}, nil, signed("42"), http.StatusOK},
		{"png с правильными байтами", map[string]string{"place_id": "55"}, "photo.png", "image/png", testPNG, &photoFixture{fileID: "file_png"}, nil, signed("42"), http.StatusOK},
		{"webp с правильными байтами", map[string]string{"dish_id": "7"}, "photo.webp", "image/webp", testWEBP, &photoFixture{fileID: "file_webp"}, nil, signed("42"), http.StatusOK},
		{"telegram не принял файл", map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{uploadErr: errors.New("telegram down")}, nil, signed("42"), http.StatusBadGateway},
		{"нет оценки для отзыва", map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{fileID: "file_123"}, domain.ErrNotFound, signed("42"), http.StatusNotFound},
		{"успешная загрузка к месту", map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{fileID: "file_123"}, nil, signed("42"), http.StatusOK},
		{"успешная загрузка к блюду", map[string]string{"dish_id": "7"}, "photo.jpg", "image/jpeg", testJPEG, &photoFixture{fileID: "file_123"}, nil, signed("42"), http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &catalogFixture{
				actionErr: tc.actionErr,
				place:     domain.Place{ID: 55, Rating: domain.Rating{Score: 45, Count: 2}, Reviews: []domain.Review{{UserID: 42, Score: 47, PhotoFileID: "file_123"}}},
				dish:      domain.Dish{ID: 7, Rating: domain.Rating{Score: 44, Count: 2}, Reviews: []domain.Review{{UserID: 42, Score: 47, PhotoFileID: "file_123"}}},
			}
			users := &userFixture{}
			assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
			handler := New(assets, cat, users, "shavometrbot", token, tc.photos)
			body, contentType := photoMultipart(t, tc.fields, tc.filename, tc.declared, tc.data)
			req := httptest.NewRequest("POST", "/api/photo", body)
			req.Header.Set("Content-Type", contentType)
			if tc.signed != "" {
				req.Header.Set("X-Telegram-Init-Data", tc.signed)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status != http.StatusOK {
				return
			}
			if tc.photos.uploadedUser != 42 || len(tc.photos.uploadedData) == 0 || tc.photos.uploadedName == "" {
				t.Fatalf("upload не передан: %+v", tc.photos)
			}
			if want := "photo" + photoExtension(tc.declared); tc.photos.uploadedName != want {
				t.Fatalf("имя файла: %q, хочется %q", tc.photos.uploadedName, want)
			}
			if cat.savedPhoto != "file_123" && cat.savedPhoto != "file_png" && cat.savedPhoto != "file_webp" {
				t.Fatalf("file_id не сохранён в отзыв: %q", cat.savedPhoto)
			}
			var parsed reviewResponse
			if err := json.Unmarshal(res.Body.Bytes(), &parsed); err != nil {
				t.Fatal(err)
			}
			if len(parsed.Reviews) != 1 || parsed.Reviews[0].PhotoFileID == "" {
				t.Fatalf("ответ без фото: %+v", parsed)
			}
		})
	}
}

func TestPhotoUploadTooLarge(t *testing.T) {
	const token = "123:fixture"
	signed := signInitData(t, token, `{"id":42,"first_name":"A"}`, time.Now())
	big := make([]byte, maxPhotoUploadBytes+1)
	copy(big, testJPEG)
	cat := &catalogFixture{}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, &userFixture{}, "shavometrbot", token, &photoFixture{})
	body, contentType := photoMultipart(t, map[string]string{"place_id": "55"}, "photo.jpg", "image/jpeg", big)
	req := httptest.NewRequest("POST", "/api/photo", body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Telegram-Init-Data", signed)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d body=%s", res.Code, res.Body)
	}
}

func TestPhotoProxy(t *testing.T) {
	const token = "123:fixture"
	for _, tc := range []struct {
		name        string
		query       string
		photos      *photoFixture
		status      int
		contentType string
	}{
		{"без file_id", "", &photoFixture{data: testJPEG}, http.StatusBadRequest, ""},
		{"слишком длинный file_id", "?file_id=" + strings.Repeat("a", 300), &photoFixture{data: testJPEG}, http.StatusBadRequest, ""},
		{"неизвестный file_id", "?file_id=other", &photoFixture{data: testJPEG}, http.StatusNotFound, ""},
		{"файл не image/*", "?file_id=file_1", &photoFixture{data: testJPEG, contentType: "text/html"}, http.StatusBadGateway, ""},
		{"ошибка telegram", "?file_id=file_1", &photoFixture{bytesErr: errors.New("telegram down")}, http.StatusBadGateway, ""},
		{"валидный jpeg", "?file_id=file_1", &photoFixture{data: testJPEG}, http.StatusOK, "image/jpeg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var photos photoService
			if tc.photos != nil {
				photos = tc.photos
			}
			assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
			handler := New(assets, &catalogFixture{}, nil, "shavometrbot", token, photos)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest("GET", "/api/photo"+tc.query, nil))
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status != http.StatusOK {
				return
			}
			if res.Header().Get("Content-Type") != tc.contentType {
				t.Fatalf("Content-Type: %q", res.Header().Get("Content-Type"))
			}
			if res.Header().Get("Cache-Control") != "public, max-age=604800, immutable" {
				t.Fatalf("Cache-Control: %q", res.Header().Get("Cache-Control"))
			}
			if !strings.Contains(res.Body.String(), "JFIF") {
				t.Fatalf("body: %q", res.Body.String())
			}
		})
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, &catalogFixture{}, nil, "shavometrbot", token, nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("GET", "/api/photo?file_id=file_1", nil))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("без photos сервис должен дать 503, получено %d", res.Code)
	}
}
