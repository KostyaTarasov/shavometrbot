package postgres

import (
	"context"
	"errors"
	"math"
	"os"
	"testing"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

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
	now := time.Now()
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
	if err := s.SetWidgetState(ctx, 1, domain.WidgetSupported, &now); err != nil {
		t.Fatal(err)
	}
	if ws, checked, err := s.WidgetState(ctx, 1); err != nil || ws != domain.WidgetSupported || checked == nil {
		t.Fatalf("состояние виджета: %d, %v, %v", ws, checked, err)
	}
	if _, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 9, CountryCode: "XX", Name: "Нигде"}, now); !errors.Is(err, domain.ErrUnsupportedCountry) {
		t.Fatalf("неизвестная страна: %v", err)
	}
	city, err := s.UpsertCity(ctx, domain.GeoCity{OSMType: "R", OSMID: 2555133, CountryCode: "RU", Name: "Москва"}, now)
	if err != nil {
		t.Fatal(err)
	}
	near, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Рядом", Point: &domain.Point{Lat: 55.751, Lon: 37.618}}, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Далеко", Point: &domain.Point{Lat: 55.9, Lon: 37.9}}, 1, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddPlace(ctx, domain.Place{CityID: city.ID, Name: "Без точки", Address: "Тверская, 1"}, 1, now); err != nil {
		t.Fatal(err)
	}
	for user, score := range map[int64]domain.Score{1: 44, 2: 41} {
		if err := s.RatePlace(ctx, near, user, score, since, 20, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RatePlace(ctx, near, 1, 45, since, 20, now); err != nil {
		t.Fatal(err)
	}
	if pioneer, err := s.PlacePioneer(ctx, near); err != nil || pioneer != "" {
		t.Fatalf("первооткрыватель без согласия не должен показываться: %q, %v", pioneer, err)
	}
	if enabled, err := s.TogglePublicName(ctx, 1); err != nil || !enabled {
		t.Fatalf("включение имени первооткрывателя: %v, %v", enabled, err)
	}
	if pioneer, err := s.PlacePioneer(ctx, near); err != nil || pioneer != "Автор" {
		t.Fatalf("первооткрыватель с согласием: %q, %v", pioneer, err)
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
	if sc, err := s.UserDishScore(ctx, dish, 2); err != nil || sc != 50 {
		t.Fatalf("UserDishScore: %d, %v", sc, err)
	}
	if sc, err := s.UserPlaceScore(ctx, near, 999); err != nil || sc != 0 {
		t.Fatalf("UserPlaceScore без оценки: %d, %v", sc, err)
	}
	if err := s.SaveDishReview(ctx, dish, 2, "Лучшая в центре", "photo_1", now); err != nil {
		t.Fatal(err)
	}
	revs, err := s.DishReviews(ctx, dish, 3)
	if err != nil || len(revs) != 1 || revs[0].Author != "" || revs[0].Text != "Лучшая в центре" || revs[0].PhotoFileID != "photo_1" {
		t.Fatalf("отзывы блюда (автор без согласия должен быть скрыт): %+v, %v", revs, err)
	}
	if err := s.SavePlaceReview(ctx, near, 1, "Сочная", "", now); err != nil {
		t.Fatal(err)
	}
	if pRevs, err := s.PlaceReviews(ctx, near, 3); err != nil || len(pRevs) != 1 || pRevs[0].Author != "Автор" {
		t.Fatalf("отзыв заведения автора с согласием: %+v, %v", pRevs, err)
	}
	if err := s.HideDishReview(ctx, dish, 2, now); err != nil {
		t.Fatal(err)
	}
	if revs, err := s.DishReviews(ctx, dish, 3); err != nil || len(revs) != 0 {
		t.Fatalf("отзыв блюда не скрыт: %+v, %v", revs, err)
	}
	d, err := s.Dish(ctx, dish)
	if err != nil || d.Price == nil || d.Price.String() != "290.50 ₽" || d.PriceUpdatedAt == nil || !d.PriceUpdatedAt.Equal(now) || d.Rating.Score != 50 || d.LastRatedAt == nil || d.PlaceName != "Рядом" {
		t.Fatalf("блюдо: %+v, %v", d, err)
	}
	newPrice := domain.Money{Minor: 31000, Currency: "RUB", Digits: 2}
	later := now.Add(2 * time.Hour)
	if err := s.UpdateDishPrice(ctx, dish, newPrice, 2, later); err != nil {
		t.Fatal(err)
	}
	d, err = s.Dish(ctx, dish)
	if err != nil || d.Price == nil || d.Price.String() != "310 ₽" || d.PriceUpdatedAt == nil || !d.PriceUpdatedAt.Equal(later) {
		t.Fatalf("обновление цены блюда: %+v, %v", d, err)
	}
	nPlaces, nTotal, err := s.NearbyPlacesPage(ctx, domain.Point{Lat: 55.75, Lon: 37.62}, true, 3000, prior, 0, 5)
	if err != nil || nTotal != 1 || len(nPlaces) != 1 || nPlaces[0].ID != near {
		t.Fatalf("страница заведений рядом: %+v, total=%d, %v", nPlaces, nTotal, err)
	}
	nDishes, ndTotal, err := s.NearbyDishesPage(ctx, domain.Point{Lat: 55.75, Lon: 37.62}, false, 3000, prior, 0, 5)
	if err != nil || ndTotal != 1 || len(nDishes) != 1 || nDishes[0].ID != dish || nDishes[0].Distance <= 0 {
		t.Fatalf("страница блюд рядом: %+v, total=%d, %v", nDishes, ndTotal, err)
	}
	cPlaces, cpTotal, err := s.CityPlacesPage(ctx, city.ID, true, prior, 0, 2)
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
	cities, err := s.Cities(ctx, 20)
	if err != nil || len(cities) != 1 || cities[0].Places != 3 || cities[0].Rating != (domain.Rating{Score: 43, Count: 2}) {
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
	if isSaved, err := s.IsPlaceSaved(ctx, 2, near); err != nil || !isSaved {
		t.Fatalf("закладка не перенесена при объединении: %v, %v", isSaved, err)
	}
	if savedList, err := s.SavedPlaces(ctx, 2, 10); err != nil || len(savedList) != 1 || savedList[0].ID != near {
		t.Fatalf("список сохранённых: %+v, %v", savedList, err)
	}
	if ur, err := s.UserRatings(ctx, 2, 10); err != nil || len(ur) != 2 {
		t.Fatalf("оценки пользователя: %+v, %v", ur, err)
	}
	if prof, err := s.AuthorProfile(ctx, 1); err != nil || !prof.PublicName || prof.PioneeredCount < 1 {
		t.Fatalf("профиль автора: %+v, %v", prof, err)
	}
	if redirected, err := s.Place(ctx, dupPlace); err != nil || redirected.ID != near {
		t.Fatalf("ожидался переход с дубля на целевое заведение %d: %+v, %v", near, redirected, err)
	}
	mergedDishes, err := s.Dishes(ctx, near, prior)
	if err != nil || len(mergedDishes) != 2 || mergedDishes[0].Rating != (domain.Rating{Score: 45, Count: 2}) {
		t.Fatalf("блюда после объединения: %+v, %v", mergedDishes, err)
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
	if _, err := s.Place(ctx, near); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("скрытое заведение доступно: %v", err)
	}
	if _, err := s.Place(ctx, dupPlace); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("дубль скрытого целевого заведения доступен: %v", err)
	}

	if visited, err := s.HasVisitedCity(ctx, 1, city.ID); err != nil || visited {
		t.Fatalf("город не должен быть отмечен: %v, %v", visited, err)
	}
	if err := s.VisitCity(ctx, 1, city.ID, now); err != nil {
		t.Fatal(err)
	}
	if visited, err := s.HasVisitedCity(ctx, 1, city.ID); err != nil || !visited {
		t.Fatalf("город должен быть отмечен: %v, %v", visited, err)
	}
	if count, err := s.DailyRatings(ctx, 2, now.Add(-time.Hour)); err != nil || count != 2 {
		t.Fatalf("число оценок за день: %d, %v", count, err)
	}
	if _, _, err := s.UpsertUser(ctx, domain.User{ID: 3, FirstName: "Нино"}, domain.LangRU, "", now); err != nil {
		t.Fatal(err)
	}
	if err := s.VisitCity(ctx, 3, city.ID, now); err != nil {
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
	if err := s.ReportDish(ctx, 1, closingDish, domain.ReportWrongInfo, now); err != nil {
		t.Fatalf("жалоба на блюдо: %v", err)
	}
	if err := s.ReportDish(ctx, 1, closingDish, domain.ReportDuplicate, now.Add(time.Minute)); err != nil {
		t.Fatalf("повторная жалоба на блюдо: %v", err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 1, closingPlace, domain.ReportClosed, 2, now); err != nil || autoHidden {
		t.Fatalf("одна подтверждённая жалоба не должна скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 1, closingPlace, domain.ReportClosed, 2, now.Add(time.Minute)); err != nil || autoHidden {
		t.Fatalf("повтор от того же пользователя не должен скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 2, closingPlace, domain.ReportClosed, 2, now); err != nil || autoHidden {
		t.Fatalf("жалоба без подтверждённого города не должна скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 3, closingPlace, domain.ReportDuplicate, 2, now); err != nil || autoHidden {
		t.Fatalf("другая причина жалобы не должна скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if _, err := s.Place(ctx, closingPlace); err != nil {
		t.Fatalf("заведение должно оставаться видимым до второй жалобы о закрытии: %v", err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 3, closingPlace, domain.ReportClosed, 2, now.Add(time.Minute)); err != nil || !autoHidden {
		t.Fatalf("вторая подтверждённая жалоба о закрытии должна скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if _, err := s.Place(ctx, closingPlace); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("автоскрытое заведение доступно: %v", err)
	}
	if err := s.UnhidePlace(ctx, closingPlace); err != nil {
		t.Fatalf("восстановление автоскрытого заведения: %v", err)
	}
	if restored, err := s.Place(ctx, closingPlace); err != nil || restored.ID != closingPlace {
		t.Fatalf("восстановленное заведение недоступно: %+v, %v", restored, err)
	}
	if autoHidden, err := s.ReportPlace(ctx, 1, closingPlace, domain.ReportClosed, 2, now.Add(2*time.Minute)); err != nil || autoHidden {
		t.Fatalf("после восстановления модератором одна жалоба снова не должна скрывать: hidden=%v, err=%v", autoHidden, err)
	}
	if err := s.UnhidePlace(ctx, dupPlace); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("объединённый дубль не должен восстанавливаться UnhidePlace: %v", err)
	}
	if err := s.HidePlace(ctx, closingPlace, now); err != nil {
		t.Fatal(err)
	}
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	if err := s.SaveDialog(ctx, 1, domain.Dialog{Step: domain.StepDishPrice, TargetID: 3, DishName: "Сырная", LastPoint: &pt}, now); err != nil {
		t.Fatal(err)
	}
	if dlg, err := s.Dialog(ctx, 1); err != nil || dlg.Step != domain.StepDishPrice || dlg.DishName != "Сырная" || dlg.LastPoint == nil || *dlg.LastPoint != pt {
		t.Fatalf("диалог: %+v, %v", dlg, err)
	}
	ok, err := s.UpsertOSMPlace(ctx, city.ID, domain.OSMPlace{
		OSMType: "N", OSMID: 777, Name: "OSM Шаурма", Address: "Арбат, 1", Point: domain.Point{Lat: 55.75, Lon: 37.6},
	}, now)
	if err != nil || !ok {
		t.Fatalf("импорт OSM: %v, %v", ok, err)
	}
	lastCity, err := s.LastVisitedCity(ctx, 1)
	if err != nil || lastCity != city.ID {
		t.Fatalf("последний город: %d, %v", lastCity, err)
	}
	foundPlaces, err := s.SearchPlaces(ctx, "OSM", lastCity, prior, 10)
	if err != nil || len(foundPlaces) != 1 || foundPlaces[0].Name != "OSM Шаурма" {
		t.Fatalf("поиск заведений: %+v, %v", foundPlaces, err)
	}
	byCityPlaces, err := s.SearchPlaces(ctx, city.Name, 0, prior, 10)
	if err != nil || len(byCityPlaces) == 0 {
		t.Fatalf("поиск заведений по названию города: %+v, %v", byCityPlaces, err)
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
	if missingBias, err := s.CitySearchBias(ctx, 999999); err != nil || missingBias != (domain.GeoBias{}) {
		t.Fatalf("CitySearchBias несуществующего города: %+v, %v", missingBias, err)
	}
	if emptyCityBias, err := s.CitySearchBias(ctx, tbilisi.ID); err != nil || emptyCityBias.CountryCode != "GE" || emptyCityBias.Bounds != nil {
		t.Fatalf("CitySearchBias города без заведений: %+v, %v", emptyCityBias, err)
	}
	moscowBias, err := s.CitySearchBias(ctx, city.ID)
	if err != nil || moscowBias.CountryCode != "RU" || moscowBias.Bounds == nil ||
		math.Abs(moscowBias.Bounds.MinLat-55.65) > 1e-6 ||
		math.Abs(moscowBias.Bounds.MinLon-37.5) > 1e-6 ||
		math.Abs(moscowBias.Bounds.MaxLat-56.0) > 1e-6 ||
		math.Abs(moscowBias.Bounds.MaxLon-38.0) > 1e-6 {
		t.Fatalf("CitySearchBias города с заведениями: %+v, bounds=%+v, err=%v", moscowBias, moscowBias.Bounds, err)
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
	tbPage, _, err := s.CityPlacesPage(ctx, tbilisi.ID, false, prior, 0, 10)
	if err != nil || len(tbPage) != 4 || tbPage[0].ID != proven || tbPage[1].ID != oneFive || tbPage[2].ID != lowRated || tbPage[3].ID != unrated {
		t.Fatalf("байесовская страница города нарушена: %+v, err=%v", tbPage, err)
	}
	tbNear, _, err := s.NearbyPlacesPage(ctx, tbPt, true, 3000, prior, 0, 10)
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
	if err := s.SavePlaceReview(ctx, oneFive, 16, "Вчерашняя шаурма", "photo_prev_place", now); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDishReview(ctx, dishOneFive, 16, "Вчерашнее блюдо", "photo_prev_dish", now); err != nil {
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
}
