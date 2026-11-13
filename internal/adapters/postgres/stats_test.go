package postgres

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func TestUserStats(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := t.Context()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	today := time.Date(2030, 1, 14, 0, 0, 0, 0, time.FixedZone("Tbilisi", 4*60*60))
	weekStart := today.AddDate(0, 0, -6)
	previousStart := weekStart.AddDate(0, 0, -7)
	baseline, err := s.Stats(ctx, today, weekStart, previousStart)
	if err != nil {
		t.Fatal(err)
	}
	for _, visit := range []struct {
		id     int64
		source string
		at     time.Time
	}{
		{80001, "previous", previousStart},
		{80001, "ignored", today.Add(time.Minute)},
		{80002, "tbilisi", weekStart},
		{80002, "ignored", today.Add(time.Minute)},
		{80002, "ignored", today.Add(2 * time.Minute)},
		{80003, "", today.Add(time.Minute)},
		{80004, "", weekStart.Add(-time.Second)},
		{80005, "", previousStart.Add(-time.Second)},
	} {
		if _, err := s.UpsertUser(ctx, domain.User{ID: visit.id}, domain.LangRU, visit.source, visit.at); err != nil {
			t.Fatal(err)
		}
	}
	city, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 199999, CountryCode: "GE", Name: "Тбилиси"}, weekStart)
	if err != nil {
		t.Fatal(err)
	}
	place, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Шаурмичная"}, 80002, weekStart)
	if err != nil {
		t.Fatal(err)
	}
	dish, err := s.AddDish(ctx, domain.Dish{PlaceID: place, Name: "Классическая"}, 80002, weekStart)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, place, 80001, 40, weekStart, 20, weekStart); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, place, 80001, 45, today, 20, today); err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dish, 80002, 50, today, 20, today); err != nil {
		t.Fatal(err)
	}
	got, err := s.Stats(ctx, today, weekStart, previousStart)
	if err != nil {
		t.Fatal(err)
	}
	want := domain.UserStats{
		Total: baseline.Total + 5, New7: 2, PreviousNew7: 2,
		ActiveToday: 3, Active7: 3, PreviousActive7: 2,
		Places7: 1, Dishes7: 1, Ratings7: 2,
		Sources: []domain.SourceCount{{Users: 1}, {Name: "tbilisi", Users: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("отчёт: %+v, ожидался %+v", got, want)
	}
}
