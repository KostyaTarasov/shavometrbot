package nominatim

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	DefaultBaseURL = "https://nominatim.openstreetmap.org"
	userAgent      = "shavometrbot/1.0 (+https://t.me/shavometrbot)"
	minInterval    = 1100 * time.Millisecond
)

type Client struct {
	base     string
	http     *http.Client
	interval time.Duration

	mu   sync.Mutex
	last time.Time
}

func New(base string) *Client {
	return &Client{
		base:     strings.TrimRight(base, "/"),
		http:     &http.Client{Timeout: 10 * time.Second},
		interval: minInterval,
	}
}

type place struct {
	OSMType     string            `json:"osm_type"`
	OSMID       int64             `json:"osm_id"`
	Name        string            `json:"name"`
	NameDetails map[string]string `json:"namedetails"`
	Address     struct {
		City        string `json:"city"`
		Town        string `json:"town"`
		Village     string `json:"village"`
		CountryCode string `json:"country_code"`
	} `json:"address"`
}

func (c *Client) Reverse(ctx context.Context, p domain.Point) (domain.GeoCity, error) {
	q := url.Values{
		"format": {"jsonv2"}, "zoom": {"10"}, "addressdetails": {"1"}, "namedetails": {"1"},
		"lat": {roundCoord(p.Lat)}, "lon": {roundCoord(p.Lon)},
	}
	var r place
	if err := c.get(ctx, "/reverse", q, &r); err != nil {
		return domain.GeoCity{}, err
	}
	name := firstNonEmpty(r.Address.City, r.Address.Town, r.Address.Village, r.Name)
	osmType := map[string]string{"node": "N", "way": "W", "relation": "R"}[r.OSMType]
	if name == "" || osmType == "" || r.OSMID <= 0 || len(r.Address.CountryCode) != 2 {
		return domain.GeoCity{}, fmt.Errorf("%w: город по точке", domain.ErrNotFound)
	}
	city := domain.GeoCity{OSMType: osmType, OSMID: r.OSMID, CountryCode: strings.ToUpper(r.Address.CountryCode), Name: name}
	if strings.EqualFold(name, strings.TrimSpace(r.Name)) {
		for _, key := range []string{"name", "name:ru", "name:en", "name:ka"} {
			if alias := strings.TrimSpace(r.NameDetails[key]); alias != "" {
				city.Aliases = append(city.Aliases, alias)
			}
		}
	}
	return city, nil
}

func (c *Client) Search(ctx context.Context, address string) (domain.Point, error) {
	q := url.Values{
		"q": {address}, "format": {"jsonv2"}, "limit": {"1"},
	}
	var r []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := c.get(ctx, "/search", q, &r); err != nil {
		return domain.Point{}, err
	}
	if len(r) == 0 || r[0].Lat == "" || r[0].Lon == "" {
		return domain.Point{}, fmt.Errorf("%w: не найдено по адресу", domain.ErrNotFound)
	}
	lat, err := strconv.ParseFloat(r[0].Lat, 64)
	if err != nil {
		return domain.Point{}, fmt.Errorf("%w: некорректный lat ответа", domain.ErrNotFound)
	}
	lon, err := strconv.ParseFloat(r[0].Lon, 64)
	if err != nil {
		return domain.Point{}, fmt.Errorf("%w: некорректный lon ответа", domain.ErrNotFound)
	}
	return domain.Point{Lat: lat, Lon: lon}, nil
}

func roundCoord(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		return "0.00"
	}
	return strconv.FormatFloat(r, 'f', 2, 64)
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	if err := c.wait(ctx); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "ru")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("запрос к nominatim: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("nominatim ответил %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("ответ nominatim: %w", err)
	}
	return nil
}

func (c *Client) wait(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.interval > 0 {
		if d := time.Until(c.last.Add(c.interval)); d > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d):
			}
		}
	}
	c.last = time.Now()
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}
