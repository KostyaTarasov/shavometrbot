package googleplaces

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	DefaultBaseURL = "https://places.googleapis.com/v1"
	timeout        = 5 * time.Second
	fieldMask      = "id,rating,userRatingCount,priceLevel,priceRange"
	searchMask     = "places.id,places.rating,places.userRatingCount,places.priceLevel,places.priceRange"
)

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func New(baseURL, apiKey string) *Client {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &http.Client{Timeout: timeout},
	}
}

type placePayload struct {
	ID              string      `json:"id"`
	Rating          json.Number `json:"rating"`
	UserRatingCount int         `json:"userRatingCount"`
	PriceLevel      string      `json:"priceLevel"`
	PriceRange      *struct {
		StartPrice *moneyAmount `json:"startPrice"`
		EndPrice   *moneyAmount `json:"endPrice"`
	} `json:"priceRange"`
}

type moneyAmount struct {
	CurrencyCode string `json:"currencyCode"`
	Units        string `json:"units"`
}

func (c *Client) Lookup(ctx context.Context, p domain.Place) (domain.GoogleInfo, error) {
	if c == nil {
		return domain.GoogleInfo{}, domain.ErrNotFound
	}
	if p.GooglePlaceID != "" {
		return c.details(ctx, p.GooglePlaceID)
	}
	query := strings.TrimSpace(p.Name + " " + p.Address + " " + p.CityName)
	body, err := json.Marshal(map[string]any{"textQuery": query, "maxResultCount": 1})
	if err != nil {
		return domain.GoogleInfo{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/places:searchText", bytes.NewReader(body))
	if err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("создание запроса к google places: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", c.apiKey)
	req.Header.Set("X-Goog-FieldMask", searchMask)

	resp, err := c.http.Do(req)
	if err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("запрос к google places: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return domain.GoogleInfo{}, fmt.Errorf("google places вернул статус %d", resp.StatusCode)
	}
	var res struct {
		Places []placePayload `json:"places"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("ответ google places: %w", err)
	}
	if len(res.Places) == 0 || res.Places[0].ID == "" {
		return domain.GoogleInfo{}, domain.ErrNotFound
	}
	return toGoogleInfo(res.Places[0]), nil
}

func (c *Client) details(ctx context.Context, placeID string) (domain.GoogleInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/places/"+url.PathEscape(placeID), nil)
	if err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("создание запроса к google places: %w", err)
	}
	req.Header.Set("X-Goog-Api-Key", c.apiKey)
	req.Header.Set("X-Goog-FieldMask", fieldMask)

	resp, err := c.http.Do(req)
	if err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("запрос к google places: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return domain.GoogleInfo{}, fmt.Errorf("google places вернул статус %d", resp.StatusCode)
	}
	var payload placePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return domain.GoogleInfo{}, fmt.Errorf("ответ google places: %w", err)
	}
	if payload.ID == "" {
		payload.ID = placeID
	}
	return toGoogleInfo(payload), nil
}

func toGoogleInfo(p placePayload) domain.GoogleInfo {
	info := domain.GoogleInfo{
		PlaceID:    p.ID,
		PriceRange: formatPrice(p),
	}
	score := parseScoreTenths(string(p.Rating))
	if score >= domain.MinScore && score <= domain.MaxScore && p.UserRatingCount > 0 {
		info.Rating = domain.Rating{Score: score, Count: p.UserRatingCount}
	}
	return info
}

func parseScoreTenths(raw string) domain.Score {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	wholeStr, fracStr, _ := strings.Cut(raw, ".")
	whole, err := strconv.Atoi(wholeStr)
	if err != nil || whole < 1 || whole > 5 {
		return 0
	}
	tenths := 0
	if len(fracStr) > 0 {
		if d := fracStr[0]; d >= '0' && d <= '9' {
			tenths = int(d - '0')
		}
	}
	if len(fracStr) > 1 && fracStr[1] >= '5' && fracStr[1] <= '9' {
		tenths++
	}
	total := whole*10 + tenths
	if total > int(domain.MaxScore) {
		total = int(domain.MaxScore)
	}
	return domain.Score(total)
}

func formatPrice(p placePayload) string {
	if p.PriceRange != nil && p.PriceRange.StartPrice != nil {
		start := formatAmount(p.PriceRange.StartPrice)
		end := formatAmount(p.PriceRange.EndPrice)
		if start != "" && end != "" {
			return p.PriceRange.StartPrice.Units + "–" + end
		}
		if start != "" {
			return start
		}
	}
	switch p.PriceLevel {
	case "PRICE_LEVEL_INEXPENSIVE":
		return "$"
	case "PRICE_LEVEL_MODERATE":
		return "$$"
	case "PRICE_LEVEL_EXPENSIVE":
		return "$$$"
	case "PRICE_LEVEL_VERY_EXPENSIVE":
		return "$$$$"
	default:
		return ""
	}
}

func formatAmount(a *moneyAmount) string {
	if a == nil {
		return ""
	}
	units, err := strconv.ParseInt(strings.TrimSpace(a.Units), 10, 64)
	if err != nil || units <= 0 {
		return ""
	}
	m := domain.Money{Minor: units, Currency: strings.ToUpper(strings.TrimSpace(a.CurrencyCode)), Digits: 0}
	return m.String()
}
