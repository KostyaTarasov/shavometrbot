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

func (c *catalogFixture) CityTop(_ context.Context, id int64) (domain.City, []domain.Place, error) {
	if id != 2 {
		return domain.City{}, nil, domain.ErrNotFound
	}
	return domain.City{Name: "Тбилиси"}, []domain.Place{{ID: 1, Name: "В каталоге, без точки"}}, nil
}

func (c *catalogFixture) Nearby(_ context.Context, p domain.Point) ([]domain.Place, bool, error) {
	c.nearbyCalls++
	if p != (domain.Point{Lat: 40.001, Lon: 45.002}) {
		return nil, false, domain.ErrNotFound
	}
	return []domain.Place{{
		ID: 1, Name: "Шаурма", Point: &domain.Point{Lat: 40.003, Lon: 45.004},
		Rating: domain.Rating{Score: 46, Count: 2}, Distance: 250, PioneerName: "Личное поле",
	}}, false, nil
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
			if test.name == "nearby" {
				if len(data.Places) != 1 || data.Places[0].Distance == nil || *data.Places[0].Distance != 250 ||
					data.Places[0].Score != 46 || data.Places[0].Lat != 40.003 ||
					strings.Contains(res.Body.String(), "40.001") || strings.Contains(res.Body.String(), "Личное поле") {
					t.Fatalf("incorrect map data: %s", res.Body)
				}
			} else if data.City != "Тбилиси" || data.Places == nil || len(data.Places) != 0 {
				t.Fatalf("incorrect empty city: %s", res.Body)
			}
		})
	}
	if cat.nearbyCalls != 1 {
		t.Fatalf("nearby searches=%d, want 1", cat.nearbyCalls)
	}
}
