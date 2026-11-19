package catalog

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type fakeRepo struct {
	Repository
	places              []domain.Place
	dishes              []domain.Dish
	cities              []domain.CityStat
	ratings             []domain.Score
	osmAliases          []string
	city                domain.GeoCity
	hidden              []int64
	deleted             [][2]int64
	reminderDue         time.Time
	reminderErr         error
	dueNow              time.Time
	dueLimit            int
	redirectedID        int64
	unhidden            []int64
	merged              [2]int64
	upsertCityID        int64
	dailyRatings        int
	contributions       int
	reportExists        bool
	reportSince         time.Time
	reviewSaves         int
	priceUpdates        int
	reports             []string
	review              string
	photo               string
	lastCityID          int64
	searchQuery         string
	searchCityID        int64
	nearbyRadii         []int
	prior               domain.RankPrior
	saved               map[int64]bool
	ratedPlaces         map[int64]bool
	ratedDishes         map[int64]bool
	pioneer             string
	pioneerBadges       []domain.Badge
	userRatings         []domain.UserRating
	placeRatings        []domain.UserRating
	userPlaceScores     map[int64]domain.Score
	userPlaceScoresErr  error
	userPlaceDishScores map[int64]domain.Score
	updatedPrice        *domain.Money
	updatedBy           int64
	lastSince           time.Time
}

func (f *fakeRepo) AddPlace(_ context.Context, p domain.Place, _ int64, _ time.Time) (int64, error) {
	f.places = append(f.places, p)
	return int64(len(f.places)), nil
}

func (f *fakeRepo) SimilarPlaces(context.Context, int64, string, *domain.Point, int, int) ([]domain.Place, error) {
	return f.places, nil
}

func (f *fakeRepo) UpsertOSMPlace(_ context.Context, cityID int64, item domain.OSMPlace, _ time.Time) (bool, error) {
	f.osmAliases = item.Aliases
	f.places = append(f.places, domain.Place{CityID: cityID, Name: item.Name, Address: item.Address, Point: &item.Point, OSMID: item.OSMID})
	return true, nil
}

func (f *fakeRepo) AddDish(_ context.Context, d domain.Dish, _ int64, _ time.Time) (int64, error) {
	f.dishes = append(f.dishes, d)
	return int64(len(f.dishes)), nil
}

func (f *fakeRepo) UpdateDishPrice(_ context.Context, _ int64, price domain.Money, userID int64, _ time.Time) error {
	f.updatedPrice = &price
	f.updatedBy = userID
	f.priceUpdates++
	return nil
}

func (f *fakeRepo) PlaceCountry(context.Context, int64) (domain.Country, error) {
	return domain.Country{Code: "GE", Currency: "GEL", Digits: 2}, nil
}

func (f *fakeRepo) Place(_ context.Context, id int64) (domain.Place, error) {
	if f.redirectedID > 0 {
		id = f.redirectedID
	}
	return domain.Place{ID: id, CityID: 7, Name: "Шаурма"}, nil
}

func (f *fakeRepo) Dishes(_ context.Context, _ int64, prior domain.RankPrior) ([]domain.Dish, error) {
	f.prior = prior
	return nil, nil
}

func (f *fakeRepo) FindDishByName(_ context.Context, placeID int64, name string) (*domain.Dish, error) {
	for _, d := range f.dishes {
		if d.PlaceID == placeID && strings.EqualFold(d.Name, name) {
			found := d
			return &found, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) PlaceReviews(context.Context, int64, int) ([]domain.Review, error) {
	return nil, nil
}

func (f *fakeRepo) PlacePioneer(context.Context, int64) (string, []domain.Badge, error) {
	return f.pioneer, f.pioneerBadges, nil
}

func (f *fakeRepo) UserRatings(context.Context, int64, int) ([]domain.UserRating, error) {
	return f.userRatings, nil
}

func (f *fakeRepo) UserPlaceRatings(context.Context, int64) ([]domain.UserRating, error) {
	return f.placeRatings, nil
}

func (f *fakeRepo) UserPlaceScores(context.Context, int64) (map[int64]domain.Score, error) {
	return f.userPlaceScores, f.userPlaceScoresErr
}

func (f *fakeRepo) UserPlaceDishScores(context.Context, int64, int64) (map[int64]domain.Score, error) {
	return f.userPlaceDishScores, nil
}

func (f *fakeRepo) UpdateComparedPlaceScores(_ context.Context, _ int64, winner, loser domain.UserRating, now time.Time) error {
	updated := 0
	for i := range f.placeRatings {
		switch f.placeRatings[i].ID {
		case winner.ID:
			f.placeRatings[i].Score, f.placeRatings[i].UpdatedAt = winner.Score, now
			updated++
		case loser.ID:
			f.placeRatings[i].Score, f.placeRatings[i].UpdatedAt = loser.Score, now
			updated++
		}
	}
	if updated != 2 {
		return domain.ErrNotFound
	}
	return nil
}

func (f *fakeRepo) Dish(_ context.Context, id int64) (domain.Dish, error) {
	return domain.Dish{ID: id, PlaceID: 1, CityID: 7, Name: "Классика"}, nil
}

func (f *fakeRepo) PreferredCityID(context.Context, int64) (int64, error) {
	return f.lastCityID, nil
}

func (f *fakeRepo) SetRatingReminder(_ context.Context, _, _ int64, dueAt time.Time) error {
	f.reminderDue = dueAt
	return f.reminderErr
}

func (f *fakeRepo) CancelRatingReminder(_ context.Context, userID, placeID int64) error {
	f.deleted = append(f.deleted, [2]int64{userID, placeID})
	return f.reminderErr
}

func (f *fakeRepo) TakeDueRatingReminders(_ context.Context, now time.Time, limit int) ([]domain.RatingReminder, error) {
	f.dueNow, f.dueLimit = now, limit
	return []domain.RatingReminder{{UserID: 7, Lang: domain.LangKA, PlaceID: 3, PlaceName: "Шаурма №1"}}, f.reminderErr
}

func (f *fakeRepo) City(_ context.Context, id int64) (domain.City, error) {
	return domain.City{ID: id, Name: "Тбилиси", CountryCode: "GE"}, nil
}

func (f *fakeRepo) SearchPlaces(_ context.Context, query string, preferredCityID int64, prior domain.RankPrior, _ int) ([]domain.Place, error) {
	f.searchQuery = query
	f.searchCityID = preferredCityID
	f.prior = prior
	var out []domain.Place
	for _, p := range f.places {
		if strings.Contains(strings.ToLower(p.Name), strings.ToLower(query)) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeRepo) SearchDishes(_ context.Context, query string, _ int64, prior domain.RankPrior, _ int) ([]domain.Dish, error) {
	f.prior = prior
	var out []domain.Dish
	for _, d := range f.dishes {
		if strings.Contains(strings.ToLower(d.Name), strings.ToLower(query)) {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeRepo) TopRatedPlaces(_ context.Context, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error) {
	f.searchCityID = preferredCityID
	f.prior = prior
	if len(f.places) > limit {
		return f.places[:limit], nil
	}
	return f.places, nil
}

func (f *fakeRepo) DailyRatings(_ context.Context, _ int64, since time.Time) (int, error) {
	f.lastSince = since
	return f.dailyRatings, nil
}

func (f *fakeRepo) DailyContributions(_ context.Context, _ int64, since time.Time) (int, error) {
	f.lastSince = since
	return f.contributions, nil
}

func (f *fakeRepo) ReportPlace(_ context.Context, _, _ int64, reason domain.ReportReason, since, _ time.Time) (bool, error) {
	f.reports = append(f.reports, "place:"+string(reason))
	f.reportSince = since
	return !f.reportExists, nil
}

func (f *fakeRepo) ReportDish(_ context.Context, _, _ int64, reason domain.ReportReason, since, _ time.Time) (bool, error) {
	f.reports = append(f.reports, "dish:"+string(reason))
	f.reportSince = since
	return !f.reportExists, nil
}

func (f *fakeRepo) SavePlaceReview(_ context.Context, _, _ int64, review, photo string, _ time.Time) (bool, error) {
	f.review, f.photo = review, photo
	f.reviewSaves++
	return photo != "", nil
}

func (f *fakeRepo) SaveDishReview(_ context.Context, _, _ int64, review, photo string, _ time.Time) (bool, error) {
	f.review, f.photo = review, photo
	f.reviewSaves++
	return photo != "", nil
}

func (f *fakeRepo) HidePlaceReview(_ context.Context, placeID, _ int64, _ time.Time) error {
	f.hidden = append(f.hidden, placeID)
	return nil
}

func (f *fakeRepo) DeletePlaceRating(_ context.Context, placeID, userID int64) error {
	f.deleted = append(f.deleted, [2]int64{placeID, userID})
	return nil
}

func (f *fakeRepo) DeleteDishRating(_ context.Context, dishID, userID int64) error {
	f.deleted = append(f.deleted, [2]int64{dishID, userID})
	return nil
}

func (f *fakeRepo) DeleteDish(_ context.Context, dishID, userID int64) error {
	f.deleted = append(f.deleted, [2]int64{dishID, userID})
	return nil
}

func (f *fakeRepo) RatePlace(_ context.Context, placeID, _ int64, s domain.Score, since time.Time, dailyLimit int, _ time.Time) error {
	f.lastSince = since
	if f.ratedPlaces == nil {
		f.ratedPlaces = map[int64]bool{}
	}
	if !f.ratedPlaces[placeID] {
		if dailyLimit > 0 && f.dailyRatings >= dailyLimit {
			return domain.ErrRateLimit
		}
		f.ratedPlaces[placeID] = true
		f.dailyRatings++
	}
	f.ratings = append(f.ratings, s)
	return nil
}

func (f *fakeRepo) RateDish(_ context.Context, dishID, _ int64, s domain.Score, since time.Time, dailyLimit int, _ time.Time) error {
	f.lastSince = since
	if f.ratedDishes == nil {
		f.ratedDishes = map[int64]bool{}
	}
	if !f.ratedDishes[dishID] {
		if dailyLimit > 0 && f.dailyRatings >= dailyLimit {
			return domain.ErrRateLimit
		}
		f.ratedDishes[dishID] = true
		f.dailyRatings++
	}
	f.ratings = append(f.ratings, s)
	return nil
}

func (f *fakeRepo) UpsertCity(_ context.Context, gc domain.GeoCity, _ time.Time) (domain.City, error) {
	if gc.CountryCode == "XX" {
		return domain.City{}, domain.ErrUnsupportedCountry
	}
	f.city = gc
	id := int64(7)
	if f.upsertCityID != 0 {
		id = f.upsertCityID
	}
	return domain.City{ID: id, Name: gc.Name, CountryCode: gc.CountryCode}, nil
}

func (f *fakeRepo) HidePlace(_ context.Context, placeID int64, _ time.Time) error {
	f.hidden = append(f.hidden, placeID)
	return nil
}

func (f *fakeRepo) UnhidePlace(_ context.Context, placeID int64) error {
	f.unhidden = append(f.unhidden, placeID)
	return nil
}

func (f *fakeRepo) HideDish(_ context.Context, dishID int64, _ time.Time) error {
	f.hidden = append(f.hidden, dishID)
	return nil
}

func (f *fakeRepo) MergePlace(_ context.Context, targetID, duplicateID int64, _ time.Time) error {
	f.merged = [2]int64{targetID, duplicateID}
	return nil
}

func (f *fakeRepo) ToggleSavedPlace(_ context.Context, _, placeID int64, _ time.Time) (bool, error) {
	if f.saved == nil {
		f.saved = map[int64]bool{}
	}
	if f.saved[placeID] {
		delete(f.saved, placeID)
		return false, nil
	}
	f.saved[placeID] = true
	return true, nil
}

func (f *fakeRepo) IsPlaceSaved(_ context.Context, _, placeID int64) (bool, error) {
	return f.saved[placeID], nil
}

func (f *fakeRepo) SavedPlaces(context.Context, int64, int) ([]domain.Place, error) {
	var out []domain.Place
	for _, p := range f.places {
		if f.saved[p.ID] {
			out = append(out, p)
		}
	}
	return out, nil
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
		_, err := New(repo).AddPlace(context.Background(), 1, 7, tt.place, tt.address, nil)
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
	simRepo := &fakeRepo{places: []domain.Place{{ID: 9, CityID: 7, Name: "Шаурма №1"}}}
	simSvc := New(simRepo)
	if _, err := simSvc.SimilarPlaces(t.Context(), 7, "   ", "", nil); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация названия в SimilarPlaces: %v", err)
	}
	sim, err := simSvc.SimilarPlaces(t.Context(), 7, "Шаурма", "", nil)
	if err != nil || len(sim) != 1 || sim[0].ID != 9 {
		t.Fatalf("похожие заведения: %+v, %v", sim, err)
	}
}

type fakeGeocoder struct {
	point     domain.Point
	err       error
	called    int
	lastQuery string
}

func (f *fakeGeocoder) Search(_ context.Context, q string) (domain.Point, error) {
	f.called++
	f.lastQuery = q
	return f.point, f.err
}

func TestAddPlaceGeocoding(t *testing.T) {
	tests := []struct {
		name          string
		point         *domain.Point
		address       string
		geocPoint     domain.Point
		geocErr       error
		wantGeocCalls int
		wantPoint     *domain.Point
	}{
		{
			name:          "адрес без точки — геокодируется",
			address:       "Руставели, 1",
			geocPoint:     domain.Point{Lat: 41.7167, Lon: 44.8276},
			wantGeocCalls: 1,
			wantPoint:     &domain.Point{Lat: 41.7167, Lon: 44.8276},
		},
		{
			name:          "ошибка геокода — публикуется без точки",
			address:       "Руставели, 1",
			geocErr:       errors.New("nominatim ответил 500"),
			wantGeocCalls: 1,
			wantPoint:     nil,
		},
		{
			name:          "точка дана — геокод не нужен",
			point:         &domain.Point{Lat: 41.7, Lon: 44.8},
			address:       "Руставели, 1",
			wantGeocCalls: 0,
			wantPoint:     &domain.Point{Lat: 41.7, Lon: 44.8},
		},
		{
			name:          "нет адреса и точки — без геокода",
			wantGeocCalls: 0,
			wantPoint:     nil,
		},
		{
			name:          "некорректная точка от геокода — без точки",
			address:       "Руставели, 1",
			geocPoint:     domain.Point{Lat: 100},
			wantGeocCalls: 1,
			wantPoint:     nil,
		},
	}
	for _, tt := range tests {
		repo := &fakeRepo{}
		geoc := &fakeGeocoder{point: tt.geocPoint, err: tt.geocErr}
		id, err := New(repo).WithGeocoder(geoc).AddPlace(context.Background(), 1, 7, "Шаурма у Ашота", tt.address, tt.point)
		if err != nil || id <= 0 {
			t.Fatalf("%s: AddPlace: %v, id=%d", tt.name, err, id)
		}
		if geoc.called != tt.wantGeocCalls {
			t.Fatalf("%s: геокодер вызван %d раз, ожидалось %d", tt.name, geoc.called, tt.wantGeocCalls)
		}
		if len(repo.places) != 1 {
			t.Fatalf("%s: заведений: %d", tt.name, len(repo.places))
		}
		got := repo.places[0].Point
		if tt.wantPoint == nil && got != nil || tt.wantPoint != nil && (got == nil || *got != *tt.wantPoint) {
			t.Fatalf("%s: точка: %v, ожидалось %v", tt.name, got, tt.wantPoint)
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
		_, err := New(repo).AddDish(context.Background(), 1, 3, "Классика", tt.price)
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
	svc := New(repo)
	for _, s := range []domain.Score{9, 51} {
		if err := svc.RatePlace(context.Background(), 1, 1, s); !errors.Is(err, domain.ErrValidation) {
			t.Errorf("оценка %d: %v", s, err)
		}
	}
	if err := svc.RatePlace(context.Background(), 1, 1, 44); err != nil || len(repo.ratings) != 1 {
		t.Errorf("оценка 4.4 не сохранена: %v", err)
	}
}

func TestRollingRatingLimitWindow(t *testing.T) {
	tbilisi := time.FixedZone("Asia/Tbilisi", 4*3600)
	fixedNow := time.Date(2026, time.November, 14, 1, 30, 0, 0, tbilisi)
	wantSince := fixedNow.Add(-24 * time.Hour)

	tests := []struct {
		name string
		call func(*Service) error
	}{
		{"CanRate", func(s *Service) error { return s.CanRate(t.Context(), 1) }},
		{"RatePlace", func(s *Service) error { return s.RatePlace(t.Context(), 1, 1, 45) }},
		{"RateDish", func(s *Service) error { return s.RateDish(t.Context(), 1, 2, 45) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := New(repo)
			svc.now = func() time.Time { return fixedNow }
			if err := tt.call(svc); err != nil {
				t.Fatalf("вызов %s: %v", tt.name, err)
			}
			if !repo.lastSince.Equal(wantSince) {
				t.Fatalf("%s: получено since=%s, ожидалось %s", tt.name, repo.lastSince, wantSince)
			}
		})
	}
}

func TestContributionLimit(t *testing.T) {
	fixedNow := time.Date(2026, time.November, 15, 13, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		call func(*Service) error
	}{
		{"AddPlace", func(s *Service) error { _, err := s.AddPlace(t.Context(), 1, 7, "Шаурма", "", nil); return err }},
		{"AddDish", func(s *Service) error { _, err := s.AddDish(t.Context(), 1, 1, "Классика", "12"); return err }},
		{"ReportPlace", func(s *Service) error {
			_, _, err := s.ReportPlace(t.Context(), 1, 1, domain.ReportDuplicate)
			return err
		}},
		{"ReportDish", func(s *Service) error {
			_, _, err := s.ReportDish(t.Context(), 1, 2, domain.ReportWrongInfo)
			return err
		}},
		{"UpdateDishPrice", func(s *Service) error { return s.UpdateDishPrice(t.Context(), 1, 2, "15") }},
		{"SavePlaceReview с фото", func(s *Service) error { _, err := s.SavePlaceReview(t.Context(), 1, 1, "", "photo"); return err }},
		{"SaveDishReview с фото", func(s *Service) error { _, err := s.SaveDishReview(t.Context(), 1, 2, "", "photo"); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{contributions: dailyContributionLimit - 1}
			svc := New(repo)
			svc.now = func() time.Time { return fixedNow }
			if err := tt.call(svc); err != nil {
				t.Fatalf("последнее действие в пределах лимита: %v", err)
			}
			if !repo.lastSince.Equal(fixedNow.Add(-24 * time.Hour)) {
				t.Fatalf("окно лимита должно быть скользящими сутками: %s", repo.lastSince)
			}
			if len(repo.reports) > 0 && !repo.reportSince.Equal(fixedNow.Add(-24*time.Hour)) {
				t.Fatalf("повторная жалоба должна считаться новой после суток: %s", repo.reportSince)
			}
			written := len(repo.places) + len(repo.dishes) + len(repo.reports) + repo.priceUpdates + repo.reviewSaves
			repo.contributions = dailyContributionLimit
			if err := tt.call(svc); !errors.Is(err, domain.ErrContributionLimit) {
				t.Fatalf("ожидался суточный лимит добавлений и жалоб: %v", err)
			}
			if got := len(repo.places) + len(repo.dishes) + len(repo.reports) + repo.priceUpdates + repo.reviewSaves; got != written {
				t.Fatalf("сверх лимита ничего не должно сохраняться: было %d, стало %d", written, got)
			}
		})
	}
	repo := &fakeRepo{contributions: dailyContributionLimit}
	if _, err := New(repo).SavePlaceReview(t.Context(), 1, 1, "Текст без фото", ""); err != nil || repo.reviewSaves != 1 {
		t.Fatalf("текстовый отзыв не должен упираться в лимит: saves=%d, %v", repo.reviewSaves, err)
	}
}

func TestRateAntiSpamAndReports(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo)
	if err := svc.RatePlace(t.Context(), 1, 1, 45); err != nil {
		t.Fatalf("оценка без геопозиции: %v", err)
	}
	repo.dailyRatings = dailyRatingLimit
	if err := svc.CanRate(t.Context(), 1); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("ожидался дневной лимит в CanRate: %v", err)
	}
	if err := svc.RateDish(t.Context(), 1, 1, 45); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("ожидался дневной лимит оценок: %v", err)
	}
	if err := svc.RatePlace(t.Context(), 1, 2, 45); !errors.Is(err, domain.ErrRateLimit) {
		t.Fatalf("ожидался дневной лимит для нового заведения: %v", err)
	}
	if err := svc.RatePlace(t.Context(), 1, 1, 50); err != nil {
		t.Fatalf("обновление существующей оценки не должно блокироваться лимитом: %v", err)
	}
	if _, created, err := svc.ReportPlace(t.Context(), 1, 1, domain.ReportDuplicate); err != nil || !created {
		t.Fatalf("первая жалоба на заведение: created=%v, %v", created, err)
	}
	if _, created, err := svc.ReportDish(t.Context(), 1, 1, domain.ReportWrongInfo); err != nil || !created {
		t.Fatalf("первая жалоба на блюдо: created=%v, %v", created, err)
	}
	if len(repo.reports) != 2 || repo.reports[0] != "place:duplicate" || repo.reports[1] != "dish:wrong_info" {
		t.Fatalf("жалобы: %v", repo.reports)
	}
	repo.reportExists = true
	if _, created, err := svc.ReportPlace(t.Context(), 1, 1, domain.ReportClosed); err != nil || created {
		t.Fatalf("повторная жалоба на заведение не должна считаться новой: created=%v, %v", created, err)
	}
	if _, created, err := svc.ReportDish(t.Context(), 1, 1, domain.ReportDuplicate); err != nil || created {
		t.Fatalf("повторная жалоба на блюдо не должна считаться новой: created=%v, %v", created, err)
	}
	repo.reportExists = false
	if _, err := svc.SavePlaceReview(t.Context(), 1, 1, "", ""); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("пустой отзыв: %v", err)
	}
	if _, err := svc.SavePlaceReview(t.Context(), 1, 1, strings.Repeat("а", maxReviewLen+1), ""); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("длинный отзыв: %v", err)
	}
	if fresh, err := svc.SavePlaceReview(t.Context(), 1, 1, "  Сочная   шаурма ", "file_123"); err != nil || !fresh {
		t.Fatalf("новое фото: fresh=%v, %v", fresh, err)
	}
	if repo.review != "Сочная шаурма" || repo.photo != "file_123" {
		t.Fatalf("отзыв и фото: %q, %q", repo.review, repo.photo)
	}
	if err := svc.HidePlaceReview(t.Context(), 1, 2); err != nil || len(repo.hidden) != 1 {
		t.Fatalf("скрытие отзыва: %v", err)
	}
	n, err := svc.ImportOSM(t.Context(), domain.GeoCity{OSMType: "R", OSMID: 1, CountryCode: "GE", Name: "Тбилиси", Aliases: []string{" Tbilisi ", " TBILISI ", "Тбилиси", "თბილისი"}}, []domain.OSMPlace{
		{OSMType: "N", OSMID: 10, Name: "  Шаурма №1 ", Aliases: []string{" Shawarma   One ", " ", "Шаурма №1", strings.Repeat("я", maxNameLen+1), "Bad\x00Name"}, Address: "Руставели, 5", Point: domain.Point{Lat: 41.7, Lon: 44.8}},
		{OSMType: "N", OSMID: 11, Name: "   "},
	})
	if err != nil || n != 1 || len(repo.places) != 1 || repo.places[0].Name != "Шаурма №1" {
		t.Fatalf("импорт OSM: %d, %+v, %v", n, repo.places, err)
	}
	if !slices.Equal(repo.city.Aliases, []string{"Tbilisi", "თბილისი"}) || !slices.Equal(repo.osmAliases, []string{"Shawarma One"}) {
		t.Fatalf("варианты названий: город %q, заведение %q", repo.city.Aliases, repo.osmAliases)
	}
	repo.pioneer = "Костя"
	p, _, err := svc.Place(t.Context(), 1)
	if err != nil || p.PioneerName != "Костя" {
		t.Fatalf("первооткрыватель: %q, %v", p.PioneerName, err)
	}
}

func TestModeration(t *testing.T) {
	repo := &fakeRepo{}
	svc := New(repo)
	if err := svc.HidePlace(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("некорректное заведение: %v", err)
	}
	if err := svc.HideDish(t.Context(), -1); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("некорректное блюдо: %v", err)
	}
	for _, pair := range [][2]int64{{0, 1}, {1, 0}, {2, 2}} {
		if err := svc.MergePlace(t.Context(), pair[0], pair[1]); !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("некорректное объединение %v: %v", pair, err)
		}
	}
	if err := svc.HidePlace(t.Context(), 10); err != nil {
		t.Fatal(err)
	}
	if err := svc.UnhidePlace(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("некорректное восстановление заведения: %v", err)
	}
	if err := svc.UnhidePlace(t.Context(), 10); err != nil {
		t.Fatal(err)
	}
	if err := svc.HideDish(t.Context(), 20); err != nil {
		t.Fatal(err)
	}
	if err := svc.MergePlace(t.Context(), 1, 2); err != nil {
		t.Fatal(err)
	}
	if len(repo.hidden) != 2 || repo.hidden[0] != 10 || repo.hidden[1] != 20 || len(repo.unhidden) != 1 || repo.unhidden[0] != 10 || repo.merged != [2]int64{1, 2} {
		t.Fatalf("не сохранены действия модерации: hidden=%v, unhidden=%v, merged=%v", repo.hidden, repo.unhidden, repo.merged)
	}
}

func TestReportReasons(t *testing.T) {
	placeTests := []struct {
		name            string
		userID, placeID int64
		reason          domain.ReportReason
		ok              bool
	}{
		{"закрылось", 1, 5, domain.ReportClosed, true},
		{"дубль", 1, 5, domain.ReportDuplicate, true},
		{"неверные данные", 1, 5, domain.ReportWrongInfo, true},
		{"неуместный отзыв", 1, 5, domain.ReportInappropriate, true},
		{"пустая причина", 1, 5, "", false},
		{"неизвестная причина", 1, 5, "spam", false},
		{"нулевой пользователь", 0, 5, domain.ReportClosed, false},
		{"нулевое заведение", 1, 0, domain.ReportClosed, false},
	}
	for _, tt := range placeTests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			p, _, err := New(repo).ReportPlace(t.Context(), tt.userID, tt.placeID, tt.reason)
			if tt.ok {
				if err != nil || p.ID != tt.placeID || len(repo.reports) != 1 || repo.reports[0] != "place:"+string(tt.reason) {
					t.Fatalf("жалоба: place=%+v err=%v", p, err)
				}
			} else if !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("ожидалась ошибка валидации: %v", err)
			}
		})
	}

	dishTests := []struct {
		name   string
		reason domain.ReportReason
		ok     bool
	}{
		{"дубль блюда", domain.ReportDuplicate, true},
		{"неверные данные блюда", domain.ReportWrongInfo, true},
		{"неуместный отзыв блюда", domain.ReportInappropriate, true},
		{"закрылось недопустимо для блюда", domain.ReportClosed, false},
		{"пустая причина блюда", "", false},
	}
	for _, tt := range dishTests {
		t.Run("dish_"+tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, _, err := New(repo).ReportDish(t.Context(), 1, 7, tt.reason)
			if tt.ok != (err == nil) {
				t.Fatalf("ошибка %v", err)
			}
			if !tt.ok && !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("ожидалась валидация: %v", err)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantQuery  string
		wantPlaces int
		wantDishes int
		ok         bool
	}{
		{name: "на русском", query: "  Мимино ", wantQuery: "Мимино", wantPlaces: 1, ok: true},
		{name: "на грузинском", query: "შაურმა", wantQuery: "შაურმა", wantPlaces: 1, wantDishes: 1, ok: true},
		{name: "на английском", query: "cheese", wantQuery: "cheese", wantDishes: 1, ok: true},
		{name: "пустой запрос", query: "   ", ok: false},
		{name: "длинный запрос", query: strings.Repeat("а", maxNameLen+1), ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{
				lastCityID: 7,
				places: []domain.Place{
					{ID: 1, CityID: 7, Name: "Мимино"},
					{ID: 2, CityID: 7, Name: "გლდანის შაურმა"},
				},
				dishes: []domain.Dish{
					{ID: 10, PlaceID: 1, CityID: 7, Name: "Cheese Shawarma"},
					{ID: 11, PlaceID: 2, CityID: 7, Name: "საფირმო შაურმა"},
				},
			}
			places, dishes, err := New(repo).Search(t.Context(), 5, tt.query)
			if tt.ok != (err == nil) {
				t.Fatalf("ошибка %v", err)
			}
			if !tt.ok {
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("ожидалась ошибка валидации: %v", err)
				}
				return
			}
			if repo.searchQuery != tt.wantQuery || repo.searchCityID != 7 || len(places) != tt.wantPlaces || len(dishes) != tt.wantDishes {
				t.Fatalf("результат поиска: query=%q city=%d places=%d dishes=%d", repo.searchQuery, repo.searchCityID, len(places), len(dishes))
			}
		})
	}
}

func (f *fakeRepo) Nearby(_ context.Context, _ domain.Point, radiusM int, prior domain.RankPrior, _ int) ([]domain.Place, error) {
	f.nearbyRadii = append(f.nearbyRadii, radiusM)
	f.prior = prior
	var out []domain.Place
	for _, p := range f.places {
		if p.Distance <= radiusM {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeRepo) NearbyPlacesPage(_ context.Context, _ domain.Point, _, _ bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error) {
	f.nearbyRadii = append(f.nearbyRadii, radiusM)
	f.prior = prior
	return slicePage(f.places, offset, limit)
}

func (f *fakeRepo) NearbyDishesPage(_ context.Context, _ domain.Point, _ bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error) {
	f.nearbyRadii = append(f.nearbyRadii, radiusM)
	f.prior = prior
	return slicePage(f.dishes, offset, limit)
}

func (f *fakeRepo) CityPlacesPage(_ context.Context, _ int64, _, _ bool, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error) {
	f.prior = prior
	return slicePage(f.places, offset, limit)
}

func (f *fakeRepo) CityDishesPage(_ context.Context, _ int64, _ bool, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error) {
	f.prior = prior
	return slicePage(f.dishes, offset, limit)
}

func slicePage[T any](items []T, offset, limit int) ([]T, int, error) {
	if offset < 0 || offset >= len(items) {
		return nil, 0, nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], len(items), nil
}

func ptr(v int64) *int64 { return &v }

func (f *fakeRepo) CitiesPage(_ context.Context, _ string, offset, limit int) ([]domain.CityStat, int, error) {
	return slicePage(f.cities, offset, limit)
}

func TestCitiesPage(t *testing.T) {
	repo := &fakeRepo{}
	for i := 1; i <= 23; i++ {
		repo.cities = append(repo.cities, domain.CityStat{City: domain.City{ID: int64(i)}})
	}
	svc := New(repo)
	for _, tt := range []struct {
		name     string
		page     int
		size     int
		wantLen  int
		wantPage int
		wantErr  bool
	}{
		{name: "первые 20", page: 0, size: 20, wantLen: 20},
		{name: "хвост второй страницы", page: 1, size: 20, wantLen: 3, wantPage: 1},
		{name: "за пределами к последней", page: 9, size: 5, wantLen: 3, wantPage: 4},
		{name: "нулевой размер", page: 0, size: 0, wantErr: true},
		{name: "размер больше лимита", page: 0, size: ListLimit + 1, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			items, page, total, err := svc.CitiesPage(t.Context(), tt.page, tt.size)
			if tt.wantErr {
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("ожидалась ошибка проверки: %v", err)
				}
				return
			}
			if err != nil || len(items) != tt.wantLen || page != tt.wantPage || total != 23 {
				t.Fatalf("страница %d: %d из %d, %v", page, len(items), total, err)
			}
		})
	}
}

func TestPagedLists(t *testing.T) {
	repo := &fakeRepo{}
	for i := 1; i <= 7; i++ {
		repo.places = append(repo.places, domain.Place{ID: int64(i), CityID: 7, Name: "Место"})
	}
	repo.dishes = []domain.Dish{
		{ID: 10, PlaceID: 1, CityID: 7, Name: "Классика"},
		{ID: 11, PlaceID: 1, CityID: 7, Name: "Острая"},
	}
	svc := New(repo)

	cityTests := []struct {
		name     string
		cityID   int64
		page     int
		wantLen  int
		wantPage int
		wantTot  int
		ok       bool
	}{
		{"первая страница", 7, 0, 5, 0, 7, true},
		{"вторая страница", 7, 1, 2, 1, 7, true},
		{"за пределами возвращается к последней", 7, 9, 2, 1, 7, true},
		{"отрицательная страница к нулевой", 7, -2, 5, 0, 7, true},
		{"некорректный город", 0, 0, 0, 0, 0, false},
	}
	for _, tt := range cityTests {
		t.Run(tt.name, func(t *testing.T) {
			items, gotPage, gotTot, err := svc.CityPlacesPage(t.Context(), tt.cityID, false, false, tt.page)
			if tt.ok != (err == nil) {
				t.Fatalf("ошибка %v", err)
			}
			if !tt.ok {
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("ожидалась валидация: %v", err)
				}
				return
			}
			if len(items) != tt.wantLen || gotPage != tt.wantPage || gotTot != tt.wantTot {
				t.Fatalf("получено len=%d page=%d total=%d, ожидалось %d/%d/%d", len(items), gotPage, gotTot, tt.wantLen, tt.wantPage, tt.wantTot)
			}
		})
	}

	if _, _, _, err := svc.NearbyPlacesPage(t.Context(), domain.Point{Lat: 95, Lon: 0}, false, false, false, 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация координат: %v", err)
	}
	dishes, gotPage, gotTot, err := svc.NearbyDishesPage(t.Context(), domain.Point{Lat: 41.7, Lon: 44.8}, true, true, 3)
	if err != nil || len(dishes) != 2 || gotPage != 0 || gotTot != 2 || repo.nearbyRadii[len(repo.nearbyRadii)-1] != nearbyExtendedRadiusM {
		t.Fatalf("блюда рядом с возвратом к первой странице: len=%d page=%d total=%d radii=%v err=%v", len(dishes), gotPage, gotTot, repo.nearbyRadii, err)
	}
	cityDishes, gotPage, gotTot, err := svc.CityDishesPage(t.Context(), 7, true, 0)
	if err != nil || len(cityDishes) != 2 || gotPage != 0 || gotTot != 2 || repo.prior != (domain.RankPrior{Weight: 3, Score: 40}) {
		t.Fatalf("блюда города: len=%d page=%d total=%d prior=%+v err=%v", len(cityDishes), gotPage, gotTot, repo.prior, err)
	}
}

func TestNearbyFallbackRadius(t *testing.T) {
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	tests := []struct {
		name                         string
		point                        domain.Point
		distance, wantLen, wantCalls int
		extended                     bool
		err                          error
	}{
		{"в трёх километрах", pt, 800, 1, 1, false, nil},
		{"в десяти километрах", pt, 5500, 1, 2, true, nil},
		{"ничего рядом", pt, 15000, 0, 2, false, nil},
		{"невалидная точка", domain.Point{Lat: 91}, 800, 0, 0, false, domain.ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{places: []domain.Place{{ID: 1, Distance: tt.distance}}}
			got, extended, err := New(repo).Nearby(t.Context(), tt.point)
			if !errors.Is(err, tt.err) || len(got) != tt.wantLen || extended != tt.extended || len(repo.nearbyRadii) != tt.wantCalls {
				t.Fatalf("Nearby: места=%v расширение=%v радиусы=%v ошибка=%v", got, extended, repo.nearbyRadii, err)
			}
		})
	}
}

func TestSavedPlaces(t *testing.T) {
	repo := &fakeRepo{places: []domain.Place{{ID: 5, CityID: 7, Name: "Мимино"}}}
	svc := New(repo)
	if _, err := svc.ToggleSavedPlace(t.Context(), 0, 5); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация пользователя: %v", err)
	}
	if _, err := svc.SavedPlaces(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация в SavedPlaces: %v", err)
	}
	saved, err := svc.ToggleSavedPlace(t.Context(), 10, 5)
	if err != nil || !saved {
		t.Fatalf("добавление в сохранённые: saved=%v err=%v", saved, err)
	}
	if ok, err := svc.IsPlaceSaved(t.Context(), 10, 5); err != nil || !ok {
		t.Fatalf("проверка сохранения: ok=%v err=%v", ok, err)
	}
	items, err := svc.SavedPlaces(t.Context(), 10)
	if err != nil || len(items) != 1 || items[0].ID != 5 {
		t.Fatalf("список сохранённых: %+v, %v", items, err)
	}
	saved, err = svc.ToggleSavedPlace(t.Context(), 10, 5)
	if err != nil || saved {
		t.Fatalf("удаление из сохранённых: saved=%v err=%v", saved, err)
	}
	if _, err := svc.UserRatings(t.Context(), 0); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("ожидалась валидация в UserRatings: %v", err)
	}
	repo.userRatings = []domain.UserRating{{Place: true, ID: 5, Name: "Мимино", Context: "Тбилиси", Score: 48}}
	ratings, err := svc.UserRatings(t.Context(), 10)
	if err != nil || len(ratings) != 1 || ratings[0].Score != 48 {
		t.Fatalf("оценки пользователя: %+v, %v", ratings, err)
	}
}

func TestInlineSearch(t *testing.T) {
	pt := domain.Point{Lat: 41.7, Lon: 44.8}
	tests := []struct {
		name       string
		query      string
		loc        *domain.Point
		places     []domain.Place
		dishes     []domain.Dish
		lastCityID int64
		wantPlaces int
		wantDishes int
		wantCityID int64
	}{
		{
			name:       "пустой запрос без гео возвращает топ с приоритетом города",
			query:      "   ",
			places:     []domain.Place{{ID: 1, CityID: 7, Name: "Мимино"}},
			lastCityID: 7,
			wantPlaces: 1,
			wantCityID: 7,
		},
		{
			name:       "пустой запрос с гео ищет рядом",
			query:      "",
			loc:        &pt,
			places:     []domain.Place{{ID: 2, CityID: 7, Name: "Рядом", Distance: 400}},
			wantPlaces: 1,
		},
		{
			name:       "текстовый запрос ищет заведения и блюда",
			query:      "  Шаурма  ",
			places:     []domain.Place{{ID: 3, CityID: 9, Name: "Шаурма №1"}},
			dishes:     []domain.Dish{{ID: 4, PlaceID: 3, Name: "Шаурма сырная"}},
			lastCityID: 9,
			wantPlaces: 1,
			wantDishes: 1,
			wantCityID: 9,
		},
		{
			name:       "слишком длинный запрос обрезается без ошибки",
			query:      strings.Repeat("ш", 150),
			lastCityID: 5,
			wantCityID: 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{places: tt.places, dishes: tt.dishes, lastCityID: tt.lastCityID}
			places, dishes, err := New(repo).InlineSearch(t.Context(), 10, tt.query, tt.loc)
			if err != nil || len(places) != tt.wantPlaces || len(dishes) != tt.wantDishes || repo.searchCityID != tt.wantCityID {
				t.Fatalf("InlineSearch: places=%d dishes=%d cityID=%d err=%v", len(places), len(dishes), repo.searchCityID, err)
			}
		})
	}
}

func TestPrepareDish(t *testing.T) {
	repo := &fakeRepo{
		dishes: []domain.Dish{{ID: 12, PlaceID: 1, Name: "Шаурма классическая"}},
	}
	svc := New(repo)

	tests := []struct {
		name      string
		placeID   int64
		input     string
		wantClean string
		wantDupID int64
		wantErr   error
	}{
		{name: "пустое название", placeID: 1, input: "   ", wantErr: domain.ErrNameEmpty},
		{name: "слишком длинное название", placeID: 1, input: strings.Repeat("ш", maxNameLen+1), wantErr: domain.ErrNameTooLong},
		{name: "дубль без учёта регистра", placeID: 1, input: "  шаурма КЛАССИЧЕСКАЯ ", wantClean: "шаурма КЛАССИЧЕСКАЯ", wantDupID: 12},
		{name: "новое блюдо", placeID: 1, input: "  Сырная  ", wantClean: "Сырная"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clean, dup, err := svc.PrepareDish(t.Context(), tt.placeID, tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, domain.ErrValidation) || !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || clean != tt.wantClean {
				t.Fatalf("PrepareDish: clean=%q err=%v", clean, err)
			}
			if tt.wantDupID == 0 && dup != nil {
				t.Fatalf("не ожидался дубль: %+v", dup)
			}
			if tt.wantDupID != 0 && (dup == nil || dup.ID != tt.wantDupID) {
				t.Fatalf("ожидался дубль %d, получено %+v", tt.wantDupID, dup)
			}
		})
	}
}

func TestUpdateDishPrice(t *testing.T) {
	tests := []struct {
		name      string
		userID    int64
		dishID    int64
		price     string
		wantMinor int64
		wantErr   error
	}{
		{name: "пустой пользователь", userID: 0, dishID: 1, price: "12.50", wantErr: domain.ErrValidation},
		{name: "некорректное блюдо", userID: 7, dishID: 0, price: "12.50", wantErr: domain.ErrValidation},
		{name: "прочерк запрещён при обновлении", userID: 7, dishID: 1, price: "-", wantErr: domain.ErrPriceFormat},
		{name: "корректная цена", userID: 7, dishID: 1, price: "15.50", wantMinor: 1550},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			err := New(repo).UpdateDishPrice(t.Context(), tt.userID, tt.dishID, tt.price)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || repo.updatedPrice == nil || repo.updatedPrice.Minor != tt.wantMinor || repo.updatedBy != tt.userID {
				t.Fatalf("UpdateDishPrice: price=%+v by=%d err=%v", repo.updatedPrice, repo.updatedBy, err)
			}
		})
	}
}

func TestDeleteOwnRating(t *testing.T) {
	tests := []struct {
		name       string
		userID, id int64
		wantErr    bool
	}{
		{name: "своя оценка", userID: 7, id: 3},
		{name: "пустой пользователь", userID: 0, id: 3, wantErr: true},
		{name: "пустая цель", userID: 7, id: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := New(repo)
			for _, remove := range []func(context.Context, int64, int64) error{svc.DeletePlaceRating, svc.DeleteDishRating, svc.DeleteDish} {
				err := remove(t.Context(), tt.userID, tt.id)
				if tt.wantErr != errors.Is(err, domain.ErrValidation) || (!tt.wantErr && err != nil) {
					t.Fatalf("ошибка: %v", err)
				}
			}
			want := [][2]int64{{tt.id, tt.userID}, {tt.id, tt.userID}, {tt.id, tt.userID}}
			if tt.wantErr {
				want = nil
			}
			if !slices.Equal(repo.deleted, want) {
				t.Fatalf("удалено в хранилище: %v, ожидалось %v", repo.deleted, want)
			}
		})
	}
}

func TestRatingReminders(t *testing.T) {
	tbilisi := time.FixedZone("Asia/Tbilisi", 4*60*60)
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 11, day, hour, minute, 0, 0, tbilisi) }
	tests := []struct {
		name        string
		now, due    time.Time
		morning     bool
		userID, id  int64
		repoErr     error
		wantErr     error
		wantNoWrite bool
	}{
		{name: "днём через два часа", now: at(15, 14, 30), due: at(15, 16, 30), userID: 7, id: 3},
		{name: "последняя минута до тихих часов", now: at(15, 19, 59), due: at(15, 21, 59), userID: 7, id: 3},
		{name: "вечером переносится на утро", now: at(15, 20, 0), due: at(16, 10, 0), morning: true, userID: 7, id: 3},
		{name: "ночью переносится на то же утро", now: at(15, 1, 15), due: at(15, 10, 0), morning: true, userID: 7, id: 3},
		{name: "ранним утром ждёт конца тихих часов", now: at(15, 7, 59), due: at(15, 10, 0), morning: true, userID: 7, id: 3},
		{name: "утром после тихих часов", now: at(15, 8, 0), due: at(15, 10, 0), userID: 7, id: 3},
		{name: "пустой пользователь", now: at(15, 14, 0), userID: 0, id: 3, wantErr: domain.ErrValidation, wantNoWrite: true},
		{name: "пустое заведение", now: at(15, 14, 0), userID: 7, id: 0, wantErr: domain.ErrValidation, wantNoWrite: true},
		{name: "заведение скрыто", now: at(15, 14, 0), due: at(15, 16, 0), userID: 7, id: 3, repoErr: domain.ErrNotFound, wantErr: domain.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{reminderErr: tt.repoErr}
			svc := New(repo)
			svc.now = func() time.Time { return tt.now }
			morning, err := svc.SetRatingReminder(t.Context(), tt.userID, tt.id)
			if !errors.Is(err, tt.wantErr) || (tt.wantErr == nil && err != nil) {
				t.Fatalf("ошибка: %v, ожидалась %v", err, tt.wantErr)
			}
			if tt.wantNoWrite != repo.reminderDue.IsZero() || (!tt.wantNoWrite && !repo.reminderDue.Equal(tt.due)) {
				t.Fatalf("время напоминания: %v, ожидалось %v", repo.reminderDue, tt.due)
			}
			if morning != tt.morning {
				t.Fatalf("перенос на утро: %v, ожидалось %v", morning, tt.morning)
			}
			if err := svc.CancelRatingReminder(t.Context(), tt.userID, tt.id); tt.wantNoWrite != errors.Is(err, domain.ErrValidation) || tt.wantNoWrite != (len(repo.deleted) == 0) {
				t.Fatalf("отмена напоминания: %v, обращения к хранилищу: %v", err, repo.deleted)
			}
		})
	}
	repo := &fakeRepo{redirectedID: 9}
	svc := New(repo)
	if err := svc.CancelRatingReminder(t.Context(), 7, 3); err != nil || len(repo.deleted) != 2 || repo.deleted[0] != [2]int64{7, 3} || repo.deleted[1] != [2]int64{7, 9} {
		t.Fatalf("отмена после слияния дублей: %v, обращения: %+v", err, repo.deleted)
	}
	dueTests := []struct {
		name  string
		now   time.Time
		quiet bool
	}{
		{name: "днём", now: at(15, 16, 30)},
		{name: "первая минута после тихих часов", now: at(15, 10, 0)},
		{name: "последняя минута до тихих часов", now: at(15, 21, 59)},
		{name: "начало тихих часов", now: at(15, 22, 0), quiet: true},
		{name: "ночью после простоя", now: at(15, 3, 0), quiet: true},
		{name: "последняя минута тихих часов", now: at(15, 9, 59), quiet: true},
	}
	for _, tt := range dueTests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := New(repo)
			svc.now = func() time.Time { return tt.now }
			due, err := svc.DueRatingReminders(t.Context())
			if tt.quiet {
				if err != nil || len(due) != 0 || repo.dueLimit != 0 {
					t.Fatalf("в тихие часы напоминания должны ждать в хранилище: %+v, %v, limit=%d", due, err, repo.dueLimit)
				}
				return
			}
			if err != nil || len(due) != 1 || due[0].Lang != domain.LangKA || !repo.dueNow.Equal(tt.now) || repo.dueLimit != reminderBatchLimit {
				t.Fatalf("выборка напоминаний: %+v, %v, now=%v, limit=%d", due, err, repo.dueNow, repo.dueLimit)
			}
		})
	}
}

func TestPickPlaceComparison(t *testing.T) {
	tests := []struct {
		name       string
		userID     int64
		items      []domain.UserRating
		exA, exB   int64
		wantA      int64
		wantB      int64
		wantOK     bool
		wantValErr bool
	}{
		{
			name:       "некорректный пользователь",
			userID:     0,
			wantValErr: true,
		},
		{
			name:   "меньше двух мест",
			userID: 1,
			items:  []domain.UserRating{{Place: true, ID: 1, Score: 45}},
			wantOK: false,
		},
		{
			name:   "единственная пара не считается другой",
			userID: 1,
			items: []domain.UserRating{
				{Place: true, ID: 1, Score: 45},
				{Place: true, ID: 2, Score: 45},
			},
			exA:    1,
			exB:    2,
			wantOK: false,
		},
		{
			name:   "две далёкие оценки без пары",
			userID: 1,
			items: []domain.UserRating{
				{Place: true, ID: 1, Score: 10},
				{Place: true, ID: 2, Score: 50},
			},
		},
		{
			name:   "приоритет равным оценкам",
			userID: 1,
			items: []domain.UserRating{
				{Place: true, ID: 1, Score: 49},
				{Place: true, ID: 2, Score: 44},
				{Place: true, ID: 3, Score: 44},
			},
			wantA:  2,
			wantB:  3,
			wantOK: true,
		},
		{
			name:   "исключение предыдущей пары и ближайшая разница",
			userID: 1,
			items: []domain.UserRating{
				{Place: true, ID: 1, Score: 45},
				{Place: true, ID: 2, Score: 45},
				{Place: true, ID: 3, Score: 44},
			},
			exA:    3,
			exB:    2,
			wantA:  1,
			wantB:  2,
			wantOK: true,
		},
		{
			name:   "прокрутка нескольких ничьих без повторения предыдущей пары",
			userID: 1,
			items: []domain.UserRating{
				{Place: true, ID: 1, Score: 40},
				{Place: true, ID: 2, Score: 40},
				{Place: true, ID: 3, Score: 40},
			},
			exA:    1,
			exB:    2,
			wantA:  1,
			wantB:  3,
			wantOK: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{placeRatings: tt.items}
			a, b, ok, err := New(repo).PickPlaceComparison(t.Context(), tt.userID, tt.exA, tt.exB)
			if tt.wantValErr {
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("ожидалась ошибка валидации: %v", err)
				}
				return
			}
			if err != nil || ok != tt.wantOK {
				t.Fatalf("PickPlaceComparison: ok=%v err=%v", ok, err)
			}
			if ok && (a.ID != tt.wantA || b.ID != tt.wantB) {
				t.Fatalf("выбрана пара (%d, %d), ожидалась (%d, %d)", a.ID, b.ID, tt.wantA, tt.wantB)
			}
		})
	}
}

func TestApplyPlaceComparison(t *testing.T) {
	tests := []struct {
		name              string
		userID, wID, lID  int64
		scoreW, scoreL    domain.Score
		dailyRatings      int
		wantScoreW, wantL domain.Score
		wantErr           error
	}{
		{name: "ничья в середине", userID: 7, wID: 1, lID: 2, scoreW: 40, scoreL: 40, dailyRatings: dailyRatingLimit, wantScoreW: 41, wantL: 39},
		{name: "ничья на потолке 5.0", userID: 7, wID: 1, lID: 2, scoreW: 50, scoreL: 50, wantScoreW: 50, wantL: 49},
		{name: "ничья на полу 1.0", userID: 7, wID: 1, lID: 2, scoreW: 10, scoreL: 10, wantScoreW: 11, wantL: 10},
		{name: "разница больше 0,1", userID: 7, wID: 1, lID: 2, scoreW: 42, scoreL: 45, wantErr: domain.ErrComparisonStale},
		{name: "победа меньшей оценки у потолка", userID: 7, wID: 1, lID: 2, scoreW: 49, scoreL: 50, wantScoreW: 50, wantL: 49},
		{name: "победа меньшей оценки у пола", userID: 7, wID: 1, lID: 2, scoreW: 10, scoreL: 11, wantScoreW: 11, wantL: 10},
		{name: "одинаковые идентификаторы", userID: 7, wID: 1, lID: 1, scoreW: 40, scoreL: 40, wantErr: domain.ErrValidation},
		{name: "неоценённое заведение", userID: 7, wID: 1, lID: 99, scoreW: 40, scoreL: 40, wantErr: domain.ErrComparisonStale},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{
				dailyRatings: tt.dailyRatings,
				placeRatings: []domain.UserRating{
					{Place: true, ID: 1, Name: "Первая", Context: "Тбилиси", Score: tt.scoreW},
					{Place: true, ID: 2, Name: "Вторая", Context: "Тбилиси", Score: tt.scoreL},
				},
			}
			version := domain.ComparisonVersion(repo.placeRatings[0], repo.placeRatings[1])
			svc := New(repo)
			w, l, err := svc.ApplyPlaceComparison(t.Context(), tt.userID, tt.wID, tt.lID, version)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || w.Score != tt.wantScoreW || l.Score != tt.wantL || w.Score <= l.Score {
				t.Fatalf("результат сравнения: w=%+v l=%+v err=%v", w, l, err)
			}
			if repo.dailyRatings != tt.dailyRatings {
				t.Fatalf("дневной лимит не должен расходоваться при сравнении: было %d, стало %d", tt.dailyRatings, repo.dailyRatings)
			}
			if _, _, err := svc.ApplyPlaceComparison(t.Context(), tt.userID, tt.wID, tt.lID, version); !errors.Is(err, domain.ErrComparisonStale) {
				t.Fatalf("старая кнопка должна быть недействительной: %v", err)
			}
		})
	}

	mergedRepo := &fakeRepo{
		redirectedID: 2,
		placeRatings: []domain.UserRating{
			{Place: true, ID: 1, Name: "Первая", Context: "Тбилиси", Score: 40},
			{Place: true, ID: 2, Name: "Вторая", Context: "Тбилиси", Score: 40},
			{Place: true, ID: 3, Name: "Третья", Context: "Тбилиси", Score: 40},
		},
	}
	svc := New(mergedRepo)
	if a, b, ok, err := svc.PickPlaceComparison(t.Context(), 7, 1, 77); err != nil || !ok || (a.ID == 1 && b.ID == 2) {
		t.Fatalf("ожидалось исключение объединённого дубля (1, 77->2): (%d, %d) ok=%v err=%v", a.ID, b.ID, ok, err)
	}
	original := domain.UserRating{ID: 77, Score: 40}
	version := domain.ComparisonVersion(mergedRepo.placeRatings[0], original)
	if _, _, err := svc.ApplyPlaceComparison(t.Context(), 7, 1, 77, version); !errors.Is(err, domain.ErrComparisonStale) {
		t.Fatalf("после объединения дубля старая пара должна устареть: %v", err)
	}
}

func TestPickPlacePivot(t *testing.T) {
	items := []domain.UserRating{
		{Place: true, ID: 1, Name: "Слабая", Score: 25},
		{Place: true, ID: 2, Name: "Средняя", Score: 34},
		{Place: true, ID: 3, Name: "Топ", Score: 48},
	}
	tests := []struct {
		name      string
		userID    int64
		targetID  int64
		low, high domain.Score
		wantID    int64
		wantOK    bool
		wantErr   error
	}{
		{name: "весь диапазон выбирает ближайшую к 3.0 и пропускает цель", userID: 1, targetID: 2, low: 10, high: 50, wantID: 1, wantOK: true},
		{name: "весь диапазон для нового места выбирает 3.4", userID: 1, targetID: 9, low: 10, high: 50, wantID: 2, wantOK: true},
		{name: "верхняя половина выбирает 4.8", userID: 1, targetID: 9, low: 35, high: 50, wantID: 3, wantOK: true},
		{name: "пустой поддиапазон", userID: 1, targetID: 9, low: 36, high: 47, wantOK: false},
		{name: "некорректные границы", userID: 1, targetID: 9, low: 45, high: 40, wantErr: domain.ErrValidation},
		{name: "пустой пользователь", userID: 0, targetID: 9, low: 10, high: 50, wantErr: domain.ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{placeRatings: items}
			got, ok, err := New(repo).PickPlacePivot(t.Context(), tt.userID, tt.targetID, tt.low, tt.high)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || ok != tt.wantOK || (ok && got.ID != tt.wantID) {
				t.Fatalf("PickPlacePivot: got=%+v ok=%v err=%v", got, ok, err)
			}
		})
	}
}

func TestUserPlaceScores(t *testing.T) {
	repoErr := errors.New("db failure")
	tests := []struct {
		name    string
		userID  int64
		scores  map[int64]domain.Score
		repoErr error
		wantErr error
	}{
		{name: "возвращает оценки пользователя", userID: 7, scores: map[int64]domain.Score{1: 40, 2: 50}},
		{name: "пустой пользователь", userID: 0, wantErr: domain.ErrValidation},
		{name: "отрицательный пользователь", userID: -5, wantErr: domain.ErrValidation},
		{name: "ошибка репозитория", userID: 7, repoErr: repoErr, wantErr: repoErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{userPlaceScores: tt.scores, userPlaceScoresErr: tt.repoErr}
			got, err := New(repo).UserPlaceScores(t.Context(), tt.userID)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ожидалась ошибка %v, получено %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if len(got) != len(tt.scores) {
				t.Fatalf("получено %v, ожидалось %v", got, tt.scores)
			}
			for id, score := range tt.scores {
				if got[id] != score {
					t.Fatalf("оценка для %d: %d, ожидалось %d", id, got[id], score)
				}
			}
		})
	}
}

func TestGeorgianPlaceAliases(t *testing.T) {
	tests := []struct {
		name      string
		inName    string
		inAliases []string
		want      []string
	}{
		{
			name:      "импорт OSM с грузинским именем и официальным name:en",
			inName:    "ფუდმენი",
			inAliases: []string{"Foodman"},
			want:      []string{"Foodman", "Pudmeni", "Пудмени"},
		},
		{
			name:   "ручное добавление грузинского заведения",
			inName: "შაურმა ბასა",
			want:   []string{"Shaurma Basa", "Шаурма Баса"},
		},
		{
			name:   "ручное добавление латинского заведения без дублей",
			inName: "Shawarma House",
			want:   []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := New(repo)
			if tt.inAliases != nil {
				_, err := svc.ImportOSM(t.Context(), domain.GeoCity{OSMType: "R", OSMID: 1, CountryCode: "GE", Name: "Тбилиси"}, []domain.OSMPlace{
					{OSMType: "N", OSMID: 1, Name: tt.inName, Aliases: tt.inAliases, Point: domain.Point{Lat: 41.7, Lon: 44.8}},
				})
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(repo.osmAliases, tt.want) {
					t.Fatalf("алиасы OSM: получено %v, ожидалось %v", repo.osmAliases, tt.want)
				}
				return
			}
			if _, err := svc.AddPlace(t.Context(), 1, 7, tt.inName, "", nil); err != nil {
				t.Fatal(err)
			}
			if len(repo.places) != 1 || !slices.Equal(repo.places[0].Aliases, tt.want) {
				t.Fatalf("алиасы AddPlace: получено %+v, ожидалось %v", repo.places, tt.want)
			}
		})
	}
}
