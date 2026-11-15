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
		`{"type":"node","id":101,"lat":41.7151,"lon":44.8271,"tags":{"name":"Gldani Shawarma","addr:street":"Rustaveli","addr:housenumber":"12"}},` +
		`{"type":"way","id":202,"center":{"lat":41.72,"lon":44.83},"tags":{"name:ru":"МакШаурма","name":"მაკშაურმა","name:en":"McShawarma","addr:street":"Пек ина"}},` +
		`{"type":"node","id":303,"lat":41.7,"lon":44.8,"tags":{}}` +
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
	if len(places) != 2 {
		t.Fatalf("ожидалось 2 заведения, получено %d: %+v", len(places), places)
	}
	if places[0].OSMType != "N" || places[0].OSMID != 101 || places[0].Address != "Rustaveli, 12" {
		t.Fatalf("первое заведение: %+v", places[0])
	}
	if places[1].OSMType != "W" || places[1].Name != "МакШаурма" || places[1].Point.Lat != 41.72 || !slices.Equal(places[1].Aliases, []string{"მაკშაურმა", "McShawarma"}) {
		t.Fatalf("второе заведение: %+v", places[1])
	}
}

func TestHasShawarmaTag(t *testing.T) {
	for _, tc := range []struct {
		tags map[string]string
		want bool
	}{
		{map[string]string{"cuisine": "kebab;doner", "name": "Kebab House"}, false},
		{map[string]string{"cuisine": "kebab;shawarma"}, true},
		{map[string]string{"name:ka": "გლდანის შაურმა"}, true},
		{map[string]string{"brand": "Шаверма №1"}, true},
	} {
		if got := hasShawarmaTag(tc.tags); got != tc.want {
			t.Errorf("признак шаурмы для %v: %v, ожидалось %v", tc.tags, got, tc.want)
		}
	}
}
