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
		id      int64
		source  string
		at      time.Time
		created bool
	}{
		{80001, "previous", previousStart, true},
		{80001, "ignored", today.Add(time.Minute), false},
		{80002, "tbilisi", weekStart, true},
		{80002, "ignored", today.Add(time.Minute), false},
		{80002, "ignored", today.Add(2 * time.Minute), false},
		{80003, "", today.Add(time.Minute), true},
		{80004, "", weekStart.Add(-time.Second), true},
		{80005, "", previousStart.Add(-time.Second), true},
		{80006, "", today.Add(3 * time.Minute), true},
	} {
		_, created, err := s.UpsertUser(ctx, domain.User{ID: visit.id}, domain.LangRU, visit.source, visit.at)
		if err != nil {
			t.Fatal(err)
		}
		if created != visit.created {
			t.Fatalf("пользователь %d (%v): created=%v, ожидалось %v", visit.id, visit.at, created, visit.created)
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
	twoRated, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Мало оценок"}, 80005, weekStart.Add(-time.Second))
	if err != nil {
		t.Fatal(err)
	}
	hiddenTrusted, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Скрытая"}, 80005, weekStart.Add(-time.Second))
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
	if err := s.RatePlace(ctx, place, 80002, 48, today, 20, today); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, place, 80003, 42, today, 20, today); err != nil {
		t.Fatal(err)
	}
	for _, uid := range []int64{80001, 80002} {
		if err := s.RatePlace(ctx, twoRated, uid, 41, previousStart, 20, weekStart.Add(-time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	for _, uid := range []int64{80001, 80002, 80003} {
		if err := s.RatePlace(ctx, hiddenTrusted, uid, 44, previousStart, 20, weekStart.Add(-time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.HidePlace(ctx, hiddenTrusted, today); err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dish, 80002, 50, today, 20, today); err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dish, 80004, 44, previousStart, 20, previousStart); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []struct {
		userID int64
		event  string
		detail string
		flag   bool
		at     time.Time
	}{
		{80001, domain.EventCardOpened, "place", false, weekStart.Add(-time.Second)},
		{80001, domain.EventCatalogSearch, "", true, weekStart.Add(-time.Second)},
		{80001, domain.EventRatingSaved, "widget", false, weekStart.Add(-time.Second)},
		{80001, domain.EventWidgetSent, "", false, weekStart.Add(-time.Second)},
		{80001, domain.EventWidgetSeen, "", false, weekStart.Add(-time.Second)},
		{80001, domain.EventWidgetFallback, "", false, weekStart.Add(-time.Second)},
		{80001, domain.EventDeepLinkOpened, "p", true, weekStart.Add(-time.Second)},
		{80001, domain.EventInlineChosen, "place", false, weekStart.Add(-time.Second)},
		{80001, domain.EventCardOpened, "place", false, weekStart},
		{80001, domain.EventCardOpened, "dish", false, today},
		{80002, domain.EventCardOpened, "place", false, today},
		{80003, domain.EventCardOpened, "place", false, today},
		{0, domain.EventCardOpened, "place", false, today},
		{80001, domain.EventRatingSaved, "widget", false, today},
		{80002, domain.EventRatingSaved, "widget", false, today},
		{80002, domain.EventRatingSaved, "button", false, today},
		{80002, domain.EventCatalogSearch, "", false, weekStart},
		{80002, domain.EventCatalogSearch, "", true, today},
		{80003, domain.EventCatalogSearch, "", true, today},
		{80001, domain.EventWidgetSent, "", false, weekStart},
		{80002, domain.EventWidgetSent, "", false, today},
		{80003, domain.EventWidgetSent, "", false, today},
		{80001, domain.EventWidgetSeen, "", false, weekStart},
		{80002, domain.EventWidgetSeen, "", false, today},
		{80003, domain.EventWidgetFallback, "", false, today},
		{80002, domain.EventDeepLinkOpened, "p", true, weekStart},
		{80003, domain.EventDeepLinkOpened, "q", true, today},
		{80001, domain.EventDeepLinkOpened, "c", false, today},
		{80002, domain.EventInlineChosen, "place", false, today},
		{0, domain.EventInlineChosen, "dish", false, today},
		{80006, domain.EventCardOpened, "place", false, today},
		{80006, domain.EventRatingSaved, "widget", false, today},
		{80006, domain.EventCatalogSearch, "", true, today},
		{80006, domain.EventDeepLinkOpened, "p", true, today},
		{80006, domain.EventInlineChosen, "place", false, today},
	} {
		if err := s.RecordEvent(ctx, ev.userID, ev.event, ev.detail, ev.flag, ev.at); err != nil {
			t.Fatal(err)
		}
	}
	beforeDelete, err := s.Stats(ctx, today, weekStart, previousStart)
	if err != nil {
		t.Fatal(err)
	}
	if beforeDelete.CardUsers7 != 4 || beforeDelete.CardRaters7 != 3 || beforeDelete.InlineChosen7 != 3 {
		t.Fatalf("события до удаления пользователя: %+v", beforeDelete)
	}
	if err := s.DeleteUser(ctx, 80006); err != nil {
		t.Fatal(err)
	}
	got, err := s.Stats(ctx, today, weekStart, previousStart)
	if err != nil {
		t.Fatal(err)
	}
	want := domain.UserStats{
		Total: baseline.Total + 5, New7: 2, PreviousNew7: 2,
		ActiveToday: 3, Active7: 3, PreviousActive7: 2,
		Retained7: 1,
		Places7:   1, Dishes7: 1, Ratings7: 4,
		RatersTotal:   baseline.RatersTotal + 4,
		TrustedPlaces: baseline.TrustedPlaces + 1,
		CardUsers7:    3, CardRaters7: 2,
		Searches7: 3, EmptySearches7: 2,
		RatingsWidget7: 2, RatingsButton7: 1,
		WidgetsSent7: 3, WidgetsSeen7: 2, WidgetsFallback7: 1,
		DeepLinks7: 3, DeepLinksNew7: 2,
		InlineChosen7: 2,
		Sources:       []domain.SourceCount{{Users: 1}, {Name: "tbilisi", Users: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("отчёт: %+v, ожидался %+v", got, want)
	}

	for _, report := range []struct {
		userID int64
		at     time.Time
	}{
		{80001, weekStart.Add(-time.Second)},
		{80002, weekStart},
	} {
		if _, err := s.ReportPlace(ctx, report.userID, place, domain.ReportWrongInfo, report.at.Add(-24*time.Hour), report.at); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteHistoryBefore(ctx, weekStart); err != nil {
		t.Fatal(err)
	}
	afterPurge, err := s.Stats(ctx, today, weekStart.AddDate(0, 0, -1), previousStart)
	if err != nil {
		t.Fatal(err)
	}
	if afterPurge.Searches7 != want.Searches7 || afterPurge.WidgetsSent7 != want.WidgetsSent7 || afterPurge.DeepLinks7 != want.DeepLinks7 {
		t.Fatalf("очистка должна удалить только события раньше границы: %+v", afterPurge)
	}
	if afterPurge.PreviousActive7 != 0 || afterPurge.Active7 != want.Active7 {
		t.Fatalf("очистка должна удалить только дни активности раньше границы: %+v", afterPurge)
	}
	var reporters []int64
	if err := s.pool.QueryRow(ctx, `SELECT coalesce(array_agg(user_id ORDER BY user_id), '{}') FROM reports WHERE target_kind = 'place' AND target_id = $1`, place).Scan(&reporters); err != nil || !reflect.DeepEqual(reporters, []int64{80002}) {
		t.Fatalf("очистка должна удалить только жалобы раньше границы: %v, %v", reporters, err)
	}
}
