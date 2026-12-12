package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound           = errors.New("не найдено")
	ErrUnsupportedCountry = errors.New("страна пока не поддерживается")
	ErrRateLimit          = errors.New("превышен дневной лимит оценок")
	ErrContributionLimit  = errors.New("превышен суточный лимит добавлений, правок и жалоб")
	ErrScoreRange         = errors.New("оценка должна быть числом от 1 до 5")
	ErrPriceFormat        = errors.New("цена должна быть числом, например 290 или 12.50")
	ErrNameEmpty          = errors.New("пустое название")
	ErrNameTooLong        = errors.New("название длиннее 100 символов")
	ErrAddressTooLong     = errors.New("адрес длиннее 200 символов")
	ErrNameTooLong120     = errors.New("название длиннее 120 символов")
	ErrQueryTooLong       = errors.New("запрос длиннее 100 символов")
	ErrCityNotFound       = errors.New("город не найден")
	ErrForeignContent     = errors.New("у заведения есть чужие оценки, отзывы, блюда или фото")
	ErrDuplicateDish      = errors.New("такое блюдо уже есть")
	ErrReviewEmpty        = errors.New("напиши отзыв или отправь фото")
	ErrReviewTooLong      = errors.New("отзыв длиннее 300 символов")
	ErrInvalidPhoto       = errors.New("некорректное фото")
	ErrMergeSamePlace     = errors.New("выбери другое заведение для объединения")
	ErrInvalidReport      = errors.New("некорректная причина жалобы")
	ErrYandexReviewsURL   = errors.New("некорректная ссылка на отзывы Яндекс Карт")
)

type ReportReason string

const (
	ReportClosed        ReportReason = "closed"
	ReportDuplicate     ReportReason = "duplicate"
	ReportWrongInfo     ReportReason = "wrong_info"
	ReportInappropriate ReportReason = "inappropriate"
)

type Point struct{ Lat, Lon float64 }

type Country struct {
	Code     string
	Name     string
	Currency string
	Digits   int
}

type GeoCity struct {
	OSMType     string
	OSMID       int64
	CountryCode string
	Name        string
	Aliases     []string
}

type OSMPlace struct {
	OSMType        string
	OSMID          int64
	Name           string
	Aliases        []string
	Address        string
	Point          Point
	ShawarmaTagged bool `json:"shawarma_tagged,omitempty"`
}

type City struct {
	ID           int64
	Name         string
	CountryCode  string
	HasMapPlaces bool
}

type Rating struct {
	Score Score
	Count int
}

type RankPrior struct {
	Weight int
	Score  Score
}

type Review struct {
	UserID      int64
	Author      string
	Badges      []Badge
	Score       Score
	Text        string
	PhotoFileID string
}

type Place struct {
	ID                int64
	CityID            int64
	CityName          string
	Name              string
	Aliases           []string
	Address           string
	YandexReviewsURL  string
	Point             *Point
	Rating            Rating
	FirstRatedAt      *time.Time
	LastRatedAt       *time.Time
	PioneerName       string
	PioneerBadges     []Badge
	Distance          int
	OSMID             int64
	OSMShawarmaTagged bool
	CreatedBy         int64
	Reviews           []Review
}

func (p Place) NeedsShawarmaConfirmation() bool {
	return p.OSMID > 0 && !p.OSMShawarmaTagged && p.FirstRatedAt == nil
}

type Dish struct {
	ID             int64
	PlaceID        int64
	CreatedBy      int64
	PlaceName      string
	PlaceAliases   []string
	CityID         int64
	CityName       string
	Name           string
	Price          *Money
	PriceUpdatedAt *time.Time
	Rating         Rating
	LastRatedAt    *time.Time
	Distance       int
	Reviews        []Review
}

type CityStat struct {
	City
	Places int
}

type RatingReminder struct {
	UserID    int64
	Lang      Lang
	PlaceID   int64
	PlaceName string
}

type UserRating struct {
	Place     bool
	ID        int64
	PlaceID   int64
	Name      string
	Aliases   []string
	Context   string
	City      string
	Score     Score
	UpdatedAt time.Time
}

type MatchStats struct {
	Likes    int             `json:"likes"`
	Dislikes int             `json:"dislikes"`
	Ratings  int             `json:"ratings"`
	ByDay    []MatchDayStats `json:"by_day,omitempty"`
}
type MatchDayStats struct {
	Day      string `json:"day"`
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
	Ratings  int    `json:"ratings"`
}

type PlaceLikeRank struct {
	PlaceID  int64  `json:"place_id"`
	Name     string `json:"name"`
	CityName string `json:"city_name,omitempty"`
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
}

type PlaceLikeCounts struct {
	Likes    int
	Dislikes int
}
