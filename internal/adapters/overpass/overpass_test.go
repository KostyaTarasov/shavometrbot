package overpass

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestTbilisiParsesNodesAndWays(t *testing.T) {
	body := `{"elements":[` +
		`{"type":"node","id":101,"lat":41.7151,"lon":44.8271,"tags":{"amenity":"fast_food","name":"Gldani Shawarma","addr:street":"Rustaveli","addr:housenumber":"12"}},` +
		`{"type":"way","id":202,"center":{"lat":41.72,"lon":44.83},"tags":{"amenity":"fast_food","name:ru":"МакШаурма","name":"მაკშაურმა","name:en":"McShawarma","addr:street":"Пек ина"}},` +
		`{"type":"node","id":203,"lat":41.73,"lon":44.84,"tags":{"shop":"bakery","cuisine":"shawarma","name":"Пекарня"}},` +
		`{"type":"node","id":303,"lat":41.7,"lon":44.8,"tags":{}},` +
		`{"type":"node","id":304,"lat":41.7,"lon":44.8,"tags":{"disused:amenity":"fast_food","cuisine":"kebab","name":"ЧебурекМи"}},` +
		`{"type":"node","id":305,"lat":41.7,"lon":44.8,"tags":{"was:amenity":"bar","cuisine":"kebab","name":"Hookah"}},` +
		`{"type":"node","id":306,"lat":41.7,"lon":44.8,"tags":{"shop":"frozen_food","cuisine":"kebab;khinkali","name":"ბოკოლა"}},` +
		`{"type":"node","id":307,"lat":41.7,"lon":44.8,"tags":{"amenity":"fast_food","disused":"yes","cuisine":"shawarma","name":"Закрыто"}}` +
		`]}`
	client := New("https://overpass.example/api")
	client.http = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}
	places, err := client.Tbilisi(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 3 {
		t.Fatalf("ожидалось 3 заведения, получено %d: %+v", len(places), places)
	}
	if places[0].OSMType != "N" || places[0].OSMID != 101 || places[0].Address != "Rustaveli, 12" {
		t.Fatalf("первое заведение: %+v", places[0])
	}
	if places[1].OSMType != "W" || places[1].Name != "МакШаурма" || places[1].Point.Lat != 41.72 || !slices.Equal(places[1].Aliases, []string{"მაკშაურმა", "McShawarma"}) {
		t.Fatalf("второе заведение: %+v", places[1])
	}
	if places[2].OSMType != "N" || places[2].OSMID != 203 || !places[2].ShawarmaTagged {
		t.Fatalf("третье заведение: %+v", places[2])
	}
}

func TestHasShawarmaTag(t *testing.T) {
	for _, tc := range []struct {
		tags map[string]string
		want bool
	}{
		{map[string]string{"cuisine": "kebab;doner", "name": "Kebab House"}, false},
		{map[string]string{"cuisine": "kebab;shawarma"}, true},
		{map[string]string{"cuisine": "kebab;shawerma"}, true},
		{map[string]string{"name:ka": "გლდანის შაურმა"}, true},
		{map[string]string{"brand": "Шаверма №1"}, true},
	} {
		if got := hasShawarmaTag(tc.tags); got != tc.want {
			t.Errorf("признак шаурмы для %v: %v, ожидалось %v", tc.tags, got, tc.want)
		}
	}
}
