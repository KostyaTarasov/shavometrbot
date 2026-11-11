package catalog

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type fakeRepo struct {
	Repository
	places  []domain.Place
	dishes  []domain.Dish
	ratings []domain.Score
	city    domain.GeoCity
}

func (f *fakeRepo) AddPlace(_ context.Context, p domain.Place, _ int64, _ time.Time) (int64, error) {
	f.places = append(f.places, p)
	return int64(len(f.places)), nil
}

func (f *fakeRepo) AddDish(_ context.Context, d domain.Dish, _ int64, _ time.Time) (int64, error) {
	f.dishes = append(f.dishes, d)
	return int64(len(f.dishes)), nil
}

func (f *fakeRepo) PlaceCountry(context.Context, int64) (domain.Country, error) {
	return domain.Country{Code: "GE", Currency: "GEL", Digits: 2}, nil
}

func (f *fakeRepo) RatePlace(_ context.Context, _, _ int64, s domain.Score, _ time.Time) error {
	f.ratings = append(f.ratings, s)
	return nil
}

func (f *fakeRepo) UpsertCity(_ context.Context, gc domain.GeoCity, _ time.Time) (domain.City, error) {
	f.city = gc
	return domain.City{ID: 7, Name: gc.Name, CountryCode: gc.CountryCode}, nil
}

type fakeGeo struct{ err error }

func (g fakeGeo) Reverse(context.Context, domain.Point) (domain.GeoCity, error) {
	return domain.GeoCity{OSMType: "R", OSMID: 1, CountryCode: "GE", Name: "Тбилиси"}, g.err
}

func (g fakeGeo) Search(context.Context, string) (domain.Point, error) {
	return domain.Point{Lat: 41.7, Lon: 44.8}, g.err
}

func TestAddPlace(t *testing.T) {
	tests := []struct {
		name, place, address string
		want                 string
		ok                   bool
	}{
		{"обычное", "Шаурма у Ашота", "пр. Руставели, 1", "Шаурма у Ашота", true},
		{"лишние пробелы", "  Шаурма   у  Ашота ", "", "Шаурма у Ашота", true},
		{"пустое", "   ", "", "", false},
		{"длинное", strings.Repeat("ш", maxNameLen+1), "", "", false},
		{"длинный адрес", "Шаурма", strings.Repeat("а", maxAddressLen+1), "", false},
	}
	for _, tt := range tests {
		repo := &fakeRepo{}
		_, err := New(repo, fakeGeo{}).AddPlace(context.Background(), 1, 7, tt.place, tt.address, nil)
		if tt.ok != (err == nil) {
			t.Fatalf("%s: ошибка %v", tt.name, err)
		}
		if tt.ok && repo.places[0].Name != tt.want {
			t.Errorf("%s: название %q", tt.name, repo.places[0].Name)
		}
		if !tt.ok && (!errors.Is(err, domain.ErrValidation) || len(repo.places) != 0) {
			t.Errorf("%s: ожидалась ошибка валидации без сохранения: %v", tt.name, err)
		}
	}
}

func TestAddDishPrice(t *testing.T) {
	tests := []struct {
		price string
		want  *int64
		ok    bool
	}{
		{"12.5", ptr(1250), true},
		{"-", nil, true},
		{"", nil, true},
		{"дорого", nil, false},
	}
	for _, tt := range tests {
		repo := &fakeRepo{}
		_, err := New(repo, fakeGeo{}).AddDish(context.Background(), 1, 3, "Классика", tt.price)
		if tt.ok != (err == nil) {
			t.Fatalf("цена %q: ошибка %v", tt.price, err)
		}
		if !tt.ok {
			continue
		}
		got := repo.dishes[0].Price
		if (got == nil) != (tt.want == nil) || got != nil && (got.Minor != *tt.want || got.Currency != "GEL") {
			t.Errorf("цена %q: получено %+v", tt.price, got)
		}
	}
}

func TestRatePlaceRejectsOutOfScale(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo, fakeGeo{})
	for _, s := range []domain.Score{9, 51} {
		if err := svc.RatePlace(context.Background(), 1, 1, s); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("оценка %d: %v", s, err)
		}
	}
	if err := svc.RatePlace(context.Background(), 1, 1, 44); err != nil || len(repo.ratings) != 1 {
		t.Errorf("оценка 4.4 не сохранена: %v", err)
	}
}

func TestLocate(t *testing.T) {
	repo := &fakeRepo{}
	c, err := New(repo, fakeGeo{}).Locate(context.Background(), domain.Point{Lat: 41.7, Lon: 44.8})
	if err != nil || c.ID != 7 || repo.city.Name != "Тбилиси" {
		t.Fatalf("город %+v, %v", c, err)
	}
	if _, err := New(repo, fakeGeo{}).Locate(context.Background(), domain.Point{Lat: 91}); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("координаты вне диапазона: %v", err)
	}
	geoErr := errors.New("сервис недоступен")
	if _, err := New(repo, fakeGeo{err: geoErr}).Locate(context.Background(), domain.Point{}); !errors.Is(err, geoErr) || !errors.Is(err, domain.ErrGeoUnavailable) {
		t.Errorf("ошибка геокодера потеряна: %v", err)
	}
	if _, err := New(repo, fakeGeo{err: domain.ErrNotFound}).Locate(context.Background(), domain.Point{}); !errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrGeoUnavailable) {
		t.Errorf("«не найдено» стало недоступностью: %v", err)
	}
}

func ptr(v int64) *int64 { return &v }
