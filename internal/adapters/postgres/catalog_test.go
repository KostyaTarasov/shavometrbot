package postgres

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func valuePtr[T any](v T) *T { return &v }

func TestParsePoolConfig(t *testing.T) {
	cfg, err := parsePoolConfig("postgres://user:pass@localhost:5432/shavometr")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxConns != defaultMaxConns {
		t.Fatalf("ожидался лимит пула %d, получено %d", defaultMaxConns, cfg.MaxConns)
	}
	custom, err := parsePoolConfig("postgres://user:pass@localhost:5432/shavometr?pool_max_conns=16")
	if err != nil {
		t.Fatal(err)
	}
	if custom.MaxConns != 16 {
		t.Fatalf("ожидался явный лимит пула 16, получено %d", custom.MaxConns)
	}
	if _, err := parsePoolConfig("://bad"); err == nil {
		t.Fatal("ожидалась ошибка на некорректном адресе")
	}
}

func TestCatalogQueries(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().Truncate(time.Microsecond)
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for _, id := range []int64{1, 2} {
		if _, created, err := s.UpsertUser(ctx, domain.User{ID: id, FirstName: "Автор"}, domain.LangRU, "", now); err != nil || !created {
			t.Fatalf("первое сохранение пользователя %d: created=%v, err=%v", id, created, err)
		}
	}
	if err := s.SetUserLang(ctx, 1, domain.LangKA); err != nil {
		t.Fatal(err)
	}
	if lang, created, err := s.UpsertUser(ctx, domain.User{ID: 1, FirstName: "Автор"}, domain.LangEN, "", now); err != nil || lang != domain.LangKA || created {
		t.Fatalf("ручной язык перезаписан или повторное сохранение помечено новым: %q, created=%v, %v", lang, created, err)
	}
	if err := s.SetWidgetState(ctx, 1, domain.WidgetUnsupported, &now, true); err != nil {
		t.Fatal(err)
	}
	if ws, checked, unseen, ver, err := s.WidgetState(ctx, 1); err != nil || ws != domain.WidgetUnsupported || checked == nil || !unseen || ver != "" {
		t.Fatalf("состояние виджета: %d, %v, unseen=%v, ver=%q, %v", ws, checked, unseen, ver, err)
	}
	if err := s.RecordMiniAppOpen(ctx, 1, "9.6", true, true); err != nil {
		t.Fatal(err)
	}
	if ws, checked, unseen, ver, err := s.WidgetState(ctx, 1); err != nil || ws != domain.WidgetUnknown || checked != nil || unseen || ver != "9.6" {
		t.Fatalf("состояние после открытия Mini App: %d, %v, unseen=%v, ver=%q, %v", ws, checked, unseen, ver, err)
	}
	if err := s.SetWidgetState(ctx, 1, domain.WidgetSupported, &now, false); err != nil {
		t.Fatal(err)
	}
	if ws, checked, unseen, ver, err := s.WidgetState(ctx, 1); err != nil || ws != domain.WidgetSupported || checked == nil || unseen || ver != "9.6" {
		t.Fatalf("состояние виджета: %d, %v, unseen=%v, ver=%q, %v", ws, checked, unseen, ver, err)
	}
	if err := s.SetWidgetMode(ctx, 1, domain.WidgetModeOff); err != nil {
		t.Fatal(err)
	}
	if mode, err := s.WidgetMode(ctx, 1); err != nil || mode != domain.WidgetModeOff {
		t.Fatalf("режим виджетов: %d, %v", mode, err)
	}
	if mode, err := s.GlobalWidgetMode(ctx); err != nil || mode != domain.WidgetModeOff {
		t.Fatalf("глобальный режим по умолчанию: %d, %v", mode, err)
	}
	if err := s.SetGlobalWidgetMode(ctx, domain.WidgetModeAuto); err != nil {
		t.Fatal(err)
	}
	if mode, err := s.GlobalWidgetMode(ctx); err != nil || mode != domain.WidgetModeAuto {
		t.Fatalf("глобальный режим виджетов: %d, %v", mode, err)
	}
	if _, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 9, CountryCode: "XX", Name: "Нигде"}, now); !errors.Is(err, domain.ErrUnsupportedCountry) {
		t.Fatalf("неизвестная страна: %v", err)
	}
	city, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 2555133, CountryCode: "RU", Name: "Москва", Aliases: []string{"Moscow"}}, now)
	if err != nil {
		t.Fatal(err)
	}
	noPoint, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Без точки", Address: "Тверская, 1"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if loaded, err := s.City(ctx, city.ID); err != nil || loaded.HasMapPlaces {
		t.Fatalf("город с адресом без координат: %+v, %v", loaded, err)
	}
	near, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Рядом", Point: &domain.Point{Lat: 55.751, Lon: 37.618}}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	far, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Далеко", Point: &domain.Point{Lat: 55.9, Lon: 37.9}}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if loaded, err := s.City(ctx, city.ID); err != nil || !loaded.HasMapPlaces {
		t.Fatalf("город с координатами: %+v, %v", loaded, err)
	}
	for user, score := range map[int64]domain.Score{1: 44, 2: 41} {
		if err := s.RatePlace(ctx, near, user, score, since, 20, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RatePlace(ctx, near, 1, 45, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if pioneer, pBadges, err := s.PlacePioneer(ctx, near); err != nil || pioneer != "" || len(pBadges) != 0 {
		t.Fatalf("первооткрыватель без согласия не должен показываться: %q, %v, %v", pioneer, pBadges, err)
	}
	if enabled, err := s.TogglePublicName(ctx, 1); err != nil || !enabled {
		t.Fatalf("включение имени первооткрывателя: %v, %v", enabled, err)
	}
	if pioneer, pBadges, err := s.PlacePioneer(ctx, near); err != nil || pioneer != "Автор" || !slices.Contains(pBadges, domain.BadgePioneer) || !slices.Contains(pBadges, domain.BadgeMapper) {
		t.Fatalf("первооткрыватель с согласием и бейджами: %q, %v, %v", pioneer, pBadges, err)
	}
	if err := s.RatePlace(ctx, 999, 1, 45, since, 20, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("оценка несуществующего: %v", err)
	}

	prior := domain.RankPrior{Weight: 3, Score: 40}
	places, err := s.Nearby(ctx, domain.Point{Lat: 55.75, Lon: 37.62}, 3000, prior, 20)
	if err != nil || len(places) != 1 || places[0].ID != near || places[0].Rating != (domain.Rating{Score: 43, Count: 2}) || places[0].LastRatedAt == nil || places[0].Distance <= 0 {
		t.Fatalf("рядом: %+v, %v", places, err)
	}
	top, err := s.TopPlaces(ctx, city.ID, prior, 20)
	if err != nil || len(top) != 3 || top[0].ID != near || top[1].Rating.Count != 0 {
		t.Fatalf("топ: %+v, %v", top, err)
	}
	mapPlaces, err := s.CityMapPlaces(ctx, city.ID, prior)
	if err != nil || len(mapPlaces) != 3 || mapPlaces[0].ID != near || mapPlaces[1].ID != far || mapPlaces[2].ID != noPoint || mapPlaces[2].Point != nil {
		t.Fatalf("карта города: %+v, %v", mapPlaces, err)
	}

	price := domain.Money{Minor: 29050, Currency: "RUB", Digits: 2}
	dish, err := s.AddDish(ctx, domain.Dish{PlaceID: near, Name: "Классика", Price: &price}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDish(ctx, domain.Dish{PlaceID: near, Name: "классика"}, 1, now); !errors.Is(err, domain.ErrValidation) || !errors.Is(err, domain.ErrDuplicateDish) {
		t.Fatalf("дубль блюда: %v", err)
	}
	if found, err := s.FindDishByName(ctx, near, "классика"); err != nil || found == nil || found.ID != dish {
		t.Fatalf("поиск блюда по имени: %+v, %v", found, err)
	}
	if missing, err := s.FindDishByName(ctx, near, "сырная"); err != nil || missing != nil {
		t.Fatalf("несуществующее блюдо по имени: %+v, %v", missing, err)
	}
	if err := s.RateDish(ctx, dish, 2, 50, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if sc, err := s.UserPlaceScore(ctx, near, 1); err != nil || sc != 45 {
		t.Fatalf("UserPlaceScore: %d, %v", sc, err)
	}
	if scores, err := s.UserPlaceScores(ctx, 1); err != nil || len(scores) != 1 || scores[near] != 45 {
		t.Fatalf("UserPlaceScores: %v, %v", scores, err)
	}
	if scores, err := s.UserPlaceScores(ctx, 999); err != nil || len(scores) != 0 {
		t.Fatalf("UserPlaceScores без оценок: %v, %v", scores, err)
	}
	if sc, err := s.UserDishScore(ctx, dish, 2); err != nil || sc != 50 {
		t.Fatalf("UserDishScore: %d, %v", sc, err)
	}
	if dishScores, err := s.UserPlaceDishScores(ctx, 2, near); err != nil || len(dishScores) != 1 || dishScores[dish] != 50 {
		t.Fatalf("UserPlaceDishScores: %v, %v", dishScores, err)
	}
	if sc, err := s.UserPlaceScore(ctx, near, 999); err != nil || sc != 0 {
		t.Fatalf("UserPlaceScore без оценки: %d, %v", sc, err)
	}
	daySince := now.Add(-24 * time.Hour)
	photoEditorBefore, err := s.DailyContributions(ctx, 2, daySince)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		review, photo string
		clearPhoto    bool
		newPhoto      bool
	}{
		{"Лучшая в центре", "photo_1", false, true},
		{"", "photo_1", false, false},
		{"Правка текста", "", false, false},
		{"", "photo_2", false, true},
		{"Лучшая в центре", "photo_1", false, true},
		{"", "", true, false},
	} {
		if newPhoto, err := s.SaveDishReview(ctx, dish, 2, step.review, step.photo, step.clearPhoto, now); err != nil || newPhoto != step.newPhoto {
			t.Fatalf("отзыв %q с фото %q (clear=%v): newPhoto=%v, ожидалось %v, %v", step.review, step.photo, step.clearPhoto, newPhoto, step.newPhoto, err)
		}
	}
	if count, err := s.DailyContributions(ctx, 2, daySince); err != nil || count != photoEditorBefore+3 {
		t.Fatalf("каждое новое фото должно учитываться в суточном лимите: было %d, стало %d, %v", photoEditorBefore, count, err)
	}
	revs, err := s.DishReviews(ctx, dish, 3)
	if err != nil || len(revs) != 1 || revs[0].Author != "" || len(revs[0].Badges) != 0 || revs[0].Text != "Лучшая в центре" || revs[0].PhotoFileID != "" {
		t.Fatalf("отзывы блюда (автор и бейджи без согласия должны быть скрыты, фото очищено): %+v, %v", revs, err)
	}
	if _, err := s.SavePlaceReview(ctx, near, 1, "Сочная", "", false, now); err != nil {
		t.Fatal(err)
	}
	if pRevs, err := s.PlaceReviews(ctx, near, 3); err != nil || len(pRevs) != 1 || pRevs[0].Author != "Автор" || len(pRevs[0].Badges) == 0 {
		t.Fatalf("отзыв заведения автора с согласием и бейджами: %+v, %v", pRevs, err)
	}
	if err := s.HideDishReview(ctx, dish, 2, now); err != nil {
		t.Fatal(err)
	}
	if revs, err := s.DishReviews(ctx, dish, 3); err != nil || len(revs) != 0 {
		t.Fatalf("отзыв блюда не скрыт: %+v, %v", revs, err)
	}
	if _, err := s.SaveDishReview(ctx, dish, 2, "Новый текст", "", false, now); err != nil {
		t.Fatal(err)
	}
	if fresh, err := s.SaveDishReview(ctx, dish, 2, "", "photo_after_hide", false, now); err != nil || !fresh {
		t.Fatalf("фото после скрытия модератором должно уведомлять: fresh=%v, %v", fresh, err)
	}
	if err := s.HideDishReview(ctx, dish, 2, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveDishReview(ctx, dish, 2, "Новый текст", "", false, now); err != nil {
		t.Fatal(err)
	}
	if revs, err := s.DishReviews(ctx, dish, 3); err != nil || len(revs) != 1 || revs[0].Text != "Новый текст" || revs[0].PhotoFileID != "" {
		t.Fatalf("скрытое фото вернулось с новым отзывом: %+v, %v", revs, err)
	}
	if err := s.DeleteDishRating(ctx, dish, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("удаление чужой оценки блюда: %v", err)
	}
	if sc, err := s.UserDishScore(ctx, dish, 2); err != nil || sc != 50 {
		t.Fatalf("чужая оценка блюда не должна пропасть: %d, %v", sc, err)
	}
	if err := s.DeleteDishRating(ctx, dish, 2); err != nil {
		t.Fatal(err)
	}
	if sc, err := s.UserDishScore(ctx, dish, 2); err != nil || sc != 0 {
		t.Fatalf("оценка блюда не удалена: %d, %v", sc, err)
	}
	if err := s.DeleteDishRating(ctx, dish, 2); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("повторное удаление оценки: %v", err)
	}
	if err := s.RateDish(ctx, dish, 2, 50, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.DeletePlaceRating(ctx, near, 1); err != nil {
		t.Fatal(err)
	}
	if sc, err := s.UserPlaceScore(ctx, near, 1); err != nil || sc != 0 {
		t.Fatalf("оценка заведения не удалена: %d, %v", sc, err)
	}
	if pRevs, err := s.PlaceReviews(ctx, near, 3); err != nil || len(pRevs) != 0 {
		t.Fatalf("отзыв не удалён вместе с оценкой: %+v, %v", pRevs, err)
	}
	if err := s.RatePlace(ctx, near, 1, 45, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SavePlaceReview(ctx, near, 1, "Сочная", "", false, now); err != nil {
		t.Fatal(err)
	}
	d, err := s.Dish(ctx, dish)
	if err != nil || d.Price == nil || d.Price.String() != "290.50 ₽" || d.PriceUpdatedAt == nil || !d.PriceUpdatedAt.Equal(now) || d.Rating.Score != 50 || d.LastRatedAt == nil || d.PlaceName != "Рядом" {
		t.Fatalf("блюдо: %+v, %v", d, err)
	}
	newPrice := domain.Money{Minor: 31000, Currency: "RUB", Digits: 2}
	later := now.Add(2 * time.Hour)
	priceEditorBefore, err := s.DailyContributions(ctx, 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDishPrice(ctx, dish, newPrice, 2, later); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DailyContributions(ctx, 2, now); err != nil || count != priceEditorBefore+1 {
		t.Fatalf("смена цены должна учитываться в суточном лимите: было %d, стало %d, %v", priceEditorBefore, count, err)
	}
	if count, err := s.DailyContributions(ctx, 1, now.Add(-time.Hour)); err != nil || count < 1 {
		t.Fatalf("цена при добавлении блюда не должна считаться второй раз: %d, %v", count, err)
	}
	d, err = s.Dish(ctx, dish)
	if err != nil || d.Price == nil || d.Price.String() != "310 ₽" || d.PriceUpdatedAt == nil || !d.PriceUpdatedAt.Equal(later) {
		t.Fatalf("обновление цены блюда: %+v, %v", d, err)
	}
	if err := s.UpdateDishPrice(ctx, dish, domain.Money{Minor: 32000, Currency: "RUB", Digits: 2}, 2, later.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateDishPrice(ctx, dish, newPrice, 1, later.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DailyContributions(ctx, 2, now); err != nil || count != priceEditorBefore+2 {
		t.Fatalf("обе смены цены должны остаться в счётчике автора после правки другим пользователем: было %d, стало %d, %v", priceEditorBefore, count, err)
	}
	if count, err := s.DailyContributions(ctx, 2, later.Add(time.Minute)); err != nil || count != 1 {
		t.Fatalf("в счётчик должна попасть только смена цены на границе окна: %d, %v", count, err)
	}
	nPlaces, nTotal, err := s.NearbyPlacesPage(ctx, domain.Point{Lat: 55.75, Lon: 37.62}, true, false, 3000, prior, 0, 5)
	if err != nil || nTotal != 1 || len(nPlaces) != 1 || nPlaces[0].ID != near {
		t.Fatalf("страница заведений рядом: %+v, total=%d, %v", nPlaces, nTotal, err)
	}
	nDishes, ndTotal, err := s.NearbyDishesPage(ctx, domain.Point{Lat: 55.75, Lon: 37.62}, false, 3000, prior, 0, 5)
	if err != nil || ndTotal != 1 || len(nDishes) != 1 || nDishes[0].ID != dish || nDishes[0].Distance <= 0 {
		t.Fatalf("страница блюд рядом: %+v, total=%d, %v", nDishes, ndTotal, err)
	}
	cPlaces, cpTotal, err := s.CityPlacesPage(ctx, city.ID, true, false, prior, 0, 2)
	if err != nil || cpTotal != 3 || len(cPlaces) != 2 || cPlaces[0].ID != near {
		t.Fatalf("страница заведений города: %+v, total=%d, %v", cPlaces, cpTotal, err)
	}
	cDishes, cdTotal, err := s.CityDishesPage(ctx, city.ID, false, prior, 0, 5)
	if err != nil || cdTotal != 1 || len(cDishes) != 1 || cDishes[0].ID != dish {
		t.Fatalf("страница блюд города: %+v, total=%d, %v", cDishes, cdTotal, err)
	}
	c, err := s.PlaceCountry(ctx, near)
	if err != nil || c.Currency != "RUB" || c.Digits != 2 {
		t.Fatalf("страна заведения: %+v, %v", c, err)
	}
	for _, place := range []int64{near, far} {
		if err := s.SetRatingReminder(ctx, 1, place, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetRatingReminder(ctx, 2, far, now); err != nil {
		t.Fatal(err)
	}
	if err := s.CancelRatingReminder(ctx, 2, far); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRatingReminder(ctx, 1, 999, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("напоминание для несуществующего заведения: %v", err)
	}
	if due, err := s.TakeDueRatingReminders(ctx, now, 10); err != nil || len(due) != 0 {
		t.Fatalf("напоминания до срока и отменённые не должны выдаваться: %+v, %v", due, err)
	}
	due, err := s.TakeDueRatingReminders(ctx, now.Add(2*time.Hour), 10)
	if err != nil || len(due) != 1 || due[0] != (domain.RatingReminder{UserID: 1, Lang: domain.LangKA, PlaceID: far, PlaceName: "Далеко"}) {
		t.Fatalf("ожидалось одно напоминание для места без своей оценки: %+v, %v", due, err)
	}
	if due, err := s.TakeDueRatingReminders(ctx, now.Add(2*time.Hour), 10); err != nil || len(due) != 0 {
		t.Fatalf("напоминание выдано повторно: %+v, %v", due, err)
	}
	if err := s.SetRatingReminder(ctx, 1, far, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, far, 1, 46, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.DeletePlaceRating(ctx, far, 1); err != nil {
		t.Fatal(err)
	}
	if due, err := s.TakeDueRatingReminders(ctx, now.Add(2*time.Hour), 10); err != nil || len(due) != 0 {
		t.Fatalf("напоминание не должно возвращаться после удаления оценки: %+v, %v", due, err)
	}
	cities, citiesTotal, err := s.CitiesPage(ctx, "", 0, 20)
	if err != nil || len(cities) != 1 || citiesTotal != 1 || cities[0].Places != 3 {
		t.Fatalf("города: %+v, %v", cities, err)
	}
	if _, err := s.Place(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("несуществующее заведение: %v", err)
	}

	dupPlace, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Рядом дубль"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, dupPlace, 1, 10, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.ToggleSavedPlace(ctx, 2, dupPlace, now); err != nil || !saved {
		t.Fatalf("сохранение заведения: %v, %v", saved, err)
	}
	if _, _, err := s.UpsertUser(ctx, domain.User{ID: 4, FirstName: "Закладка"}, domain.LangRU, "", now); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.ToggleSavedPlace(ctx, 4, dupPlace, now); err != nil || !saved {
		t.Fatalf("закладка перед оценкой: %v, %v", saved, err)
	}
	if err := s.RatePlace(ctx, dupPlace, 4, 40, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if saved, err := s.IsPlaceSaved(ctx, 4, dupPlace); err != nil || !saved {
		t.Fatalf("оценка не должна снимать закладку: %v, %v", saved, err)
	}
	if _, _, err := s.UpsertUser(ctx, domain.User{ID: 3, FirstName: "Гость"}, domain.LangEN, "", now); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRatingReminder(ctx, 3, dupPlace, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	dupDishSame, err := s.AddDish(ctx, domain.Dish{PlaceID: dupPlace, Name: "классика"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dupDishSame, 1, 40, since, 20, now); err != nil {
		t.Fatal(err)
	}
	dupDishNew, err := s.AddDish(ctx, domain.Dish{PlaceID: dupPlace, Name: "Острая"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.MergePlace(ctx, near, dupPlace, now); err != nil {
		t.Fatal(err)
	}
	if dueMerged, err := s.TakeDueRatingReminders(ctx, now.Add(2*time.Hour), 10); err != nil || len(dueMerged) != 1 || dueMerged[0] != (domain.RatingReminder{UserID: 3, Lang: domain.LangEN, PlaceID: near, PlaceName: "Рядом"}) {
		t.Fatalf("напоминание не перенесено при объединении: %+v, %v", dueMerged, err)
	}
	if isSaved, err := s.IsPlaceSaved(ctx, 2, near); err != nil || !isSaved {
		t.Fatalf("закладка не перенесена при объединении: %v, %v", isSaved, err)
	}
	if savedList, err := s.SavedPlaces(ctx, 2, 10); err != nil || len(savedList) != 1 || savedList[0].ID != near {
		t.Fatalf("список сохранённых: %+v, %v", savedList, err)
	}
	if ur, err := s.UserRatings(ctx, 2, 10); err != nil || len(ur) != 2 {
		t.Fatalf("оценки пользователя: %+v, %v", ur, err)
	}
	if prof, err := s.AuthorProfile(ctx, 1); err != nil || !prof.PublicName || prof.PioneeredCount < 1 || prof.PlacesAdded < 3 || prof.TextReviewsCount < 1 || prof.DishRatingsCount < 1 || prof.CitiesRatedCount < 1 || !slices.Contains(prof.Badges(), domain.BadgeMapper) {
		t.Fatalf("профиль автора и счётчики бейджей: %+v, %v", prof, err)
	}
	if redirected, err := s.Place(ctx, dupPlace); err != nil || redirected.ID != near {
		t.Fatalf("ожидался переход с дубля на целевое заведение %d: %+v, %v", near, redirected, err)
	}
	mergedDishes, err := s.Dishes(ctx, near, prior)
	if err != nil || len(mergedDishes) != 2 || mergedDishes[0].Rating != (domain.Rating{Score: 45, Count: 2}) {
		t.Fatalf("блюда после объединения: %+v, %v", mergedDishes, err)
	}
	newDishID, err := s.AddDish(ctx, domain.Dish{PlaceID: dupPlace, Name: "С сыром", Price: &price}, 1, now)
	if err != nil {
		t.Fatalf("сохранение блюда после объединения: %v", err)
	}
	if newDish, err := s.Dish(ctx, newDishID); err != nil || newDish.PlaceID != near || newDish.Price == nil || *newDish.Price != price {
		t.Fatalf("блюдо должно появиться в основном заведении с введённой ценой: %+v, %v", newDish, err)
	}
	if err := s.DeleteDish(ctx, newDishID, 2); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("удаление чужого блюда: %v", err)
	}
	if _, err := s.Dish(ctx, newDishID); err != nil {
		t.Fatalf("чужое блюдо не должно скрываться: %v", err)
	}
	if err := s.DeleteDish(ctx, newDishID, 1); err != nil {
		t.Fatalf("удаление своего блюда: %v", err)
	}
	if _, err := s.Dish(ctx, newDishID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("удалённое блюдо доступно: %v", err)
	}
	if left, err := s.Dishes(ctx, near, prior); err != nil || slices.ContainsFunc(left, func(d domain.Dish) bool { return d.ID == newDishID }) {
		t.Fatalf("удалённое блюдо осталось в списке: %+v, %v", left, err)
	}
	if err := s.HideDish(ctx, dupDishNew, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Dish(ctx, dupDishNew); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("скрытое блюдо доступно: %v", err)
	}
	if err := s.HidePlace(ctx, near, now); err != nil {
		t.Fatal(err)
	}
	if mapPlaces, err := s.CityMapPlaces(ctx, city.ID, prior); err != nil ||
		slices.ContainsFunc(mapPlaces, func(place domain.Place) bool { return place.ID == near }) ||
		!slices.ContainsFunc(mapPlaces, func(place domain.Place) bool { return place.ID == noPoint && place.Point == nil }) ||
		mapPlaces[0].Point == nil {
		t.Fatalf("карта должна скрывать удалённые заведения и оставлять места без координат в конце: %+v, %v", mapPlaces, err)
	}
	if _, err := s.Place(ctx, near); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("скрытое заведение доступно: %v", err)
	}
	if _, err := s.Place(ctx, dupPlace); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("дубль скрытого целевого заведения доступен: %v", err)
	}
	if _, err := s.AddDish(ctx, domain.Dish{PlaceID: dupPlace, Name: "Без цены"}, 1, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("сохранение блюда в скрытом заведении: %v", err)
	}

	if count, err := s.DailyRatings(ctx, 2, now.Add(-time.Hour)); err != nil || count != 3 {
		t.Fatalf("число оценок за день: %d, %v", count, err)
	}
	if _, _, err := s.UpsertUser(ctx, domain.User{ID: 3, FirstName: "Нино"}, domain.LangRU, "", now); err != nil {
		t.Fatal(err)
	}
	contributionsBefore, err := s.DailyContributions(ctx, 1, now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	closingPlace, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Под закрытие", Address: "Тверская, 5"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	closingDish, err := s.AddDish(ctx, domain.Dish{PlaceID: closingPlace, Name: "Донер"}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if fresh, err := s.ReportDish(ctx, 1, closingDish, domain.ReportWrongInfo, daySince, now); err != nil || !fresh {
		t.Fatalf("жалоба на блюдо: fresh=%v, %v", fresh, err)
	}
	if fresh, err := s.ReportDish(ctx, 1, closingDish, domain.ReportDuplicate, daySince, now.Add(time.Minute)); err != nil || fresh {
		t.Fatalf("повторная жалоба на блюдо в течение суток не должна считаться новой: fresh=%v, %v", fresh, err)
	}
	for _, id := range []int64{1, 2, 3} {
		if fresh, err := s.ReportPlace(ctx, id, closingPlace, domain.ReportClosed, daySince, now); err != nil || !fresh {
			t.Fatalf("жалоба на заведение от %d: fresh=%v, %v", id, fresh, err)
		}
	}
	if fresh, err := s.ReportPlace(ctx, 3, closingPlace, domain.ReportDuplicate, daySince, now); err != nil || fresh {
		t.Fatalf("повторная жалоба на заведение в течение суток не должна считаться новой: fresh=%v, %v", fresh, err)
	}
	if _, err := s.ReportPlace(ctx, 3, 999, domain.ReportClosed, daySince, now); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("жалоба на несуществующее заведение: %v", err)
	}
	if _, err := s.Place(ctx, closingPlace); err != nil {
		t.Fatalf("жалобы не должны скрывать заведение без модератора: %v", err)
	}
	if count, err := s.DailyContributions(ctx, 1, now.Add(-time.Hour)); err != nil || count != contributionsBefore+4 {
		t.Fatalf("заведение, блюдо и две жалобы должны дать +4 к суточному счётчику: было %d, стало %d, %v", contributionsBefore, count, err)
	}
	if count, err := s.DailyContributions(ctx, 3, now.Add(-time.Hour)); err != nil || count != 1 {
		t.Fatalf("у пользователя 3 одна жалоба за сутки: %d, %v", count, err)
	}
	if count, err := s.DailyContributions(ctx, 3, now.Add(time.Hour)); err != nil || count != 0 {
		t.Fatalf("жалоба вне окна не считается: %d, %v", count, err)
	}
	nextDay := now.Add(25 * time.Hour)
	if fresh, err := s.ReportPlace(ctx, 2, closingPlace, domain.ReportDuplicate, nextDay.Add(-24*time.Hour), nextDay); err != nil || !fresh {
		t.Fatalf("жалоба старше суток при повторе должна снова считаться новой: fresh=%v, %v", fresh, err)
	}
	if err := s.UnhidePlace(ctx, dupPlace); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("объединённый дубль не должен восстанавливаться UnhidePlace: %v", err)
	}
	if err := s.HidePlace(ctx, closingPlace, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDialog(ctx, 1, domain.Dialog{Step: domain.StepDishPrice, TargetID: 3, DishName: "Сырная"}, now); err != nil {
		t.Fatal(err)
	}
	if dlg, err := s.Dialog(ctx, 1); err != nil || dlg.Step != domain.StepDishPrice || dlg.DishName != "Сырная" {
		t.Fatalf("диалог: %+v, %v", dlg, err)
	}
	item := domain.OSMPlace{
		OSMType: "N", OSMID: 777, Name: "OSM Шаурма", Address: "Арбат, 1", Point: domain.Point{Lat: 55.75, Lon: 37.6},
		Aliases: []string{"Wrap Spot", "Wrap Spot Arbat"},
	}
	ok, err := s.UpsertOSMPlace(ctx, city.ID, item, now)
	if err != nil || !ok {
		t.Fatalf("импорт OSM: %v, %v", ok, err)
	}
	lastCity, err := s.PreferredCityID(ctx, 1)
	if err != nil || lastCity != city.ID {
		t.Fatalf("последний город: %d, %v", lastCity, err)
	}
	foundPlaces, err := s.SearchPlaces(ctx, "OSM", lastCity, prior, 10)
	if err != nil || len(foundPlaces) != 1 || foundPlaces[0].Name != "OSM Шаурма" {
		t.Fatalf("поиск заведений: %+v, %v", foundPlaces, err)
	}
	osm := foundPlaces[0]
	if !osm.NeedsShawarmaConfirmation() {
		t.Fatalf("сомнительное заведение должно быть в поиске с пометкой: %+v", osm)
	}
	osmNearby, _, err := s.NearbyPlacesPage(ctx, item.Point, false, false, 500, prior, 0, 10)
	if err != nil || !slices.ContainsFunc(osmNearby, func(p domain.Place) bool {
		return p.ID == osm.ID && p.NeedsShawarmaConfirmation()
	}) {
		t.Fatalf("сомнительное заведение должно быть в списке рядом: %+v, %v", osmNearby, err)
	}
	osmCity, _, err := s.CityPlacesPage(ctx, city.ID, false, false, prior, 0, 20)
	if err != nil || !slices.ContainsFunc(osmCity, func(p domain.Place) bool {
		return p.ID == osm.ID && p.NeedsShawarmaConfirmation()
	}) {
		t.Fatalf("сомнительное заведение должно быть в списке города: %+v, %v", osmCity, err)
	}
	confirmedNearby, _, err := s.NearbyPlacesPage(ctx, item.Point, false, true, 500, prior, 0, 10)
	if err != nil || slices.ContainsFunc(confirmedNearby, func(p domain.Place) bool { return p.ID == osm.ID }) {
		t.Fatalf("фильтр должен скрыть сомнительное заведение рядом: %+v, %v", confirmedNearby, err)
	}
	confirmedCity, confirmedTotal, err := s.CityPlacesPage(ctx, city.ID, false, true, prior, 0, 20)
	if err != nil || slices.ContainsFunc(confirmedCity, func(p domain.Place) bool { return p.ID == osm.ID }) || confirmedTotal != len(confirmedCity) {
		t.Fatalf("фильтр должен скрыть сомнительное заведение города и пересчитать итог: %+v, %d, %v", confirmedCity, confirmedTotal, err)
	}
	if err := s.RatePlace(ctx, osm.ID, 1, 40, now.Add(-24*time.Hour), 100, now); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, osm.ID, 1, 45, now.Add(-24*time.Hour), 100, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Place(ctx, osm.ID); err != nil || p.NeedsShawarmaConfirmation() || p.FirstRatedAt == nil || !p.FirstRatedAt.Equal(now) {
		t.Fatalf("после правки должна сохраниться дата первой оценки: %+v, %v", p, err)
	}
	ratedNearby, _, err := s.NearbyPlacesPage(ctx, item.Point, false, true, 500, prior, 0, 10)
	if err != nil || !slices.ContainsFunc(ratedNearby, func(p domain.Place) bool { return p.ID == osm.ID }) {
		t.Fatalf("фильтр не должен скрывать оценённое заведение: %+v, %v", ratedNearby, err)
	}
	if err := s.DeletePlaceRating(ctx, osm.ID, 1); err != nil {
		t.Fatal(err)
	}
	if p, err := s.Place(ctx, osm.ID); err != nil || !p.NeedsShawarmaConfirmation() {
		t.Fatalf("после удаления единственной оценки пометка должна вернуться: %+v, %v", p, err)
	}
	for _, query := range []string{city.Name, "MOSCOW"} {
		byCityPlaces, err := s.SearchPlaces(ctx, query, 0, prior, 10)
		if err != nil || len(byCityPlaces) == 0 {
			t.Fatalf("поиск заведений по названию города %q: %+v, %v", query, byCityPlaces, err)
		}
	}
	byCityAlias, _, err := s.CitiesPage(ctx, "moscow", 0, 10)
	if err != nil || len(byCityAlias) != 1 || byCityAlias[0].ID != city.ID || byCityAlias[0].Name != city.Name {
		t.Fatalf("поиск города по варианту названия: %+v, %v", byCityAlias, err)
	}
	byPlaceAlias, err := s.SearchPlaces(ctx, "wrap spot", 0, prior, 10)
	if err != nil || len(byPlaceAlias) != 1 || byPlaceAlias[0].ID != foundPlaces[0].ID {
		t.Fatalf("поиск заведения по варианту названия: %+v, %v", byPlaceAlias, err)
	}
	item.Aliases = []string{"Bosphorus Grill"}
	item.ShawarmaTagged = true
	if ok, err := s.UpsertOSMPlace(ctx, city.ID, item, now); err != nil || !ok {
		t.Fatalf("повторный импорт OSM: %v, %v", ok, err)
	}
	updatedAlias, err := s.SearchPlaces(ctx, item.Aliases[0], 0, prior, 10)
	if err != nil || len(updatedAlias) != 1 || updatedAlias[0].ID != osm.ID || updatedAlias[0].NeedsShawarmaConfirmation() || len(updatedAlias[0].Aliases) != 1 || updatedAlias[0].Aliases[0] != item.Aliases[0] {
		t.Fatalf("поиск по обновлённому названию: %+v, %v", updatedAlias, err)
	}
	if outdated, err := s.SearchPlaces(ctx, "wrap spot", 0, prior, 10); err != nil || len(outdated) != 0 {
		t.Fatalf("устаревший вариант названия остался в поиске: %+v, %v", outdated, err)
	}
	topRated, err := s.TopRatedPlaces(ctx, lastCity, prior, 10)
	if err != nil || len(topRated) == 0 {
		t.Fatalf("топ заведений для инлайн-режима: %+v, %v", topRated, err)
	}
	if hiddenFound, err := s.SearchPlaces(ctx, "Рядом", lastCity, prior, 10); err != nil || len(hiddenFound) != 0 {
		t.Fatalf("скрытое заведение в поиске: %+v, %v", hiddenFound, err)
	}
	ptNearOSM := domain.Point{Lat: 55.7502, Lon: 37.6002}
	sim, err := s.SimilarPlaces(ctx, city.ID, "Новая точка", &ptNearOSM, 150, 5)
	if err != nil || len(sim) == 0 || sim[0].Name != "OSM Шаурма" {
		t.Fatalf("поиск дублей рядом: %+v, %v", sim, err)
	}
	const pioneer = 1 << domain.BadgePioneer
	const photo = 1 << domain.BadgePhoto
	if got, err := s.ClaimBadgeNotifications(ctx, 2, pioneer); err != nil || got != pioneer {
		t.Fatalf("первое уведомление: %d, %v", got, err)
	}
	if got, err := s.ClaimBadgeNotifications(ctx, 2, pioneer|photo); err != nil || got != photo {
		t.Fatalf("только новый бейдж: %d, %v", got, err)
	}
	if got, err := s.ClaimBadgeNotifications(ctx, 2, pioneer|photo); err != nil || got != 0 {
		t.Fatalf("уведомление не должно повторяться: %d, %v", got, err)
	}
	if err := s.DeleteUser(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DailyRatings(ctx, 2, now.Add(-time.Hour)); err != nil || count != 0 {
		t.Fatalf("оценки удалённого пользователя остались: %d, %v", count, err)
	}

	tbilisi, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 1996871, CountryCode: "GE", Name: "Тбилиси"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPreferredCity(ctx, 1, tbilisi.ID); err != nil {
		t.Fatal(err)
	}
	if preferred, err := s.PreferredCityID(ctx, 1); err != nil || preferred != tbilisi.ID {
		t.Fatalf("город по умолчанию: %d, %v", preferred, err)
	}
	if cities, _, err := s.CitiesPage(ctx, "били", 0, 20); err != nil || len(cities) != 1 || cities[0].ID != tbilisi.ID {
		t.Fatalf("поиск города: %+v, %v", cities, err)
	}
	for id := int64(10); id < 15; id++ {
		if _, _, err := s.UpsertUser(ctx, domain.User{ID: id, FirstName: "Гость"}, domain.LangRU, "", now); err != nil {
			t.Fatal(err)
		}
	}
	tbPt := domain.Point{Lat: 41.715, Lon: 44.827}
	oneFive, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "Одна пятёрка", Point: &tbPt}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	proven, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "Проверенная", Point: &tbPt}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	lowRated, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "Слабая", Point: &tbPt}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	unrated, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "Новая без оценок", Point: &tbPt}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, oneFive, 10, 50, since, 20, now); err != nil {
		t.Fatal(err)
	}
	for id := int64(10); id < 15; id++ {
		if err := s.RatePlace(ctx, proven, id, 46, since, 20, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RatePlace(ctx, lowRated, 10, 30, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, unrated, 10, 40, since, 3, now); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("ожидался атомарный дневной лимит оценок: %v", err)
	}
	if err := s.RatePlace(ctx, lowRated, 10, 30, since, 3, now); err != nil {
		t.Fatalf("обновление существующей оценки при лимите должно проходить: %v", err)
	}
	tbTop, err := s.TopPlaces(ctx, tbilisi.ID, prior, 10)
	if err != nil || len(tbTop) != 4 ||
		tbTop[0].ID != proven || tbTop[0].Rating != (domain.Rating{Score: 46, Count: 5}) ||
		tbTop[1].ID != oneFive || tbTop[1].Rating != (domain.Rating{Score: 50, Count: 1}) ||
		tbTop[2].ID != lowRated || tbTop[2].Rating != (domain.Rating{Score: 30, Count: 1}) ||
		tbTop[3].ID != unrated || tbTop[3].Rating.Count != 0 {
		t.Fatalf("байесовский топ города нарушен: %+v, err=%v", tbTop, err)
	}
	tbPage, _, err := s.CityPlacesPage(ctx, tbilisi.ID, false, false, prior, 0, 10)
	if err != nil || len(tbPage) != 4 || tbPage[0].ID != proven || tbPage[1].ID != oneFive || tbPage[2].ID != lowRated || tbPage[3].ID != unrated {
		t.Fatalf("байесовская страница города нарушена: %+v, err=%v", tbPage, err)
	}
	tbNear, _, err := s.NearbyPlacesPage(ctx, tbPt, true, false, 3000, prior, 0, 10)
	if err != nil || len(tbNear) != 4 || tbNear[0].ID != proven || tbNear[1].ID != oneFive || tbNear[2].ID != lowRated || tbNear[3].ID != unrated {
		t.Fatalf("байесовская сортировка рядом нарушена: %+v, err=%v", tbNear, err)
	}
	dishOneFive, err := s.AddDish(ctx, domain.Dish{PlaceID: proven, Name: "Новинка"}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	dishProven, err := s.AddDish(ctx, domain.Dish{PlaceID: proven, Name: "Хит"}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dishOneFive, 10, 50, since, 20, now); err != nil {
		t.Fatal(err)
	}
	for id := int64(10); id < 15; id++ {
		if err := s.RateDish(ctx, dishProven, id, 46, since, 20, now); err != nil {
			t.Fatal(err)
		}
	}
	tbDishes, err := s.Dishes(ctx, proven, prior)
	if err != nil || len(tbDishes) != 2 || tbDishes[0].ID != dishProven || tbDishes[0].Rating.Score != 46 || tbDishes[1].ID != dishOneFive || tbDishes[1].Rating.Score != 50 {
		t.Fatalf("байесовский порядок блюд в карточке нарушен: %+v, err=%v", tbDishes, err)
	}

	yesterday := now.Add(-25 * time.Hour)
	yesterdaySince := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, yesterday.Location())
	if _, created, err := s.UpsertUser(ctx, domain.User{ID: 16, FirstName: "Вчерашний"}, domain.LangRU, "", yesterday); err != nil || !created {
		t.Fatalf("создание пользователя для проверки вчерашних оценок: created=%v, err=%v", created, err)
	}
	if err := s.RatePlace(ctx, oneFive, 16, 44, yesterdaySince, 3, yesterday); err != nil {
		t.Fatal(err)
	}
	if err := s.RateDish(ctx, dishOneFive, 16, 48, yesterdaySince, 3, yesterday); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SavePlaceReview(ctx, oneFive, 16, "Вчерашняя шаурма", "photo_prev_place", false, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveDishReview(ctx, dishOneFive, 16, "Вчерашнее блюдо", "photo_prev_dish", false, now); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DailyRatings(ctx, 16, since); err != nil || count != 0 {
		t.Fatalf("отзыв к вчерашней оценке не должен расходовать дневной лимит: count=%d, err=%v", count, err)
	}
	if err := s.RatePlace(ctx, lowRated, 16, 41, since, 3, now); err != nil {
		t.Fatalf("первая новая оценка сегодня после вчерашних отзывов: %v", err)
	}
	if err := s.RatePlace(ctx, unrated, 16, 42, since, 3, now); err != nil {
		t.Fatalf("вторая новая оценка сегодня после вчерашних отзывов: %v", err)
	}
	if err := s.RateDish(ctx, dishProven, 16, 47, since, 3, now); err != nil {
		t.Fatalf("третья новая оценка сегодня в пределах дневного лимита: %v", err)
	}
	if count, err := s.DailyRatings(ctx, 16, since); err != nil || count != 3 {
		t.Fatalf("ожидались 3 сегодняшние оценки: count=%d, err=%v", count, err)
	}
	if err := s.RatePlace(ctx, proven, 16, 49, since, 3, now); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("ожидался дневной лимит после исчерпания лимита сегодня: %v", err)
	}
	if _, err := s.ToggleSavedPlace(ctx, 16, oneFive, now); err != nil {
		t.Fatal(err)
	}
	savedIDs, err := s.SavedPlaceIDs(ctx, 16, []int64{oneFive, lowRated, unrated, proven})
	if err != nil {
		t.Fatal(err)
	}
	if len(savedIDs) != 1 || !savedIDs[oneFive] {
		t.Fatalf("SavedPlaceIDs: %+v", savedIDs)
	}
	randomPlaces, err := s.RandomRatedPlaces(ctx, 16, []int64{proven}, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(randomPlaces) != 3 {
		t.Fatalf("ожидалось 3 случайных оценённых заведения пользователя: %+v", randomPlaces)
	}
	for _, place := range randomPlaces {
		if place.ID == proven {
			t.Fatalf("исключённое заведение не должно попадать в выборку: %+v", randomPlaces)
		}
	}
	if err := s.SetPlaceLike(ctx, 16, lowRated, 1, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaceLike(ctx, 14, lowRated, -1, now); err != nil {
		t.Fatal(err)
	}
	counts, err := s.PlaceLikeCountsBulk(ctx, []int64{lowRated, oneFive})
	if err != nil || counts[lowRated] != (domain.PlaceLikeCounts{Likes: 1, Dislikes: 1}) || counts[oneFive] != (domain.PlaceLikeCounts{}) {
		t.Fatalf("счётчики лайков: %+v, err=%v", counts, err)
	}
	if err := s.RemovePlaceLike(ctx, 14, lowRated); err != nil {
		t.Fatal(err)
	}
	randomPlaces, err = s.RandomRatedPlaces(ctx, 16, []int64{lowRated}, 50)
	if err != nil || len(randomPlaces) != 2 {
		t.Fatalf("лайк не должен убирать заведение из колоды: %+v, err=%v", randomPlaces, err)
	}
	randomPlaces, err = s.RandomRatedPlaces(ctx, 16, nil, 50)
	if err != nil || len(randomPlaces) != 3 {
		t.Fatalf("ожидались все оценённые заведения: %+v, err=%v", randomPlaces, err)
	}
	if err := s.RemovePlaceLike(ctx, 16, lowRated); err != nil {
		t.Fatal(err)
	}
	disliked, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "Дизлайкнутая", Point: &tbPt}, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaceLike(ctx, 16, disliked, -1, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaceLike(ctx, 14, disliked, -1, now); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlaceLike(ctx, 10, disliked, 1, now); err != nil {
		t.Fatal(err)
	}
	mine, err := s.PlaceLikeRanking(ctx, 16, false, tbilisi.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotMine := make(map[int64]bool)
	for _, rank := range mine {
		gotMine[rank.PlaceID] = true
	}
	if !gotMine[oneFive] || !gotMine[lowRated] || !gotMine[unrated] || !gotMine[disliked] || gotMine[proven] {
		t.Fatalf("личный рейтинг должен включать лайки, дизлайки и оценки: %+v", mine)
	}
	if mine[len(mine)-1].PlaceID != disliked {
		t.Fatalf("заведение с преобладанием дизлайков должно быть последним: %+v", mine)
	}
	randomPlaces, err = s.RandomRatedPlaces(ctx, 16, []int64{oneFive, lowRated, unrated}, 50)
	if err != nil || len(randomPlaces) != 0 {
		t.Fatalf("все оценённые заведения исключены: %+v, err=%v", randomPlaces, err)
	}
	randomPlaces, err = s.RandomRatedPlaces(ctx, 16, nil, 1)
	if err != nil || len(randomPlaces) != 1 {
		t.Fatalf("лимит случайных заведений: %+v, err=%v", randomPlaces, err)
	}
	if err := s.UpdatePlace(ctx, oneFive, 16, valuePtr("Чужая правка"), nil, nil, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("правка чужого заведения должна вернуть ErrNotFound: %v", err)
	}
	if err := s.UpdatePlace(ctx, oneFive, 10, valuePtr("Одна пятёрка после правки"), nil, nil, nil); !errors.Is(err, domain.ErrForeignContent) {
		t.Fatalf("чужие оценки блокируют правку своего заведения: %v", err)
	}
	if place, err := s.Place(ctx, oneFive); err != nil || place.Name != "Одна пятёрка" {
		t.Fatalf("заведение не должно меняться при чужой оценке: %+v, err=%v", place, err)
	}
	delID, err := s.AddPlace(ctx, domain.Place{CityID: tbilisi.ID, Name: "К удалению", Point: &tbPt}, 16, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdatePlace(ctx, delID, 16, valuePtr("К удалению после правки"), nil, nil, nil); err != nil {
		t.Fatalf("правка своего заведения без чужих строк: %v", err)
	}
	if place, err := s.Place(ctx, delID); err != nil || place.Name != "К удалению после правки" || place.CreatedBy != 16 {
		t.Fatalf("заведение после правки: %+v, err=%v", place, err)
	}
	if _, err := s.AddDish(ctx, domain.Dish{PlaceID: delID, Name: "Блюдо к удалению"}, 16, now); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, delID, 16, 44, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.RatePlace(ctx, delID, 10, 45, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdatePlace(ctx, delID, 16, valuePtr("Правка при чужой оценке"), nil, nil, nil); !errors.Is(err, domain.ErrForeignContent) {
		t.Fatalf("чужие оценки блокируют правку: %v", err)
	}
	if err := s.DeletePlace(ctx, delID, 16); !errors.Is(err, domain.ErrForeignContent) {
		t.Fatalf("чужие оценки блокируют удаление: %v", err)
	}
	if err := s.DeletePlaceRating(ctx, delID, 10); err != nil {
		t.Fatal(err)
	}
	if err := s.DeletePlace(ctx, delID, 16); err != nil {
		t.Fatalf("удаление своего заведения: %v", err)
	}
	if _, err := s.Place(ctx, delID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("заведение должно быть удалено: %v", err)
	}
	if dishes, err := s.Dishes(ctx, delID, prior); err != nil || len(dishes) != 0 {
		t.Fatalf("блюда удаляемого заведения должны быть удалены: %+v, err=%v", dishes, err)
	}
	if err := s.DeletePlaceRating(ctx, lowRated, 16); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteDishRating(ctx, dishProven, 16); err != nil {
		t.Fatal(err)
	}
	if count, err := s.DailyRatings(ctx, 16, now.Add(-24*time.Hour)); err != nil || count != 4 {
		t.Fatalf("удалённые оценки должны остаться в лимите до конца окна: %d, %v", count, err)
	}
	if err := s.RatePlace(ctx, lowRated, 16, 47, now.Add(-24*time.Hour), 3, now); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("удаление оценок не должно освобождать место в лимите: %v", err)
	}
	if err := s.RateDish(ctx, dishProven, 16, 47, now.Add(-24*time.Hour), 3, now); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("у блюд должен действовать тот же лимит: %v", err)
	}
	tomorrow := now.Add(24*time.Hour + time.Microsecond)
	if err := s.RateDish(ctx, dishProven, 16, 47, tomorrow.Add(-24*time.Hour), 3, tomorrow); err != nil {
		t.Fatalf("оценка после завершения суточного окна: %v", err)
	}

	reviewsLink := "https://yandex.ru/maps/org/shawarma/123456789/reviews/"
	if err := s.SetYandexReviewsURL(ctx, 16, proven, reviewsLink); err != nil {
		t.Fatalf("сохранение ссылки на отзывы Яндекса: %v", err)
	}
	if place, err := s.Place(ctx, proven); err != nil || place.YandexReviewsURL != reviewsLink {
		t.Fatalf("карточка должна отдавать ссылку на отзывы: %q, err=%v", place.YandexReviewsURL, err)
	}
	var updatedBy int64
	if err := s.pool.QueryRow(ctx, `SELECT yandex_reviews_updated_by FROM places WHERE id = $1`, proven).Scan(&updatedBy); err != nil || updatedBy != 16 {
		t.Fatalf("автор правки ссылки: %d, err=%v", updatedBy, err)
	}
	if err := s.SetYandexReviewsURL(ctx, 16, proven, ""); err != nil {
		t.Fatalf("очистка ссылки: %v", err)
	}
	if place, err := s.Place(ctx, proven); err != nil || place.YandexReviewsURL != "" {
		t.Fatalf("пустая строка должна убирать ссылку: %q, err=%v", place.YandexReviewsURL, err)
	}
	if err := s.SetYandexReviewsURL(ctx, 16, proven+100000, reviewsLink); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ссылка для несуществующего заведения: %v", err)
	}
	if err := s.SetYandexReviewsURL(ctx, 16, closingPlace, reviewsLink); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ссылка для скрытого заведения: %v", err)
	}
	var hiddenLink string
	if err := s.pool.QueryRow(ctx, `SELECT yandex_reviews_url FROM places WHERE id = $1`, closingPlace).Scan(&hiddenLink); err != nil || hiddenLink != "" {
		t.Fatalf("у скрытого заведения ссылка не должна меняться: %q, err=%v", hiddenLink, err)
	}
}

func TestNearbyAcrossAntimeridian(t *testing.T) {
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
	now := time.Now()
	const uid = 59001
	if _, _, err := s.UpsertUser(ctx, domain.User{ID: uid}, domain.LangRU, "", now); err != nil {
		t.Fatal(err)
	}
	city, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 59001, CountryCode: "RU", Name: "Антимеридиан"}, now)
	if err != nil {
		t.Fatal(err)
	}
	prior := domain.RankPrior{}
	for _, lon := range []float64{179.99, -179.99} {
		point := domain.Point{Lat: 66, Lon: lon}
		placeID, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Рядом через меридиан", Point: &point}, uid, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddDish(ctx, domain.Dish{PlaceID: placeID, Name: "Шаурма"}, uid, now); err != nil {
			t.Fatal(err)
		}
	}
	for _, lon := range []float64{179.99, -179.99} {
		point := domain.Point{Lat: 66, Lon: lon}
		if places, err := s.Nearby(ctx, point, 3000, prior, 10); err != nil || len(places) != 2 || places[1].Distance < 800 || places[1].Distance > 1000 {
			t.Fatalf("точки рядом с %.2f: %+v, %v", lon, places, err)
		}
		if places, total, err := s.NearbyPlacesPage(ctx, point, false, false, 3000, prior, 0, 10); err != nil || len(places) != 2 || total != 2 {
			t.Fatalf("страница заведений рядом с %.2f: %+v, %d, %v", lon, places, total, err)
		}
		if dishes, total, err := s.NearbyDishesPage(ctx, point, false, 3000, prior, 0, 10); err != nil || len(dishes) != 2 || total != 2 {
			t.Fatalf("страница блюд рядом с %.2f: %+v, %d, %v", lon, dishes, total, err)
		}
	}
}
