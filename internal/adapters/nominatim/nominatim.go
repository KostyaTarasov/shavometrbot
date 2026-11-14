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
	DefaultBaseURL  = "https://nominatim.openstreetmap.org"
	userAgent       = "shavometrbot/1.0 (+https://t.me/shavometrbot)"
	minInterval     = 1100 * time.Millisecond
	cacheTTL        = 24 * time.Hour
	maxCacheEntries = 512
)

type cachedCity struct {
	city      domain.GeoCity
	expiresAt time.Time
}

type Client struct {
	base     string
	http     *http.Client
	interval time.Duration
	now      func() time.Time

	mu   sync.Mutex
	last time.Time

	cacheMu sync.Mutex
	cache   map[string]cachedCity
}

func New(base string) *Client {
	return &Client{
		base:     strings.TrimRight(base, "/"),
		http:     &http.Client{Timeout: 10 * time.Second},
		interval: minInterval,
		now:      time.Now,
		cache:    make(map[string]cachedCity),
	}
}

type place struct {
	Lat         string            `json:"lat"`
	Lon         string            `json:"lon"`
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
	lat, lon := roundCoord(p.Lat), roundCoord(p.Lon)
	key := lat + "," + lon
	if cached, ok := c.loadCached(key); ok {
		return cached, nil
	}
	q := url.Values{
		"format": {"jsonv2"}, "zoom": {"10"}, "addressdetails": {"1"}, "namedetails": {"1"},
		"lat": {lat}, "lon": {lon},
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
	c.storeCached(key, city)
	return city, nil
}

func (c *Client) loadCached(key string) (domain.GeoCity, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	entry, ok := c.cache[key]
	if !ok {
		return domain.GeoCity{}, false
	}
	if !c.now().Before(entry.expiresAt) {
		delete(c.cache, key)
		return domain.GeoCity{}, false
	}
	return entry.city, true
}

func (c *Client) storeCached(key string, city domain.GeoCity) {
	now := c.now()
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if _, exists := c.cache[key]; !exists && len(c.cache) >= maxCacheEntries {
		var oldestKey string
		var oldestExp time.Time
		for k, v := range c.cache {
			if !now.Before(v.expiresAt) {
				delete(c.cache, k)
				continue
			}
			if oldestKey == "" || v.expiresAt.Before(oldestExp) {
				oldestKey, oldestExp = k, v.expiresAt
			}
		}
		if len(c.cache) >= maxCacheEntries && oldestKey != "" {
			delete(c.cache, oldestKey)
		}
	}
	c.cache[key] = cachedCity{city: city, expiresAt: now.Add(cacheTTL)}
}

func roundCoord(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		return "0.00"
	}
	return strconv.FormatFloat(r, 'f', 2, 64)
}

func (c *Client) Search(ctx context.Context, query string, bias domain.GeoBias) (domain.Point, error) {
	cc := strings.ToLower(strings.TrimSpace(bias.CountryCode))
	biased := cc != "" || bias.Bounds != nil
	q := url.Values{"format": {"jsonv2"}, "limit": {"1"}, "q": {query}}
	if cc != "" {
		q.Set("countrycodes", cc)
	}
	if bias.Bounds != nil {
		q.Set("viewbox", formatViewbox(*bias.Bounds))
	}
	var rs []place
	if err := c.get(ctx, "/search", q, &rs); err != nil {
		return domain.Point{}, err
	}
	if len(rs) == 0 && biased {
		if err := c.get(ctx, "/search", url.Values{"format": {"jsonv2"}, "limit": {"1"}, "q": {query}}, &rs); err != nil {
			return domain.Point{}, err
		}
	}
	if len(rs) == 0 {
		return domain.Point{}, fmt.Errorf("%w: адрес", domain.ErrNotFound)
	}
	lat, errLat := strconv.ParseFloat(rs[0].Lat, 64)
	lon, errLon := strconv.ParseFloat(rs[0].Lon, 64)
	if errLat != nil || errLon != nil {
		return domain.Point{}, fmt.Errorf("координаты в ответе nominatim: %q %q", rs[0].Lat, rs[0].Lon)
	}
	return domain.Point{Lat: lat, Lon: lon}, nil
}

func formatViewbox(b domain.GeoBounds) string {
	return strings.Join([]string{
		strconv.FormatFloat(b.MinLon, 'f', 4, 64),
		strconv.FormatFloat(b.MaxLat, 'f', 4, 64),
		strconv.FormatFloat(b.MaxLon, 'f', 4, 64),
		strconv.FormatFloat(b.MinLat, 'f', 4, 64),
	}, ",")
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
