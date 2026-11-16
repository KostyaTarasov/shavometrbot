package mapweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	nearbyCalls int
}

func (c *catalogFixture) CityMap(_ context.Context, id int64) (domain.City, []domain.Place, error) {
	if id == 4 {
		return domain.City{Name: "Город без точек"}, []domain.Place{{ID: 1}}, nil
	}
	if id != 2 {
		return domain.City{}, nil, domain.ErrNotFound
	}
	places := []domain.Place{{ID: 900, Name: "В каталоге, без точки"}}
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

func TestMapAccessAndResponse(t *testing.T) {
	const token = "123:fixture"
	cat := &catalogFixture{}
	point := func(userID int64, ref string) (domain.Point, bool) {
		return domain.Point{Lat: 40.001, Lon: 45.002}, userID == 42 && ref == "fixture"
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("<main>map</main>")}}
	handler := New(assets, cat, point, "shavometrbot", token)
	now := time.Now()
	signed := func(id string, issued time.Time) string {
		date := strconv.FormatInt(issued.Unix(), 10)
		user := `{"id":` + id + `,"first_name":"A+B %20"}`
		secret := hmac.New(sha256.New, []byte("WebAppData"))
		_, _ = secret.Write([]byte(token))
		hash := hmac.New(sha256.New, secret.Sum(nil))
		_, _ = hash.Write([]byte("auth_date=" + date + "\nsignature=test\nuser=" + user))
		return url.Values{"auth_date": {date}, "signature": {"test"}, "user": {user}, "hash": {hex.EncodeToString(hash.Sum(nil))}}.Encode()
	}
	valid := signed("42", now)
	cases := []struct {
		name, path, data string
		status           int
	}{
		{"city without position", "?city=2", "", 200},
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
			if data.City != "Тбилиси" || len(data.Places) != 106 || data.Places[0].Score != 46 ||
				data.Places[0].Lat == nil || *data.Places[0].Lat != 40.003 ||
				data.Places[105].ID != 900 || data.Places[105].Lat != nil || data.Places[105].Lon != nil ||
				strings.Contains(res.Body.String(), "40.001") ||
				strings.Contains(res.Body.String(), "Личное поле") {
				t.Fatalf("incorrect map data: city=%q, count=%d", data.City, len(data.Places))
			}
			if test.name == "nearby" {
				first, second := data.Places[0], data.Places[1]
				if first.ID != 1 || first.Distance == nil || *first.Distance != 0 ||
					second.ID != 2 || second.Distance == nil || *second.Distance != 250 || data.Places[2].Distance != nil {
					t.Fatalf("nearby markers must go first, got %+v", data.Places[:3])
				}
			} else if data.Places[0].ID != 105 || data.Places[0].Distance != nil {
				t.Fatalf("city should preserve its order and have no distances: %+v", data.Places[0])
			}
		})
	}
	if cat.nearbyCalls != 1 {
		t.Fatalf("nearby searches=%d, want 1", cat.nearbyCalls)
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
