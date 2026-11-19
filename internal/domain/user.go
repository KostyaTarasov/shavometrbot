package domain

import (
	"errors"
	"fmt"
	"strings"
)

var ErrValidation = errors.New("некорректные данные")

func ValidationError(err error) error {
	return fmt.Errorf("%w: %w", ErrValidation, err)
}

type Lang string

const (
	LangRU Lang = "ru"
	LangEN Lang = "en"
	LangKA Lang = "ka"
)

func ParseLang(code string) (Lang, error) {
	switch Lang(strings.ToLower(strings.TrimSpace(code))) {
	case LangRU:
		return LangRU, nil
	case LangEN:
		return LangEN, nil
	case LangKA:
		return LangKA, nil
	default:
		return "", fmt.Errorf("%w: неподдерживаемый язык", ErrValidation)
	}
}

func DetectLang(code string) Lang {
	code = strings.ToLower(strings.TrimSpace(code))
	switch {
	case code == "en" || strings.HasPrefix(code, "en-"):
		return LangEN
	case code == "ka" || strings.HasPrefix(code, "ka-"):
		return LangKA
	default:
		return LangRU
	}
}

type User struct {
	ID           int64
	Username     string
	FirstName    string
	LanguageCode string
}

type WidgetStatus int8

const (
	WidgetUnsupported WidgetStatus = -1
	WidgetUnknown     WidgetStatus = 0
	WidgetSupported   WidgetStatus = 1
)

type WidgetMode int8

const (
	WidgetModeOff  WidgetMode = -1
	WidgetModeAuto WidgetMode = 0
	WidgetModeOn   WidgetMode = 1
)

type WidgetAdminState struct {
	Mode           WidgetMode
	GlobalMode     WidgetMode
	WebAppVersion  string
	UnseenFallback bool
}

type Step string

const (
	StepNone            Step = ""
	StepPlaceWhere      Step = "place_where"
	StepPlaceName       Step = "place_name"
	StepConfirmPlace    Step = "confirm_place"
	StepDishName        Step = "dish_name"
	StepDishPrice       Step = "dish_price"
	StepDishPriceUpdate Step = "dish_price_update"
	StepPlaceCity       Step = "place_city"
	StepNearby          Step = "nearby"
	StepPlaceReview     Step = "place_review"
	StepDishReview      Step = "dish_review"
	StepYandexReviews   Step = "yandex_reviews"
)

type Dialog struct {
	Step      Step
	City      City
	Point     *Point
	Address   string
	PlaceName string
	TargetID  int64
	DishName  string
	DraftID   string
}

const (
	EventWidgetSent     = "widget_sent"
	EventWidgetSeen     = "widget_seen"
	EventWidgetFallback = "widget_fallback"
	EventRatingSaved    = "rating_saved"
	EventDeepLinkOpened = "deep_link_opened"
	EventInlineChosen   = "inline_chosen"
	EventCatalogSearch  = "catalog_search"
	EventCardOpened     = "card_opened"
	EventReviewPhoto    = "review_photo"
	EventDishPrice      = "dish_price_updated"
)

type UserStats struct {
	Total, New7, PreviousNew7                    int64
	ActiveToday, Active7, PreviousActive7        int64
	Retained7                                    int64
	Places7, Dishes7, Ratings7                   int64
	RatersTotal                                  int64
	TrustedPlaces                                int64
	CardUsers7, CardRaters7                      int64
	Searches7, EmptySearches7                    int64
	RatingsWidget7, RatingsButton7               int64
	WidgetsSent7, WidgetsSeen7, WidgetsFallback7 int64
	DeepLinks7, DeepLinksNew7                    int64
	InlineChosen7                                int64
	Sources                                      []SourceCount
}

type SourceCount struct {
	Name  string
	Users int64
}

type DeepLinkKind string

const (
	DeepLinkNone  DeepLinkKind = ""
	DeepLinkPlace DeepLinkKind = "p"
	DeepLinkDish  DeepLinkKind = "d"
	DeepLinkQR    DeepLinkKind = "q"
)

type DeepLink struct {
	Kind DeepLinkKind
	ID   int64
}

type Badge uint8

const (
	BadgePioneer Badge = iota
	BadgePhoto
	BadgeReviewer
	BadgeDishCritic
	BadgeTraveler
	BadgeMapper
	BadgeCount = 6
)

const (
	minBadgePioneer    = 1
	minBadgePhoto      = 1
	minBadgeReviewer   = 3
	minBadgeDishCritic = 5
	minBadgeTraveler   = 2
	minBadgeMapper     = 3
)

var authorRankMinRatings = [...]int{0, 5, 20, 50}

func (p AuthorProfile) Rank() (level, nextMinRatings int) {
	for i, minRatings := range authorRankMinRatings {
		if p.RatingsCount < minRatings {
			return level, minRatings
		}
		level = i
	}
	return level, 0
}

func (p AuthorProfile) Badges() []Badge {
	var out []Badge
	if p.PioneeredCount >= minBadgePioneer {
		out = append(out, BadgePioneer)
	}
	if p.PhotoReviewsCount >= minBadgePhoto {
		out = append(out, BadgePhoto)
	}
	if p.TextReviewsCount >= minBadgeReviewer {
		out = append(out, BadgeReviewer)
	}
	if p.DishRatingsCount >= minBadgeDishCritic {
		out = append(out, BadgeDishCritic)
	}
	if p.CitiesRatedCount >= minBadgeTraveler {
		out = append(out, BadgeTraveler)
	}
	if p.PlacesAdded >= minBadgeMapper {
		out = append(out, BadgeMapper)
	}
	return out
}

func NewBadges(before, after []Badge) []Badge {
	var had [BadgeCount]bool
	for _, b := range before {
		if int(b) < len(had) {
			had[b] = true
		}
	}
	var unlocked []Badge
	for _, b := range after {
		if int(b) < len(had) && !had[b] {
			had[b] = true
			unlocked = append(unlocked, b)
		}
	}
	return unlocked
}

type AuthorProfile struct {
	RatingsCount      int
	PlacesAdded       int
	PioneeredCount    int
	PhotoReviewsCount int
	TextReviewsCount  int
	DishRatingsCount  int
	CitiesRatedCount  int
	PublicName        bool
}
