package nominatim

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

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
		{"город", `{"osm_type":"relation","osm_id":1996871,"name":"Тбилиси","address":{"city":"Тбилиси","country_code":"ge"},"namedetails":{"name":"თბილისი","name:en":"Tbilisi","old_name":"Тифлис"}}`,
			domain.GeoCity{OSMType: "R", OSMID: 1996871, CountryCode: "GE", Name: "Тбилиси", Aliases: []string{"თბილისი", "Tbilisi"}}, true},
		{"иной объект", `{"osm_type":"relation","osm_id":1,"name":"Ваке","address":{"city":"Тбилиси","country_code":"ge"},"namedetails":{"name:en":"Vake"}}`,
			domain.GeoCity{OSMType: "R", OSMID: 1, CountryCode: "GE", Name: "Тбилиси"}, true},
		{"посёлок", `{"osm_type":"node","osm_id":5,"name":"","address":{"village":"Сасово","country_code":"ru"}}`,
			domain.GeoCity{OSMType: "N", OSMID: 5, CountryCode: "RU", Name: "Сасово"}, true},
		{"море", `{"error":"Unable to geocode"}`, domain.GeoCity{}, false},
	}
	for _, tt := range tests {
		got, err := server(t, tt.body).Reverse(context.Background(), domain.Point{Lat: 55.75, Lon: 37.62})
		if tt.ok != (err == nil) || !reflect.DeepEqual(got, tt.want) {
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
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("город: %+v, ожидался %+v", got, want)
	}
	if !strings.Contains(rawQuery, "lat=41.72&lon=44.83") || !strings.Contains(rawQuery, "namedetails=1") {
		t.Fatalf("ожидались округлённые координаты lat=41.72&lon=44.83 и namedetails=1, получено %q", rawQuery)
	}
}

func TestReverseCachesByRoundedPointWithoutRateWait(t *testing.T) {
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	var calls int
	c := New("https://nominatim.example")
	c.now = func() time.Time { return now }
	c.interval = 5 * time.Second
	c.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"osm_type":"relation","osm_id":1996871,"name":"Тбилиси","address":{"city":"Тбилиси","country_code":"ge"}}`)),
			}, nil
		}),
	}

	first, err := c.Reverse(t.Context(), domain.Point{Lat: 41.7161, Lon: 44.8261})
	if err != nil || calls != 1 {
		t.Fatalf("первый вызов Reverse: calls=%d err=%v", calls, err)
	}

	start := time.Now()
	second, err := c.Reverse(t.Context(), domain.Point{Lat: 41.7244, Lon: 44.8339})
	if err != nil || !reflect.DeepEqual(second, first) || calls != 1 {
		t.Fatalf("ожидалось попадание в кэш по округлённой точке: second=%+v calls=%d err=%v", second, calls, err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("попадание в кэш не должно ждать лимитер Nominatim: %s", elapsed)
	}

	c.interval = 0
	now = now.Add(cacheTTL + time.Minute)
	third, err := c.Reverse(t.Context(), domain.Point{Lat: 41.72, Lon: 44.83})
	if err != nil || !reflect.DeepEqual(third, first) || calls != 2 {
		t.Fatalf("после истечения TTL ожидался повторный запрос: third=%+v calls=%d err=%v", third, calls, err)
	}
}

func TestSearch(t *testing.T) {
	p, err := server(t, `[{"lat":"41.7151","lon":"44.8271"}]`).Search(context.Background(), "Тбилиси, Руставели 1", domain.GeoBias{})
	if err != nil || p != (domain.Point{Lat: 41.7151, Lon: 44.8271}) {
		t.Fatalf("%+v, %v", p, err)
	}

	var emptyCalls int
	emptyClient := New("https://nominatim.example")
	emptyClient.interval = 0
	emptyClient.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			emptyCalls++
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`[]`))}, nil
		}),
	}
	if _, err := emptyClient.Search(t.Context(), "нет такого", domain.GeoBias{}); !errors.Is(err, domain.ErrNotFound) || emptyCalls != 1 {
		t.Fatalf("пустой ответ без bias: calls=%d err=%v", emptyCalls, err)
	}

	bias := domain.GeoBias{
		CountryCode: "GE",
		Bounds:      &domain.GeoBounds{MinLat: 41.615, MinLon: 44.727, MaxLat: 41.815, MaxLon: 44.927},
	}
	var biasedQueries []url.Values
	biasedClient := New("https://nominatim.example")
	biasedClient.interval = 0
	biasedClient.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			biasedQueries = append(biasedQueries, r.URL.Query())
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`[{"lat":"41.7151","lon":"44.8271"}]`))}, nil
		}),
	}
	got, err := biasedClient.Search(t.Context(), "Руставели 1", bias)
	if err != nil || got != (domain.Point{Lat: 41.7151, Lon: 44.8271}) || len(biasedQueries) != 1 {
		t.Fatalf("поиск с bias: got=%+v calls=%d err=%v", got, len(biasedQueries), err)
	}
	q := biasedQueries[0]
	if q.Get("countrycodes") != "ge" || q.Get("viewbox") != "44.7270,41.8150,44.9270,41.6150" || q.Has("bounded") {
		t.Fatalf("неожиданные параметры запроса с bias: %v", q)
	}

	var fallbackQueries []url.Values
	responses := []string{`[]`, `[{"lat":"40.1772","lon":"44.5035"}]`}
	fallbackClient := New("https://nominatim.example")
	fallbackClient.interval = 0
	fallbackClient.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			idx := len(fallbackQueries)
			fallbackQueries = append(fallbackQueries, r.URL.Query())
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(responses[idx]))}, nil
		}),
	}
	gotFallback, err := fallbackClient.Search(t.Context(), "Ереван, Туманяна 10", bias)
	if err != nil || gotFallback != (domain.Point{Lat: 40.1772, Lon: 44.5035}) || len(fallbackQueries) != 2 {
		t.Fatalf("повтор без bias: got=%+v calls=%d err=%v", gotFallback, len(fallbackQueries), err)
	}
	if fallbackQueries[0].Get("countrycodes") != "ge" || fallbackQueries[0].Get("viewbox") == "" {
		t.Fatalf("первый запрос должен содержать bias: %v", fallbackQueries[0])
	}
	if fallbackQueries[1].Has("countrycodes") || fallbackQueries[1].Has("viewbox") || fallbackQueries[1].Has("bounded") {
		t.Fatalf("повторный запрос должен быть без countrycodes и viewbox: %v", fallbackQueries[1])
	}
}
