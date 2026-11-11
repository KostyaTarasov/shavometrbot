package nominatim

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func server(t *testing.T, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("запрос без User-Agent")
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL)
}

func TestReverse(t *testing.T) {
	tests := []struct {
		name, body string
		want       domain.GeoCity
		ok         bool
	}{
		{"город", `{"osm_type":"relation","osm_id":2555133,"name":"Москва","address":{"city":"Москва","country_code":"ru"}}`,
			domain.GeoCity{OSMType: "R", OSMID: 2555133, CountryCode: "RU", Name: "Москва"}, true},
		{"посёлок", `{"osm_type":"node","osm_id":5,"name":"","address":{"village":"Сасово","country_code":"ru"}}`,
			domain.GeoCity{OSMType: "N", OSMID: 5, CountryCode: "RU", Name: "Сасово"}, true},
		{"море", `{"error":"Unable to geocode"}`, domain.GeoCity{}, false},
	}
	for _, tt := range tests {
		got, err := server(t, tt.body).Reverse(context.Background(), domain.Point{Lat: 55.75, Lon: 37.62})
		if tt.ok != (err == nil) || got != tt.want {
			t.Errorf("%s: %+v, %v", tt.name, got, err)
		}
		if !tt.ok && !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%s: ожидалось «не найдено», получено %v", tt.name, err)
		}
	}
}

func TestSearch(t *testing.T) {
	p, err := server(t, `[{"lat":"41.7151","lon":"44.8271"}]`).Search(context.Background(), "Тбилиси, Руставели 1")
	if err != nil || p != (domain.Point{Lat: 41.7151, Lon: 44.8271}) {
		t.Fatalf("%+v, %v", p, err)
	}
	if _, err := server(t, `[]`).Search(context.Background(), "нет такого"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("пустой ответ: %v", err)
	}
}
