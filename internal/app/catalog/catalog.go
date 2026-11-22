package catalog

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	ListPageSize                         = 5
	ListLimit                            = 20
	MinTrustedRatings                    = 3
	bayesianPriorScore      domain.Score = 40
	maxNameLen                           = 100
	maxAddressLen                        = 200
	maxReviewLen                         = 300
	maxPhotoIDLen                        = 256
	nearbyRadiusM                        = 3000
	nearbyExtendedRadiusM                = 10000
	duplicateRadiusM                     = 150
	searchLimit                          = 10
	inlineLimit                          = 15
	similarLimit                         = 5
	reviewLimit                          = 3
	reminderDelay                        = 2 * time.Hour
	reminderQuietFromHour                = 22
	reminderQuietToHour                  = 10
	reminderBatchLimit                   = 30
	dailyRatingLimit                     = 20
	dailyContributionLimit               = 30
	ratingLimitWindow                    = 24 * time.Hour
	randomRatedDefaultLimit              = 20
	randomRatedMaxLimit                  = 50
	maxDiscoverExclude                   = 1000
	maxPlaceEditNameLen                  = 120
)

func defaultPrior() domain.RankPrior {
	return domain.RankPrior{Weight: MinTrustedRatings, Score: bayesianPriorScore}
}

type Repository interface {
	UpsertCity(context.Context, domain.GeoCity, time.Time) (domain.City, error)
	PlaceCountry(ctx context.Context, placeID int64) (domain.Country, error)
	AddPlace(ctx context.Context, p domain.Place, userID int64, now time.Time) (int64, error)
	SetYandexReviewsURL(ctx context.Context, userID, placeID int64, link string) error
	UpsertOSMPlace(ctx context.Context, cityID int64, item domain.OSMPlace, now time.Time) (bool, error)
	Place(ctx context.Context, id int64) (domain.Place, error)
	Dishes(ctx context.Context, placeID int64, prior domain.RankPrior) ([]domain.Dish, error)
	FindDishByName(ctx context.Context, placeID int64, name string) (*domain.Dish, error)
	Dish(ctx context.Context, id int64) (domain.Dish, error)
	AddDish(ctx context.Context, d domain.Dish, userID int64, now time.Time) (int64, error)
	UpdateDishPrice(ctx context.Context, dishID int64, price domain.Money, userID int64, now time.Time) error
	RatePlace(ctx context.Context, placeID, userID int64, s domain.Score, since time.Time, dailyLimit int, now time.Time) error
	RateDish(ctx context.Context, dishID, userID int64, s domain.Score, since time.Time, dailyLimit int, now time.Time) error
	SavePlaceReview(ctx context.Context, placeID, userID int64, review, photoFileID string, clearPhoto bool, now time.Time) (bool, error)
	SaveDishReview(ctx context.Context, dishID, userID int64, review, photoFileID string, clearPhoto bool, now time.Time) (bool, error)
	PlaceReviews(ctx context.Context, placeID int64, limit int) ([]domain.Review, error)
	DishReviews(ctx context.Context, dishID int64, limit int) ([]domain.Review, error)
	HidePlaceReview(ctx context.Context, placeID, userID int64, now time.Time) error
	HideDishReview(ctx context.Context, dishID, userID int64, now time.Time) error
	DeletePlaceRating(ctx context.Context, placeID, userID int64) error
	DeleteDishRating(ctx context.Context, dishID, userID int64) error
	DeleteDish(ctx context.Context, dishID, userID int64) error
	Nearby(ctx context.Context, p domain.Point, radiusM int, prior domain.RankPrior, limit int) ([]domain.Place, error)
	NearbyPlacesPage(ctx context.Context, p domain.Point, byRating, confirmedOnly bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error)
	NearbyDishesPage(ctx context.Context, p domain.Point, byRating bool, radiusM int, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error)
	SimilarPlaces(ctx context.Context, cityID int64, name string, p *domain.Point, radiusM, limit int) ([]domain.Place, error)
	CitiesPage(ctx context.Context, query string, offset, limit int) ([]domain.CityStat, int, error)
	City(ctx context.Context, id int64) (domain.City, error)
	TopPlaces(ctx context.Context, cityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	CityMapPlaces(ctx context.Context, cityID int64, prior domain.RankPrior) ([]domain.Place, error)
	TopRatedPlaces(ctx context.Context, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	CityPlacesPage(ctx context.Context, cityID int64, byCount, confirmedOnly bool, prior domain.RankPrior, offset, limit int) ([]domain.Place, int, error)
	CityDishesPage(ctx context.Context, cityID int64, byCount bool, prior domain.RankPrior, offset, limit int) ([]domain.Dish, int, error)
	HidePlace(ctx context.Context, placeID int64, now time.Time) error
	UnhidePlace(ctx context.Context, placeID int64) error
	HideDish(ctx context.Context, dishID int64, now time.Time) error
	MergePlace(ctx context.Context, targetID, duplicateID int64, now time.Time) error
	PreferredCityID(ctx context.Context, userID int64) (int64, error)
	SetPreferredCity(ctx context.Context, userID, cityID int64) error
	SearchPlaces(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Place, error)
	SearchDishes(ctx context.Context, query string, preferredCityID int64, prior domain.RankPrior, limit int) ([]domain.Dish, error)
	ToggleSavedPlace(ctx context.Context, userID, placeID int64, now time.Time) (bool, error)
	SetPlaceLike(ctx context.Context, userID, placeID int64, value int8, now time.Time) error
	RemovePlaceLike(ctx context.Context, userID, placeID int64) error
	PlaceLikeValue(ctx context.Context, userID, placeID int64) (int8, bool, error)
	PlaceLikeCounts(ctx context.Context, placeID int64) (int, int, error)
	PlaceLikeCountsBulk(ctx context.Context, placeIDs []int64) (map[int64]domain.PlaceLikeCounts, error)
	PlaceLikeRanking(ctx context.Context, userID int64, global bool, cityID int64) ([]domain.PlaceLikeRank, error)
	IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error)
	SavedPlaces(ctx context.Context, userID int64, limit int) ([]domain.Place, error)
	SetRatingReminder(ctx context.Context, userID, placeID int64, dueAt time.Time) error
	CancelRatingReminder(ctx context.Context, userID, placeID int64) error
	TakeDueRatingReminders(ctx context.Context, now time.Time, limit int) ([]domain.RatingReminder, error)
	PlacePioneer(ctx context.Context, placeID int64) (string, []domain.Badge, error)
	UserPlaceScore(ctx context.Context, placeID, userID int64) (domain.Score, error)
	UserPlaceScores(ctx context.Context, userID int64) (map[int64]domain.Score, error)
	UserPlaceDishScores(ctx context.Context, userID, placeID int64) (map[int64]domain.Score, error)
	UserDishScore(ctx context.Context, dishID, userID int64) (domain.Score, error)
	UserRatings(ctx context.Context, userID int64, limit int) ([]domain.UserRating, error)
	SavedPlaceIDs(ctx context.Context, userID int64, ids []int64) (map[int64]bool, error)
	RandomRatedPlaces(ctx context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error)
	UserMatchStats(ctx context.Context, userID int64) (domain.MatchStats, error)
	GlobalMatchStats(ctx context.Context) (domain.MatchStats, error)
	UpdatePlace(ctx context.Context, placeID, userID int64, name, address *string, cityID *int64, point *domain.Point) error
	DeletePlace(ctx context.Context, placeID, userID int64) error
	HasForeignPlaceContent(ctx context.Context, placeID, authorID int64) (bool, error)
	PhotoExists(ctx context.Context, fileID string) (bool, error)
	DailyRatings(ctx context.Context, userID int64, since time.Time) (int, error)
	DailyContributions(ctx context.Context, userID int64, since time.Time) (int, error)
	ReportPlace(ctx context.Context, userID, placeID int64, reason domain.ReportReason, since, now time.Time) (bool, error)
	ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason, since, now time.Time) (bool, error)
}

type Geocoder interface {
	Search(ctx context.Context, address string) (domain.Point, error)
}

type Service struct {
	repo     Repository
	geocoder Geocoder
	now      func() time.Time
}

func New(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) WithGeocoder(g Geocoder) *Service {
	s.geocoder = g
	return s
}

func validatePoint(p domain.Point) error {
	if math.IsNaN(p.Lat) || math.IsNaN(p.Lon) || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 {
		return fmt.Errorf("%w: некорректные координаты", domain.ErrValidation)
	}
	return nil
}

func (s *Service) Nearby(ctx context.Context, p domain.Point) ([]domain.Place, bool, error) {
	if err := validatePoint(p); err != nil {
		return nil, false, err
	}
	prior := defaultPrior()
	places, err := s.repo.Nearby(ctx, p, nearbyRadiusM, prior, ListLimit)
	if err != nil {
		return nil, false, err
	}
	extended := false
	if len(places) == 0 {
		places, err = s.repo.Nearby(ctx, p, nearbyExtendedRadiusM, prior, ListLimit)
		if err != nil {
			return nil, false, err
		}
		extended = len(places) > 0
	}
	return places, extended, nil
}

func nearbyRadius(extended bool) int {
	if extended {
		return nearbyExtendedRadiusM
	}
	return nearbyRadiusM
}

func (s *Service) NearbyPlacesPage(ctx context.Context, p domain.Point, extended, byRating, confirmedOnly bool, page int) ([]domain.Place, int, int, error) {
	if err := validatePoint(p); err != nil {
		return nil, 0, 0, err
	}
	radius := nearbyRadius(extended)
	prior := defaultPrior()
	return fetchPage(page, ListPageSize, func(offset, limit int) ([]domain.Place, int, error) {
		return s.repo.NearbyPlacesPage(ctx, p, byRating, confirmedOnly, radius, prior, offset, limit)
	})
}

func (s *Service) NearbyDishesPage(ctx context.Context, p domain.Point, extended, byRating bool, page int) ([]domain.Dish, int, int, error) {
	if err := validatePoint(p); err != nil {
		return nil, 0, 0, err
	}
	radius := nearbyRadius(extended)
	prior := defaultPrior()
	return fetchPage(page, ListPageSize, func(offset, limit int) ([]domain.Dish, int, error) {
		return s.repo.NearbyDishesPage(ctx, p, byRating, radius, prior, offset, limit)
	})
}

func (s *Service) preferredCity(ctx context.Context, userID int64) (int64, error) {
	if userID <= 0 {
		return 0, nil
	}
	return s.repo.PreferredCityID(ctx, userID)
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
			places, _, err := s.Nearby(ctx, *loc)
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

func (s *Service) PreferredCity(ctx context.Context, userID int64) (domain.City, error) {
	id, err := s.preferredCity(ctx, userID)
	if err != nil || id == 0 {
		return domain.City{}, err
	}
	return s.repo.City(ctx, id)
}

func (s *Service) SetPreferredCity(ctx context.Context, userID, cityID int64) error {
	if userID <= 0 || cityID <= 0 {
		return fmt.Errorf("%w: некорректный пользователь или город", domain.ErrValidation)
	}
	return s.repo.SetPreferredCity(ctx, userID, cityID)
}

func (s *Service) AddPlace(ctx context.Context, userID, cityID int64, name, address string, p *domain.Point) (int64, error) {
	if p != nil {
		if err := validatePoint(*p); err != nil {
			return 0, err
		}
	}
	name, address, err := cleanPlaceInput(name, address)
	if err != nil {
		return 0, err
	}
	if err := s.canContribute(ctx, userID); err != nil {
		return 0, err
	}
	if p == nil && address != "" && s.geocoder != nil {
		if point, err := s.geocoder.Search(ctx, address); err == nil && validatePoint(point) == nil {
			p = &point
		}
	}
	aliases := domain.TransliterateAliases(name, nil, maxNameLen)
	return s.repo.AddPlace(ctx, domain.Place{CityID: cityID, Name: name, Aliases: aliases, Address: address, Point: p}, userID, s.now())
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
	gc.Aliases = cleanOSMAliases(gc.Name, gc.Aliases)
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
		item.Aliases = cleanOSMAliases(name, item.Aliases)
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

func cleanOSMAliases(name string, aliases []string) []string {
	var cleaned []string
	seen := map[string]bool{strings.ToLower(strings.Join(strings.Fields(name), " ")): true}
	for _, alias := range aliases {
		value, err := text(alias, maxNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong)
		if err != nil || !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
			continue
		}
		key := strings.ToLower(value)
		if !seen[key] {
			cleaned = append(cleaned, value)
			seen[key] = true
		}
	}
	return domain.TransliterateAliases(name, cleaned, maxNameLen)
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
	if err := s.canContribute(ctx, userID); err != nil {
		return 0, err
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
	if err := s.canContribute(ctx, userID); err != nil {
		return err
	}
	return s.repo.UpdateDishPrice(ctx, d.ID, m, userID, s.now())
}

func (s *Service) canContribute(ctx context.Context, userID int64) error {
	count, err := s.repo.DailyContributions(ctx, userID, s.now().Add(-ratingLimitWindow))
	if err != nil {
		return fmt.Errorf("подсчёт добавлений, правок и жалоб за сутки: %w", err)
	}
	if count >= dailyContributionLimit {
		return domain.ErrContributionLimit
	}
	return nil
}

func (s *Service) CanRate(ctx context.Context, userID int64) error {
	count, err := s.repo.DailyRatings(ctx, userID, s.now().Add(-ratingLimitWindow))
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
	now := s.now()
	return s.repo.RatePlace(ctx, placeID, userID, score, now.Add(-ratingLimitWindow), dailyRatingLimit, now)
}

func (s *Service) RateDish(ctx context.Context, userID, dishID int64, score domain.Score) error {
	if score < domain.MinScore || score > domain.MaxScore {
		return domain.ValidationError(domain.ErrScoreRange)
	}
	now := s.now()
	return s.repo.RateDish(ctx, dishID, userID, score, now.Add(-ratingLimitWindow), dailyRatingLimit, now)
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
	if err := s.canContribute(ctx, userID); err != nil {
		return domain.Place{}, false, err
	}
	now := s.now()
	fresh, err := s.repo.ReportPlace(ctx, userID, p.ID, reason, now.Add(-ratingLimitWindow), now)
	if err != nil {
		return domain.Place{}, false, err
	}
	return p, fresh, nil
}

func (s *Service) ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason) (domain.Dish, bool, error) {
	if userID <= 0 || dishID <= 0 {
		return domain.Dish{}, false, fmt.Errorf("%w: некорректная жалоба", domain.ErrValidation)
	}
	if err := validateReportReason(reason, false); err != nil {
		return domain.Dish{}, false, err
	}
	d, err := s.repo.Dish(ctx, dishID)
	if err != nil {
		return domain.Dish{}, false, err
	}
	if err := s.canContribute(ctx, userID); err != nil {
		return domain.Dish{}, false, err
	}
	now := s.now()
	fresh, err := s.repo.ReportDish(ctx, userID, d.ID, reason, now.Add(-ratingLimitWindow), now)
	if err != nil {
		return domain.Dish{}, false, err
	}
	return d, fresh, nil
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

func (s *Service) SavePlaceReview(ctx context.Context, userID, placeID int64, review, photoFileID string, clearPhoto bool) (bool, error) {
	review, photoFileID, err := s.prepareReview(ctx, userID, review, photoFileID, clearPhoto)
	if err != nil {
		return false, err
	}
	return s.repo.SavePlaceReview(ctx, placeID, userID, review, photoFileID, clearPhoto, s.now())
}

func (s *Service) SaveDishReview(ctx context.Context, userID, dishID int64, review, photoFileID string, clearPhoto bool) (bool, error) {
	review, photoFileID, err := s.prepareReview(ctx, userID, review, photoFileID, clearPhoto)
	if err != nil {
		return false, err
	}
	return s.repo.SaveDishReview(ctx, dishID, userID, review, photoFileID, clearPhoto, s.now())
}

func (s *Service) prepareReview(ctx context.Context, userID int64, review, photoFileID string, clearPhoto bool) (string, string, error) {
	review, photoFileID, err := cleanReview(review, photoFileID, clearPhoto)
	if err != nil {
		return "", "", err
	}
	if photoFileID != "" {
		if err := s.canContribute(ctx, userID); err != nil {
			return "", "", err
		}
	}
	return review, photoFileID, nil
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

func (s *Service) DeletePlaceRating(ctx context.Context, userID, placeID int64) error {
	if placeID <= 0 || userID <= 0 {
		return fmt.Errorf("%w: некорректная оценка", domain.ErrValidation)
	}
	return s.repo.DeletePlaceRating(ctx, placeID, userID)
}

func (s *Service) DeleteDishRating(ctx context.Context, userID, dishID int64) error {
	if dishID <= 0 || userID <= 0 {
		return fmt.Errorf("%w: некорректная оценка", domain.ErrValidation)
	}
	return s.repo.DeleteDishRating(ctx, dishID, userID)
}

func (s *Service) DeleteDish(ctx context.Context, userID, dishID int64) error {
	if dishID <= 0 || userID <= 0 {
		return fmt.Errorf("%w: некорректное блюдо", domain.ErrValidation)
	}
	return s.repo.DeleteDish(ctx, dishID, userID)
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
	p.PioneerName, p.PioneerBadges, err = s.repo.PlacePioneer(ctx, p.ID)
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

func (s *Service) CitiesPage(ctx context.Context, page, size int) ([]domain.CityStat, int, int, error) {
	if size <= 0 || size > ListLimit {
		return nil, 0, 0, fmt.Errorf("%w: некорректный размер страницы", domain.ErrValidation)
	}
	return fetchPage(page, size, func(offset, limit int) ([]domain.CityStat, int, error) {
		return s.repo.CitiesPage(ctx, "", offset, limit)
	})
}

func (s *Service) FindCities(ctx context.Context, query string) ([]domain.CityStat, error) {
	query, err := text(query, maxNameLen, domain.ErrNameEmpty, domain.ErrQueryTooLong)
	if err != nil {
		return nil, err
	}
	cities, _, err := s.repo.CitiesPage(ctx, query, 0, ListLimit)
	return cities, err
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

func (s *Service) CityMap(ctx context.Context, cityID int64) (domain.City, []domain.Place, error) {
	c, err := s.City(ctx, cityID)
	if err != nil {
		return domain.City{}, nil, err
	}
	places, err := s.repo.CityMapPlaces(ctx, cityID, defaultPrior())
	return c, places, err
}

func (s *Service) CityPlacesPage(ctx context.Context, cityID int64, byCount, confirmedOnly bool, page int) ([]domain.Place, int, int, error) {
	if cityID <= 0 {
		return nil, 0, 0, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	prior := defaultPrior()
	return fetchPage(page, ListPageSize, func(offset, limit int) ([]domain.Place, int, error) {
		return s.repo.CityPlacesPage(ctx, cityID, byCount, confirmedOnly, prior, offset, limit)
	})
}

func (s *Service) CityDishesPage(ctx context.Context, cityID int64, byCount bool, page int) ([]domain.Dish, int, int, error) {
	if cityID <= 0 {
		return nil, 0, 0, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	prior := defaultPrior()
	return fetchPage(page, ListPageSize, func(offset, limit int) ([]domain.Dish, int, error) {
		return s.repo.CityDishesPage(ctx, cityID, byCount, prior, offset, limit)
	})
}

func fetchPage[T any](page, size int, load func(offset, limit int) ([]T, int, error)) ([]T, int, int, error) {
	if page < 0 {
		page = 0
	}
	items, total, err := load(page*size, size)
	if err != nil || len(items) > 0 || page == 0 {
		return items, page, total, err
	}
	items, total, err = load(0, size)
	if err != nil || total == 0 {
		return nil, 0, 0, err
	}
	last := (total - 1) / size
	if last == 0 {
		return items, 0, total, nil
	}
	items, total, err = load(last*size, size)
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

func (s *Service) SetPlaceLike(ctx context.Context, userID, placeID int64, value int8) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	if value != 1 && value != -1 {
		return fmt.Errorf("%w: некорректное значение лайка", domain.ErrValidation)
	}
	if err := s.repo.SetPlaceLike(ctx, userID, placeID, value, s.now()); err != nil {
		return fmt.Errorf("сохранение лайка: %w", err)
	}
	return nil
}

func (s *Service) RemovePlaceLike(ctx context.Context, userID, placeID int64) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	if err := s.repo.RemovePlaceLike(ctx, userID, placeID); err != nil {
		return fmt.Errorf("удаление лайка: %w", err)
	}
	return nil
}

func (s *Service) PlaceLikeValue(ctx context.Context, userID, placeID int64) (int8, bool, error) {
	if userID <= 0 || placeID <= 0 {
		return 0, false, fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.PlaceLikeValue(ctx, userID, placeID)
}

func (s *Service) PlaceLikeCounts(ctx context.Context, placeID int64) (int, int, error) {
	if placeID <= 0 {
		return 0, 0, fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.PlaceLikeCounts(ctx, placeID)
}

func (s *Service) PlaceLikeCountsBulk(ctx context.Context, placeIDs []int64) (map[int64]domain.PlaceLikeCounts, error) {
	if len(placeIDs) == 0 {
		return nil, nil
	}
	return s.repo.PlaceLikeCountsBulk(ctx, placeIDs)
}

func (s *Service) PlaceLikeRanking(ctx context.Context, userID int64, global bool, cityID int64) ([]domain.PlaceLikeRank, error) {
	if !global && userID <= 0 {
		return nil, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	if cityID < 0 {
		return nil, fmt.Errorf("%w: некорректный город", domain.ErrValidation)
	}
	return s.repo.PlaceLikeRanking(ctx, userID, global, cityID)
}

func (s *Service) SetRatingReminder(ctx context.Context, userID, placeID int64) (bool, error) {
	if userID <= 0 || placeID <= 0 {
		return false, fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	dueAt, morning := reminderTime(s.now())
	if err := s.repo.SetRatingReminder(ctx, userID, placeID, dueAt); err != nil {
		return false, fmt.Errorf("сохранение напоминания об оценке: %w", err)
	}
	return morning, nil
}

func reminderTime(now time.Time) (time.Time, bool) {
	dueAt := now.Add(reminderDelay)
	if !reminderQuietTime(dueAt) {
		return dueAt, false
	}
	if dueAt.Hour() >= reminderQuietFromHour {
		dueAt = dueAt.AddDate(0, 0, 1)
	}
	return time.Date(dueAt.Year(), dueAt.Month(), dueAt.Day(), reminderQuietToHour, 0, 0, 0, dueAt.Location()), true
}

func reminderQuietTime(t time.Time) bool {
	return t.Hour() >= reminderQuietFromHour || t.Hour() < reminderQuietToHour
}

func (s *Service) CancelRatingReminder(ctx context.Context, userID, placeID int64) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	if err := s.repo.CancelRatingReminder(ctx, userID, placeID); err != nil {
		return fmt.Errorf("отмена напоминания об оценке: %w", err)
	}
	if p, err := s.repo.Place(ctx, placeID); err == nil && p.ID > 0 && p.ID != placeID {
		if err := s.repo.CancelRatingReminder(ctx, userID, p.ID); err != nil {
			return fmt.Errorf("отмена напоминания об оценке: %w", err)
		}
	}
	return nil
}

func (s *Service) DueRatingReminders(ctx context.Context) ([]domain.RatingReminder, error) {
	now := s.now()
	if reminderQuietTime(now) {
		return nil, nil
	}
	due, err := s.repo.TakeDueRatingReminders(ctx, now, reminderBatchLimit)
	if err != nil {
		return nil, fmt.Errorf("выборка напоминаний об оценке: %w", err)
	}
	return due, nil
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

func (s *Service) UserPlaceScores(ctx context.Context, userID int64) (map[int64]domain.Score, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	return s.repo.UserPlaceScores(ctx, userID)
}

func (s *Service) UserPlaceDishScores(ctx context.Context, userID, placeID int64) (map[int64]domain.Score, error) {
	if userID <= 0 || placeID <= 0 {
		return map[int64]domain.Score{}, nil
	}
	return s.repo.UserPlaceDishScores(ctx, userID, placeID)
}

func (s *Service) UserDishScore(ctx context.Context, userID, dishID int64) (domain.Score, error) {
	if userID <= 0 || dishID <= 0 {
		return 0, nil
	}
	return s.repo.UserDishScore(ctx, dishID, userID)
}

func (s *Service) RandomRatedPlaces(ctx context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	if limit <= 0 {
		limit = randomRatedDefaultLimit
	}
	if limit > randomRatedMaxLimit {
		limit = randomRatedMaxLimit
	}
	cleaned := make([]int64, 0, len(exclude))
	for _, id := range exclude {
		if id > 0 {
			cleaned = append(cleaned, id)
		}
	}
	if len(cleaned) > maxDiscoverExclude {
		return nil, fmt.Errorf("%w: слишком длинный список исключений", domain.ErrValidation)
	}
	return s.repo.RandomRatedPlaces(ctx, userID, cleaned, limit)
}

func (s *Service) UserMatchStats(ctx context.Context, userID int64) (domain.MatchStats, error) {
	if userID <= 0 {
		return domain.MatchStats{}, fmt.Errorf("%w: некорректный пользователь", domain.ErrValidation)
	}
	return s.repo.UserMatchStats(ctx, userID)
}

func (s *Service) GlobalMatchStats(ctx context.Context) (domain.MatchStats, error) {
	return s.repo.GlobalMatchStats(ctx)
}

type PlaceEdit struct {
	Name    *string
	Address *string
	CityID  *int64
	Lat     *float64
	Lon     *float64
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

func cleanReview(review, photoFileID string, clearPhoto bool) (string, string, error) {
	review = strings.Join(strings.Fields(review), " ")
	photoFileID = strings.TrimSpace(photoFileID)
	if utf8.RuneCountInString(review) > maxReviewLen {
		return "", "", domain.ValidationError(domain.ErrReviewTooLong)
	}
	if len(photoFileID) > maxPhotoIDLen {
		return "", "", domain.ValidationError(domain.ErrInvalidPhoto)
	}
	if review == "" && photoFileID == "" && !clearPhoto {
		return "", "", domain.ValidationError(domain.ErrReviewEmpty)
	}
	return review, photoFileID, nil
}

func (s *Service) SavedPlaceIDs(ctx context.Context, userID int64, ids []int64) (map[int64]bool, error) {
	if userID <= 0 || len(ids) == 0 {
		return map[int64]bool{}, nil
	}
	return s.repo.SavedPlaceIDs(ctx, userID, ids)
}

func (s *Service) HasForeignPlaceContent(ctx context.Context, placeID, userID int64) (bool, error) {
	if placeID <= 0 || userID <= 0 {
		return false, nil
	}
	return s.repo.HasForeignPlaceContent(ctx, placeID, userID)
}

func (s *Service) PhotoExists(ctx context.Context, fileID string) (bool, error) {
	fileID = strings.TrimSpace(fileID)
	if fileID == "" || len(fileID) > maxPhotoIDLen {
		return false, fmt.Errorf("%w: некорректный идентификатор фото", domain.ErrValidation)
	}
	return s.repo.PhotoExists(ctx, fileID)
}

func (s *Service) DeletePlace(ctx context.Context, userID, placeID int64) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	return s.repo.DeletePlace(ctx, placeID, userID)
}

func (s *Service) EditPlace(ctx context.Context, userID, placeID int64, edit PlaceEdit) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	name := edit.Name
	if name != nil {
		v, err := text(*name, maxPlaceEditNameLen, domain.ErrNameEmpty, domain.ErrNameTooLong120)
		if err != nil {
			return err
		}
		name = &v
	}
	address := edit.Address
	if address != nil {
		v := strings.TrimSpace(*address)
		if utf8.RuneCountInString(v) > maxAddressLen {
			return domain.ValidationError(domain.ErrAddressTooLong)
		}
		address = &v
	}
	cityID := edit.CityID
	if cityID != nil {
		if *cityID <= 0 {
			return fmt.Errorf("%w: некорректный город", domain.ErrValidation)
		}
		if _, err := s.repo.City(ctx, *cityID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ValidationError(domain.ErrCityNotFound)
			}
			return err
		}
	}
	var point *domain.Point
	if (edit.Lat == nil) != (edit.Lon == nil) {
		return fmt.Errorf("%w: координаты задаются парой", domain.ErrValidation)
	}
	if edit.Lat != nil {
		p := domain.Point{Lat: *edit.Lat, Lon: *edit.Lon}
		if err := validatePoint(p); err != nil {
			return err
		}
		point = &p
	}
	return s.repo.UpdatePlace(ctx, placeID, userID, name, address, cityID, point)
}
