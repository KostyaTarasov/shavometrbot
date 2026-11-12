package overpass

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const (
	DefaultURL = "https://overpass-api.de/api/interpreter"
	userAgent  = "shavometrbot/1.0 (+https://t.me/shavometrbot)"
	timeout    = 30 * time.Second
)

var TbilisiCity = domain.GeoCity{
	OSMType:     "R",
	OSMID:       1996871,
	CountryCode: "GE",
	Name:        "Тбилиси",
}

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
		`nwr["cuisine"~"shawarma|shaurma|doner|kebab",i](%s);`+
		`nwr["amenity"="fast_food"]["name"~"шаурм|шаверм|shaurm|shawarm|შაურმ",i](%s);`+
		`);out center tags;`, box, box)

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
		if osmType == "" || el.ID <= 0 {
			continue
		}
		name := pickName(el.Tags)
		if name == "" {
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
			OSMType: osmType,
			OSMID:   el.ID,
			Name:    name,
			Address: pickAddress(el.Tags),
			Point:   pt,
		})
	}
	return out, nil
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

func pickName(tags map[string]string) string {
	for _, key := range []string{"name:ru", "name", "name:en", "name:ka"} {
		if v := strings.TrimSpace(tags[key]); v != "" {
			return v
		}
	}
	return ""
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
