package overpass

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const shawarmaPattern = "шаурм|шаверм|shaurm|shawarm|shawerm|shaverm|შაურმ"

var shawarmaTag = regexp.MustCompile("(?i)" + shawarmaPattern)

const (
	DefaultURL = "https://overpass-api.de/api/interpreter"
	userAgent  = "shavometrbot/1.0 (+https://t.me/shavometrbot)"
	timeout    = 30 * time.Second
)

type Client struct {
	url  string
	http *http.Client
}

func New(endpoint string) *Client {
	return &Client{
		url:  endpoint,
		http: &http.Client{Timeout: timeout},
	}
}

func (c *Client) Tbilisi(ctx context.Context) ([]domain.OSMPlace, error) {
	return c.PlacesInBox(ctx, 41.62, 44.68, 41.85, 44.95)
}

func (c *Client) PlacesInBox(ctx context.Context, minLat, minLon, maxLat, maxLon float64) ([]domain.OSMPlace, error) {
	box := fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", minLat, minLon, maxLat, maxLon)
	query := fmt.Sprintf(`[out:json][timeout:25];(`+
		`nwr["amenity"~"^(fast_food|restaurant|cafe|food_court|bar|pub)$"]["cuisine"~"shawarma|shaurma|shawerma|shaverma|doner|kebab",i](%s);`+
		`nwr["shop"~"^(bakery|pastry|deli|food)$"]["cuisine"~"shawarma|shaurma|shawerma|shaverma|doner|kebab",i](%s);`+
		`nwr["amenity"="fast_food"]["name"~"%s",i](%s);`+
		`nwr["amenity"="fast_food"]["brand"~"%s",i](%s);`+
		`);out center tags;`, box, box, shawarmaPattern, box, shawarmaPattern, box)

	form := url.Values{"data": {query}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("создание запроса к overpass: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("запрос к overpass: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("overpass вернул статус %d", resp.StatusCode)
	}

	var data struct {
		Elements []struct {
			Type   string   `json:"type"`
			ID     int64    `json:"id"`
			Lat    *float64 `json:"lat"`
			Lon    *float64 `json:"lon"`
			Center *struct {
				Lat float64 `json:"lat"`
				Lon float64 `json:"lon"`
			} `json:"center"`
			Tags map[string]string `json:"tags"`
		} `json:"elements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("ответ overpass: %w", err)
	}

	var out []domain.OSMPlace
	for _, el := range data.Elements {
		osmType := shortOSMType(el.Type)
		if osmType == "" || el.ID <= 0 || !isActivePlace(el.Tags) {
			continue
		}
		names := placeNames(el.Tags)
		if len(names) == 0 {
			continue
		}
		var pt domain.Point
		switch {
		case el.Lat != nil && el.Lon != nil:
			pt = domain.Point{Lat: *el.Lat, Lon: *el.Lon}
		case el.Center != nil:
			pt = domain.Point{Lat: el.Center.Lat, Lon: el.Center.Lon}
		default:
			continue
		}
		out = append(out, domain.OSMPlace{
			OSMType:        osmType,
			OSMID:          el.ID,
			Name:           names[0],
			Aliases:        names[1:],
			Address:        pickAddress(el.Tags),
			Point:          pt,
			ShawarmaTagged: hasShawarmaTag(el.Tags),
		})
	}
	return out, nil
}

func isActivePlace(tags map[string]string) bool {
	if tags["disused"] == "yes" || tags["abandoned"] == "yes" || tags["demolished"] == "yes" {
		return false
	}
	if strings.TrimSpace(tags["amenity"]) != "" {
		return true
	}
	switch strings.TrimSpace(tags["shop"]) {
	case "bakery", "pastry", "deli", "food":
		return true
	default:
		return false
	}
}

func hasShawarmaTag(tags map[string]string) bool {
	for key, value := range tags {
		if key == "cuisine" || key == "name" || key == "brand" ||
			strings.HasPrefix(key, "name:") || strings.HasPrefix(key, "brand:") {
			if shawarmaTag.MatchString(value) {
				return true
			}
		}
	}
	return false
}

func shortOSMType(t string) string {
	switch t {
	case "node":
		return "N"
	case "way":
		return "W"
	case "relation":
		return "R"
	default:
		return ""
	}
}

func placeNames(tags map[string]string) []string {
	var names []string
	for _, key := range []string{"name:ru", "name", "name:en", "name:ka"} {
		if v := strings.TrimSpace(tags[key]); v != "" {
			names = append(names, v)
		}
	}
	return names
}

func pickAddress(tags map[string]string) string {
	street := strings.TrimSpace(tags["addr:street:ru"])
	if street == "" {
		street = strings.TrimSpace(tags["addr:street"])
	}
	house := strings.TrimSpace(tags["addr:housenumber"])
	if street != "" && house != "" {
		return street + ", " + house
	}
	return street
}
