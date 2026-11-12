package googleplaces

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestLookupAndDetails(t *testing.T) {
	if New(DefaultBaseURL, "   ") != nil {
		t.Fatal("пустой ключ должен возвращать nil")
	}
	client := New("https://places.example/v1", "secret-key")
	client.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("X-Goog-Api-Key") != "secret-key" {
				t.Errorf("неверный заголовок ключа: %s", r.Header.Get("X-Goog-Api-Key"))
			}
			body := `{"places":[{"id":"ChIJ123","rating":4.57,"userRatingCount":128,"priceRange":{"startPrice":{"currencyCode":"GEL","units":"12"},"endPrice":{"currencyCode":"GEL","units":"20"}}}]}`
			if strings.HasPrefix(r.URL.Path, "/v1/places/ChIJ123") {
				body = `{"id":"ChIJ123","rating":4.6,"userRatingCount":130,"priceLevel":"PRICE_LEVEL_INEXPENSIVE"}`
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
	info, err := client.Lookup(t.Context(), domain.Place{Name: "Gldani Shawarma", CityName: "Тбилиси"})
	if err != nil {
		t.Fatal(err)
	}
	if info.PlaceID != "ChIJ123" || info.Rating != (domain.Rating{Score: 46, Count: 128}) || info.PriceRange != "12–20 ₾" {
		t.Fatalf("поиск Google Places: %+v", info)
	}
	cached, err := client.Lookup(t.Context(), domain.Place{GooglePlaceID: "ChIJ123"})
	if err != nil {
		t.Fatal(err)
	}
	if cached.Rating != (domain.Rating{Score: 46, Count: 130}) || cached.PriceRange != "$" {
		t.Fatalf("детали по place_id: %+v", cached)
	}
}
