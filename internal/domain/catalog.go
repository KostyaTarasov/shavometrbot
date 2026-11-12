package domain

import "errors"

var (
	ErrNotFound           = errors.New("не найдено")
	ErrUnsupportedCountry = errors.New("страна пока не поддерживается")
	ErrGeoUnavailable     = errors.New("геокодер недоступен")
	ErrCityNotVisited     = errors.New("город не подтверждён геопозицией")
	ErrRateLimit          = errors.New("превышен дневной лимит оценок")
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

type Place struct {
	ID       int64
	CityID   int64
	CityName string
	Name     string
	Address  string
	Point    *Point
	Rating   Rating
	Distance int
}

type Dish struct {
	ID        int64
	PlaceID   int64
	PlaceName string
	CityID    int64
	CityName  string
	Name      string
	Price     *Money
	Rating    Rating
}

type CityStat struct {
	City
	Places int
	Rating Rating
}
