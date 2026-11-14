package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	ListPageSize                               = 5
	ListLimit                                  = 20
	MinTrustedRatings                          = 3
	bayesianPriorScore            domain.Score = 40
	maxNameLen                                 = 100
	maxAddressLen                              = 200
	maxReviewLen                               = 300
	maxPhotoIDLen                              = 256
	nearbyRadiusM                              = 3000
	nearbyExtendedRadiusM                      = 10000
	duplicateRadiusM                           = 150
	searchLimit                                = 10
	inlineLimit                                = 15
	similarLimit                               = 5
	reviewLimit                                = 3
	dailyRatingLimit                           = 20
	closedReportAutoHideThreshold              = 2
)

func defaultPrior() domain.RankPrior {
	return domain.RankPrior{Weight: MinTrustedRatings, Score: bayesianPriorScore}
}

type Repository interface {
	UpsertCity(context.Context, domain.GeoCity, time.Time) (domain.City, error)
	PlaceCountry(ctx context.Context, placeID int64) (domain.Country, error)
	AddPlace(ctx context.Context, p domain.Place, userID int64, now time.Time) (int64, error)
	UpsertOSMPlace(ctx context.Context, cityID int64, item domain.OSMPlace, now time.Time) (bool, error)
	Place(ctx context.Context, id int64) (domain.Place, error)
	Dishes(ctx context.Context, placeID int64, prior domain.RankPrior) ([]domain.Dish, error)
	FindDishByName(ctx context.Context, placeID int64, name string) (*domain.Dish, error)
	Dish(ctx context.Context, id int64) (domain.Dish, error)
	AddDish(ctx context.Context, d domain.Dish, userID int64, now time.Time) (int64, error)
	UpdateDishPrice(ctx context.Context, dishID int64, price domain.Money, userID int64, now time.Time) error
	RatePlace(ctx context.Context, placeID, userID int64, s domain.Score, since time.Time, dailyLimit int, now time.Time) error
	RateDish(ctx context.Context, dishID, userID int64, s domain.Score, since time.Time, dailyLimit int, now time.Time) error
	SavePlaceReview(ctx context.Context, placeID, userID int64, review, photoFileID string, now time.Time) error
	SaveDishReview(ctx context.Context, dishID, userID int64, review, photoFileID string, now time.Time) error
	PlaceReviews(ctx context.Context, placeID int64, limit int) ([]domain.Review, error)
	DishReviews(ctx context.Context, dishID int64, limit int) ([]domain.Review, error)
	HidePlaceReview(ctx context.Context, placeID, userID int64, now time.Time) error
	HideDishReview(ctx context.Context, dishID, userID int64, now time.Time) error
	Nearby(ctx context.Context, p domain.Point, radiusM int, prior domain.RankPrior, limit int) ([]domain.Place, error)
	NearbyPlacesPage(ctx context.Context, p domain.Point, byRating bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error)
	NearbyDishesPage(ctx context.Context, p domain.Point, byRating bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error)
	SimilarPlaces(ctx context.Context, cityID int64, name string, p *domain.Point, radiusM, limit int) ([]domain.Place, error)
	Cities(ctx context.Context, limit int) ([]domain.CityStat, error)
	City(ctx context.Context, id int64) (domain.City, error)
	CitySearchBias(ctx context.Context, cityID int64) (domain.GeoBias, error)
	TopPlaces(ctx context.Context, cityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	TopRatedPlaces(ctx context.Context, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	CityPlacesPage(ctx context.Context, cityID int64, byCount bool, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error)
	CityDishesPage(ctx context.Context, cityID int64, byCount bool, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error)
	HidePlace(ctx context.Context, placeID int64, now time.Time) error
	UnhidePlace(ctx context.Context, placeID int64) error
	HideDish(ctx context.Context, dishID int64, now time.Time) error
	MergePlace(ctx context.Context, targetID, duplicateID int64, now time.Time) error
	VisitCity(ctx context.Context, userID, cityID int64, now time.Time) error
	HasVisitedCity(ctx context.Context, userID, cityID int64) (bool, error)
	LastVisitedCity(ctx context.Context, userID int64) (int64, error)
	SearchPlaces(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	SearchDishes(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Dish, error)
	ToggleSavedPlace(ctx context.Context, userID, placeID int64, now time.Time) (bool, error)
	IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error)
	SavedPlaces(ctx context.Context, userID int64, limit int) ([]domain.Place, error)
	PlacePioneer(ctx context.Context, placeID int64) (string, error)
	UserPlaceScore(ctx context.Context, placeID, userID int64) (domain.Score, error)
	UserDishScore(ctx context.Context, dishID, userID int64) (domain.Score, error)
	UserRatings(ctx context.Context, userID int64, limit int) ([]domain.UserRating, error)
	DailyRatings(ctx context.Context, userID int64, since time.Time) (int, error)
	ReportPlace(ctx context.Context, userID, placeID int64, reason domain.ReportReason, autoHideThreshold int, now time.Time) (bool, error)
	ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason, now time.Time) error
}

type Geocoder interface {
	Reverse(context.Context, domain.Point) (domain.GeoCity, error)
	Search(ctx context.Context, query string, bias domain.GeoBias) (domain.Point, error)
}

type Service struct {
	repo Repository
	geo  Geocoder
	now  func() time.Time
}

func New(repo Repository, geo Geocoder) *Service {
	return &Service{repo: repo, geo: geo, now: time.Now}
}

func (s *Service) Locate(ctx context.Context, p domain.Point) (domain.City, error) {
	if err := validatePoint(p); err != nil {
		return domain.City{}, err
	}
	gc, err := s.geo.Reverse(ctx, p)
	if err != nil {
		return domain.City{}, geoError("определение города", err)
	}
	return s.repo.UpsertCity(ctx, gc, s.now())
}

func validatePoint(p domain.Point) error {
	if p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
		return fmt.Errorf("%w: некорректные координаты", domain.ErrValidation)
	}
	return nil
}

func (s *Service) LocateUser(ctx context.Context, userID int64, p domain.Point) (domain.City, error) {
	c, err := s.Locate(ctx, p)
	if err != nil {
		return domain.City{}, err
	}
	if userID > 0 {
		if err := s.repo.VisitCity(ctx, userID, c.ID, s.now()); err != nil {
			return domain.City{}, err
		}
	}
	return c, nil
}

func (s *Service) FindAddress(ctx context.Context, userID int64, address string) (domain.Point, domain.City, error) {
	address, err := text(address, maxAddressLen, domain.ErrAddressEmpty, domain.ErrAddressTooLong)
	if err != nil {
		return domain.Point{}, domain.City{}, err
	}
	cityID, err := s.preferredCity(ctx, userID)
	if err != nil {
		return domain.Point{}, domain.City{}, err
	}
	var bias domain.GeoBias
	if cityID > 0 {
		bias, err = s.repo.CitySearchBias(ctx, cityID)
		if err != nil {
			return domain.Point{}, domain.City{}, err
		}
	}
	p, err := s.geo.Search(ctx, address, bias)
	if err != nil {
		return domain.Point{}, domain.City{}, geoError("поиск адреса", err)
	}
	c, err := s.Locate(ctx, p)
	return p, c, err
}

func (s *Service) Nearby(ctx context.Context, userID int64, p domain.Point) ([]domain.Place, bool, string, error) {
	if err := validatePoint(p); err != nil {
		return nil, false, "", err
	}
	prior := defaultPrior()
	places, err := s.repo.Nearby(ctx, p, nearbyRadiusM, prior, ListLimit)
	if err != nil {
		return nil, false, "", err
	}
	extended := false
	if len(places) == 0 {
		places, err = s.repo.Nearby(ctx, p, nearbyExtendedRadiusM, prior, ListLimit)
		if err != nil {
			return nil, false, "", err
		}
		extended = len(places) > 0
	}
	if userID <= 0 {
		return places, extended, "", nil
	}
	c, geoErr := s.LocateUser(ctx, userID, p)
	if geoErr == nil {
		return places, extended, c.Name, nil
	}
	if errors.Is(geoErr, domain.ErrGeoUnavailable) || errors.Is(geoErr, domain.ErrNotFound) || (len(places) > 0 && errors.Is(geoErr, domain.ErrUnsupportedCountry)) {
		return places, extended, "", nil
	}
	return nil, false, "", geoErr
}

func nearbyRadius(extended bool) int {
	if extended {
		return nearbyExtendedRadiusM
	}
	return nearbyRadiusM
}

func (s *Service) NearbyPlacesPage(ctx context.Context, p domain.Point, extended, byRating bool, page int) ([]domain.Place, int, int, error) {
	if err := validatePoint(p); err != nil {
		return nil, 0, 0, err
	}
	radius := nearbyRadius(extended)
	prior := defaultPrior()
	return fetchPage(page, func(offset, limit int) ([]domain.Place, int, error) {
		return s.repo.NearbyPlacesPage(ctx, p, byRating, radius, prior, offset, limit)
	})
}

func (s *Service) NearbyDishesPage(ctx context.Context, p domain.Point, extended, byRating bool, page int) ([]domain.Dish, int, int, error) {
	if err := validatePoint(p); err != nil {
		return nil, 0, 0, err
	}
	radius := nearbyRadius(extended)
	prior := defaultPrior()
	return fetchPage(page, func(offset, limit int) ([]domain.Dish, int, error) {
		return s.repo.NearbyDishesPage(ctx, p, byRating, radius, prior, offset, limit)
	})
}

func (s *Service) preferredCity(ctx context.Context, userID int64) (int64, error) {
	if userID <= 0 {
		return 0, nil
	}
	return s.repo.LastVisitedCity(ctx, userID)
}

func (s *Service) Search(ctx context.Context, userID int64, query string) ([]domain.Place, []domain.Dish, error) {
	query, err := text(query, maxNameLen, domain.ErrNameEmpty, domain.ErrQueryTooLong)
	if err != nil {
		return nil, nil, err
	}
	cityID, err := s.preferredCity(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	prior := defaultPrior()
	places, err := s.repo.SearchPlaces(ctx, query, cityID, prior, searchLimit)
	if err != nil {
		return nil, nil, err
	}
	dishes, err := s.repo.SearchDishes(ctx, query, cityID, prior, searchLimit)
	if err != nil {
		return nil, nil, err
	}
	return places, dishes, nil
}

func (s *Service) InlineSearch(ctx context.Context, userID int64, query string, loc *domain.Point) ([]domain.Place, []domain.Dish, error) {
	query = strings.Join(strings.Fields(query), " ")
	if utf8.RuneCountInString(query) > maxNameLen {
		query = string([]rune(query)[:maxNameLen])
	}
	prior := defaultPrior()
	if query == "" {
		if loc != nil && validatePoint(*loc) == nil {
			places, _, _, err := s.Nearby(ctx, 0, *loc)
			if err != nil {
				return nil, nil, err
			}
			if len(places) > 0 {
				if len(places) > inlineLimit {
					places = places[:inlineLimit]
				}
				return places, nil, nil
			}
		}
		cityID, err := s.preferredCity(ctx, userID)
		if err != nil {
			return nil, nil, err
		}
		places, err := s.repo.TopRatedPlaces(ctx, cityID, prior, inlineLimit)
		return places, nil, err
	}
	cityID, err := s.preferredCity(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	places, err := s.repo.SearchPlaces(ctx, query, cityID, prior, searchLimit)
	if err != nil {
		return nil, nil, err
	}
	dishes, err := s.repo.SearchDishes(ctx, query, cityID, prior, searchLimit)
	if err != nil {
		return nil, nil, err
	}
	return places, dishes, nil
}

func (s *Service) AddPlace(ctx context.Context, userID, cityID int64, name, address string, p *domain.Point) (int64, error) {
	name, address, err := cleanPlaceInput(name, address)
	if err != nil {
		return 0, err
	}
	return s.repo.AddPlace(ctx, domain.Place{CityID: cityID, Name: name, Address: address, Point: p}, userID, s.now())
}

func (s *Service) SimilarPlaces(ctx context.Context, cityID int64, name, address string, p *domain.Point) ([]domain.Place, error) {
	name, _, err := cleanPlaceInput(name, address)
	if err != nil {
		return nil, err
	}
	return s.repo.SimilarPlaces(ctx, cityID, name, p, duplicateRadiusM, similarLimit)
}

func cleanPlaceInput(name, address string) (string, string, error) {
	name, err := text(name, maxNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong)
	if err != nil {
		return "", "", err
	}
	address = strings.TrimSpace(address)
	if utf8.RuneCountInString(address) > maxAddressLen {
		return "", "", domain.ValidationError(domain.ErrAddressTooLong)
	}
	return name, address, nil
}

func (s *Service) ImportOSM(ctx context.Context, gc domain.GeoCity, items []domain.OSMPlace) (int, error) {
	city, err := s.repo.UpsertCity(ctx, gc, s.now())
	if err != nil {
		return 0, err
	}
	now := s.now()
	imported := 0
	for _, item := range items {
		name, err := text(item.Name, maxNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong)
		if err != nil {
			continue
		}
		item.Name = name
		item.Address = strings.TrimSpace(item.Address)
		if utf8.RuneCountInString(item.Address) > maxAddressLen {
			item.Address = ""
		}
		ok, err := s.repo.UpsertOSMPlace(ctx, city.ID, item, now)
		if err != nil {
			return imported, err
		}
		if ok {
			imported++
		}
	}
	return imported, nil
}

func (s *Service) PrepareDish(ctx context.Context, placeID int64, name string) (string, *domain.Dish, error) {
	if placeID <= 0 {
		return "", nil, fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	name, err := text(name, maxNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong)
	if err != nil {
		return "", nil, err
	}
	p, err := s.repo.Place(ctx, placeID)
	if err != nil {
		return "", nil, err
	}
	existing, err := s.repo.FindDishByName(ctx, p.ID, name)
	if err != nil {
		return "", nil, err
	}
	return name, existing, nil
}

func (s *Service) AddDish(ctx context.Context, userID, placeID int64, name, price string) (int64, error) {
	name, err := text(name, maxNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong)
	if err != nil {
		return 0, err
	}
	d := domain.Dish{PlaceID: placeID, Name: name}
	if price = strings.TrimSpace(price); price != "" && price != "-" {
		c, err := s.repo.PlaceCountry(ctx, placeID)
		if err != nil {
			return 0, err
		}
		m, err := domain.ParseMoney(price, c)
		if err != nil {
			return 0, err
		}
		d.Price = &m
	}
	return s.repo.AddDish(ctx, d, userID, s.now())
}

func (s *Service) UpdateDishPrice(ctx context.Context, userID, dishID int64, price string) error {
	if userID <= 0 {
		return fmt.Errorf("%w: пустой Telegram ID", domain.ErrValidation)
	}
	if dishID <= 0 {
		return fmt.Errorf("%w: некорректное блюдо", domain.ErrValidation)
	}
	d, err := s.repo.Dish(ctx, dishID)
	if err != nil {
		return err
	}
	c, err := s.repo.PlaceCountry(ctx, d.PlaceID)
	if err != nil {
		return err
	}
	m, err := domain.ParseMoney(strings.TrimSpace(price), c)
	if err != nil {
		return err
	}
	return s.repo.UpdateDishPrice(ctx, d.ID, m, userID, s.now())
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func (s *Service) CanRate(ctx context.Context, userID, cityID int64) error {
	visited, err := s.repo.HasVisitedCity(ctx, userID, cityID)
	if err != nil {
		return err
	}
	if !visited {
		return domain.ErrCityNotVisited
	}
	count, err := s.repo.DailyRatings(ctx, userID, startOfDay(s.now()))
	if err != nil {
		return err
	}
	if count >= dailyRatingLimit {
		return domain.ErrRateLimit
	}
	return nil
}

func (s *Service) RatePlace(ctx context.Context, userID, placeID int64, score domain.Score) error {
	if score < domain.MinScore || score > domain.MaxScore {
		return domain.ValidationError(domain.ErrScoreRange)
	}
	p, err := s.repo.Place(ctx, placeID)
	if err != nil {
		return err
	}
	visited, err := s.repo.HasVisitedCity(ctx, userID, p.CityID)
	if err != nil {
		return err
	}
	if !visited {
		return domain.ErrCityNotVisited
	}
	now := s.now()
	return s.repo.RatePlace(ctx, placeID, userID, score, startOfDay(now), dailyRatingLimit, now)
}

func (s *Service) RateDish(ctx context.Context, userID, dishID int64, score domain.Score) error {
	if score < domain.MinScore || score > domain.MaxScore {
		return domain.ValidationError(domain.ErrScoreRange)
	}
	d, err := s.repo.Dish(ctx, dishID)
	if err != nil {
		return err
	}
	visited, err := s.repo.HasVisitedCity(ctx, userID, d.CityID)
	if err != nil {
		return err
	}
	if !visited {
		return domain.ErrCityNotVisited
	}
	now := s.now()
	return s.repo.RateDish(ctx, dishID, userID, score, startOfDay(now), dailyRatingLimit, now)
}

func (s *Service) ReportPlace(ctx context.Context, userID, placeID int64, reason domain.ReportReason) (domain.Place, bool, error) {
	if userID <= 0 || placeID <= 0 {
		return domain.Place{}, false, fmt.Errorf("%w: некорректная жалоба", domain.ErrValidation)
	}
	if err := validateReportReason(reason, true); err != nil {
		return domain.Place{}, false, err
	}
	p, err := s.repo.Place(ctx, placeID)
	if err != nil {
		return domain.Place{}, false, err
	}
	autoHidden, err := s.repo.ReportPlace(ctx, userID, p.ID, reason, closedReportAutoHideThreshold, s.now())
	if err != nil {
		return domain.Place{}, false, err
	}
	return p, autoHidden, nil
}

func (s *Service) ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason) (domain.Dish, error) {
	if userID <= 0 || dishID <= 0 {
		return domain.Dish{}, fmt.Errorf("%w: некорректная жалоба", domain.ErrValidation)
	}
	if err := validateReportReason(reason, false); err != nil {
		return domain.Dish{}, err
	}
	d, err := s.repo.Dish(ctx, dishID)
	if err != nil {
		return domain.Dish{}, err
	}
	if err := s.repo.ReportDish(ctx, userID, d.ID, reason, s.now()); err != nil {
		return domain.Dish{}, err
	}
	return d, nil
}

func validateReportReason(reason domain.ReportReason, place bool) error {
	switch reason {
	case domain.ReportClosed:
		if place {
			return nil
		}
	case domain.ReportDuplicate, domain.ReportWrongInfo, domain.ReportInappropriate:
		return nil
	}
	return domain.ValidationError(domain.ErrInvalidReport)
}

func (s *Service) SavePlaceReview(ctx context.Context, userID, placeID int64, review, photoFileID string) error {
	review, photoFileID, err := cleanReview(review, photoFileID)
	if err != nil {
		return err
	}
	return s.repo.SavePlaceReview(ctx, placeID, userID, review, photoFileID, s.now())
}

func (s *Service) SaveDishReview(ctx context.Context, userID, dishID int64, review, photoFileID string) error {
	review, photoFileID, err := cleanReview(review, photoFileID)
	if err != nil {
		return err
	}
	return s.repo.SaveDishReview(ctx, dishID, userID, review, photoFileID, s.now())
}

func (s *Service) HidePlaceReview(ctx context.Context, placeID, userID int64) error {
	if placeID <= 0 || userID <= 0 {
		return fmt.Errorf("%w: некорректный отзыв", domain.ErrValidation)
	}
	return s.repo.HidePlaceReview(ctx, placeID, userID, s.now())
}

func (s *Service) HideDishReview(ctx context.Context, dishID, userID int64) error {
	if dishID <= 0 || userID <= 0 {
		return fmt.Errorf("%w: некорректный отзыв", domain.ErrValidation)
	}
	return s.repo.HideDishReview(ctx, dishID, userID, s.now())
}

func (s *Service) Place(ctx context.Context, id int64) (domain.Place, []domain.Dish, error) {
	p, err := s.repo.Place(ctx, id)
	if err != nil {
		return domain.Place{}, nil, err
	}
	dishes, err := s.repo.Dishes(ctx, p.ID, defaultPrior())
	if err != nil {
		return domain.Place{}, nil, err
	}
	p.Reviews, err = s.repo.PlaceReviews(ctx, p.ID, reviewLimit)
	if err != nil {
		return domain.Place{}, nil, err
	}
	p.PioneerName, err = s.repo.PlacePioneer(ctx, p.ID)
	if err != nil {
		return domain.Place{}, nil, err
	}
	return p, dishes, nil
}

func (s *Service) Dish(ctx context.Context, id int64) (domain.Dish, error) {
	d, err := s.repo.Dish(ctx, id)
	if err != nil {
		return domain.Dish{}, err
	}
	d.Reviews, err = s.repo.DishReviews(ctx, id, reviewLimit)
	return d, err
}

func (s *Service) Cities(ctx context.Context) ([]domain.CityStat, error) {
	return s.repo.Cities(ctx, ListLimit)
}

func (s *Service) City(ctx context.Context, id int64) (domain.City, error) {
	if id <= 0 {
		return domain.City{}, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	return s.repo.City(ctx, id)
}

func (s *Service) CityTop(ctx context.Context, cityID int64) (domain.City, []domain.Place, error) {
	c, err := s.repo.City(ctx, cityID)
	if err != nil {
		return domain.City{}, nil, err
	}
	places, err := s.repo.TopPlaces(ctx, cityID, defaultPrior(), ListLimit)
	return c, places, err
}

func (s *Service) CityPlacesPage(ctx context.Context, cityID int64, byCount bool, page int) ([]domain.Place, int, int, error) {
	if cityID <= 0 {
		return nil, 0, 0, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	prior := defaultPrior()
	return fetchPage(page, func(offset, limit int) ([]domain.Place, int, error) {
		return s.repo.CityPlacesPage(ctx, cityID, byCount, prior, offset, limit)
	})
}

func (s *Service) CityDishesPage(ctx context.Context, cityID int64, byCount bool, page int) ([]domain.Dish, int, int, error) {
	if cityID <= 0 {
		return nil, 0, 0, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	prior := defaultPrior()
	return fetchPage(page, func(offset, limit int) ([]domain.Dish, int, error) {
		return s.repo.CityDishesPage(ctx, cityID, byCount, prior, offset, limit)
	})
}

func fetchPage[T any](page int, load func(offset, limit int) ([]T, int, error)) ([]T, int, int, error) {
	if page < 0 {
		page = 0
	}
	items, total, err := load(page*ListPageSize, ListPageSize)
	if err != nil || len(items) > 0 || page == 0 {
		return items, page, total, err
	}
	items, total, err = load(0, ListPageSize)
	if err != nil || total == 0 {
		return nil, 0, 0, err
	}
	last := (total - 1) / ListPageSize
	if last == 0 {
		return items, 0, total, nil
	}
	items, total, err = load(last*ListPageSize, ListPageSize)
	return items, last, total, err
}

func (s *Service) HidePlace(ctx context.Context, placeID int64) error {
	if placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.HidePlace(ctx, placeID, s.now())
}

func (s *Service) UnhidePlace(ctx context.Context, placeID int64) error {
	if placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.UnhidePlace(ctx, placeID)
}

func (s *Service) HideDish(ctx context.Context, dishID int64) error {
	if dishID <= 0 {
		return fmt.Errorf("%w: некорректное блюдо", domain.ErrValidation)
	}
	return s.repo.HideDish(ctx, dishID, s.now())
}

func (s *Service) MergePlace(ctx context.Context, targetID, duplicateID int64) error {
	if targetID <= 0 || duplicateID <= 0 || targetID == duplicateID {
		return domain.ValidationError(domain.ErrMergeSamePlace)
	}
	return s.repo.MergePlace(ctx, targetID, duplicateID, s.now())
}

func (s *Service) ToggleSavedPlace(ctx context.Context, userID, placeID int64) (bool, error) {
	if userID <= 0 || placeID <= 0 {
		return false, fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.ToggleSavedPlace(ctx, userID, placeID, s.now())
}

func (s *Service) IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error) {
	if userID <= 0 || placeID <= 0 {
		return false, nil
	}
	return s.repo.IsPlaceSaved(ctx, userID, placeID)
}

func (s *Service) SavedPlaces(ctx context.Context, userID int64) ([]domain.Place, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	return s.repo.SavedPlaces(ctx, userID, ListLimit)
}

func (s *Service) UserRatings(ctx context.Context, userID int64) ([]domain.UserRating, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	return s.repo.UserRatings(ctx, userID, ListLimit)
}

func (s *Service) UserPlaceScore(ctx context.Context, userID, placeID int64) (domain.Score, error) {
	if userID <= 0 || placeID <= 0 {
		return 0, nil
	}
	return s.repo.UserPlaceScore(ctx, placeID, userID)
}

func (s *Service) UserDishScore(ctx context.Context, userID, dishID int64) (domain.Score, error) {
	if userID <= 0 || dishID <= 0 {
		return 0, nil
	}
	return s.repo.UserDishScore(ctx, dishID, userID)
}

func geoError(op string, err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("%s: %w", op, err)
	}
	return fmt.Errorf("%s: %w: %w", op, domain.ErrGeoUnavailable, err)
}

func text(s string, limit int, emptyErr, longErr error) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	if n == 0 {
		return "", domain.ValidationError(emptyErr)
	}
	if n > limit {
		return "", domain.ValidationError(longErr)
	}
	return s, nil
}

func cleanReview(review, photoFileID string) (string, string, error) {
	review = strings.Join(strings.Fields(review), " ")
	photoFileID = strings.TrimSpace(photoFileID)
	if utf8.RuneCountInString(review) > maxReviewLen {
		return "", "", domain.ValidationError(domain.ErrReviewTooLong)
	}
	if len(photoFileID) > maxPhotoIDLen {
		return "", "", domain.ValidationError(domain.ErrInvalidPhoto)
	}
	if review == "" && photoFileID == "" {
		return "", "", domain.ValidationError(domain.ErrReviewEmpty)
	}
	return review, photoFileID, nil
}
