package domain

import (
	"errors"
	"time"
)

var (
	ErrNotFound           = errors.New("не найдено")
	ErrUnsupportedCountry = errors.New("страна пока не поддерживается")
	ErrGeoUnavailable     = errors.New("геокодер недоступен")
	ErrCityNotVisited     = errors.New("город не подтверждён геопозицией")
	ErrRateLimit          = errors.New("превышен дневной лимит оценок")
	ErrScoreRange         = errors.New("оценка должна быть числом от 1 до 5")
	ErrScoreStep          = errors.New("после запятой нужна одна цифра")
	ErrPriceFormat        = errors.New("цена должна быть числом, например 290 или 12.50")
	ErrNameEmpty          = errors.New("пустое название")
	ErrNameTooLong        = errors.New("название длиннее 100 символов")
	ErrAddressEmpty       = errors.New("пустой адрес")
	ErrAddressTooLong     = errors.New("адрес длиннее 200 символов")
	ErrQueryTooLong       = errors.New("запрос длиннее 100 символов")
	ErrDuplicateDish      = errors.New("такое блюдо уже есть")
	ErrReviewEmpty        = errors.New("напиши отзыв или отправь фото")
	ErrReviewTooLong      = errors.New("отзыв длиннее 300 символов")
	ErrInvalidPhoto       = errors.New("некорректное фото")
	ErrMergeSamePlace     = errors.New("выбери другое заведение для объединения")
	ErrInvalidReport      = errors.New("некорректная причина жалобы")
)

type ReportReason string

const (
	ReportClosed        ReportReason = "closed"
	ReportDuplicate     ReportReason = "duplicate"
	ReportWrongInfo     ReportReason = "wrong_info"
	ReportInappropriate ReportReason = "inappropriate"
)

type Point struct{ Lat, Lon float64 }

type GeoBounds struct {
	MinLat, MinLon, MaxLat, MaxLon float64
}

type GeoBias struct {
	CountryCode string
	Bounds      *GeoBounds
}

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
}

type OSMPlace struct {
	OSMType string
	OSMID   int64
	Name    string
	Address string
	Point   Point
}

type City struct {
	ID          int64
	Name        string
	CountryCode string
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
	Score       Score
	Text        string
	PhotoFileID string
}

type Place struct {
	ID          int64
	CityID      int64
	CityName    string
	Name        string
	Address     string
	Point       *Point
	Rating      Rating
	LastRatedAt *time.Time
	PioneerName string
	Distance    int
	OSMID       int64
	Reviews     []Review
}

type Dish struct {
	ID             int64
	PlaceID        int64
	PlaceName      string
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
	Rating Rating
}

type UserRating struct {
	Place   bool
	ID      int64
	Name    string
	Context string
	Score   Score
}
