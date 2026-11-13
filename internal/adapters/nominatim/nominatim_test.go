package nominatim

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func server(t *testing.T, body string) *Client {
	t.Helper()
	c := New("https://nominatim.example")
	c.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("User-Agent") == "" {
				t.Error("запрос без User-Agent")
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
	return c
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

func TestReverseRoundsCoordinates(t *testing.T) {
	var rawQuery string
	c := New("https://nominatim.example")
	c.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			rawQuery = r.URL.RawQuery
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"osm_type":"relation","osm_id":1996871,"name":"Тбилиси","address":{"city":"Тбилиси","country_code":"ge"}}`)),
			}, nil
		}),
	}

	got, err := c.Reverse(t.Context(), domain.Point{Lat: 41.71678, Lon: 44.82719})
	if err != nil {
		t.Fatal(err)
	}
	want := domain.GeoCity{OSMType: "R", OSMID: 1996871, CountryCode: "GE", Name: "Тбилиси"}
	if got != want {
		t.Fatalf("город: %+v, ожидался %+v", got, want)
	}
	if !strings.Contains(rawQuery, "lat=41.72&lon=44.83") {
		t.Fatalf("ожидались округлённые координаты lat=41.72&lon=44.83, получено %q", rawQuery)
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
