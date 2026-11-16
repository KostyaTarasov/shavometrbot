package mapweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type catalogSource interface {
	CityMap(context.Context, int64) (domain.City, []domain.Place, error)
	Nearby(context.Context, domain.Point) ([]domain.Place, bool, error)
}

type mapPlace struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	Address   string       `json:"address,omitempty"`
	Lat       *float64     `json:"lat,omitempty"`
	Lon       *float64     `json:"lon,omitempty"`
	Score     domain.Score `json:"score,omitempty"`
	Count     int          `json:"count"`
	Distance  *int         `json:"distance_m,omitempty"`
	Uncertain bool         `json:"uncertain,omitempty"`
}

type placesResponse struct {
	BotUsername string     `json:"bot_username"`
	City        string     `json:"city,omitempty"`
	Places      []mapPlace `json:"places"`
}

func New(assets fs.FS, catalog catalogSource, nearbyPoint func(int64, string) (domain.Point, bool), botUsername, token string) http.Handler {
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	key := secret.Sum(nil)
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", http.FileServerFS(assets))
	mux.Handle("GET /app.js", http.FileServerFS(assets))
	mux.Handle("GET /style.css", http.FileServerFS(assets))
	mux.HandleFunc("GET /privacy", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "privacy.html")
	})
	mux.Handle("GET /privacy.css", http.FileServerFS(assets))
	mux.HandleFunc("GET /api/places", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(query) != 1 {
			http.Error(w, "Invalid map request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		result := placesResponse{BotUsername: botUsername, Places: []mapPlace{}}
		var cityID int64
		var distances map[int64]int
		switch {
		case len(query["city"]) == 1:
			id, parseErr := strconv.ParseInt(query.Get("city"), 10, 64)
			if parseErr != nil || id <= 0 {
				http.Error(w, "Invalid city", http.StatusBadRequest)
				return
			}
			cityID = id
		case len(query["nearby"]) == 1:
			ref := query.Get("nearby")
			if ref == "" || len(ref) > 128 {
				http.Error(w, "Invalid nearby reference", http.StatusBadRequest)
				return
			}
			id := telegramUserID(r.Header.Get("X-Telegram-Init-Data"), key, time.Now())
			if id == 0 {
				http.Error(w, "Open the map from Telegram", http.StatusUnauthorized)
				return
			}
			point, ok := nearbyPoint(id, ref)
			if !ok {
				http.Error(w, "Nearby search expired", http.StatusGone)
				return
			}
			nearby, _, nearbyErr := catalog.Nearby(ctx, point)
			if nearbyErr != nil {
				http.Error(w, "Map temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			if len(nearby) != 0 {
				cityID = nearby[0].CityID
				distances = make(map[int64]int, len(nearby))
				for _, place := range nearby {
					if place.CityID == cityID {
						distances[place.ID] = place.Distance
					}
				}
			}
		default:
			http.Error(w, "Invalid map request", http.StatusBadRequest)
			return
		}
		if cityID != 0 {
			city, places, cityErr := catalog.CityMap(ctx, cityID)
			if errors.Is(cityErr, domain.ErrNotFound) {
				http.Error(w, "City not found", http.StatusNotFound)
				return
			}
			if cityErr != nil {
				http.Error(w, "Map temporarily unavailable", http.StatusServiceUnavailable)
				return
			}
			result.City = city.Name
			result.Places = cityMarkers(places, distances)
		}
		body, err := json.Marshal(result)
		if err != nil {
			http.Error(w, "Map temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self' https://telegram.org https://cdn.jsdelivr.net; style-src 'self' https://cdn.jsdelivr.net; connect-src 'self' https://tiles.openfreemap.org; img-src 'self' data: blob: https://tiles.openfreemap.org; worker-src blob:; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}

func cityMarkers(places []domain.Place, distances map[int64]int) []mapPlace {
	pinned := make([]mapPlace, 0, len(places))
	var unpinned []mapPlace
	for _, place := range places {
		if strings.TrimSpace(place.Name) == "" {
			continue
		}
		item := mapPlace{
			ID:        place.ID,
			Name:      place.Name,
			Address:   place.Address,
			Score:     place.Rating.Score,
			Count:     place.Rating.Count,
			Uncertain: place.NeedsShawarmaConfirmation(),
		}
		if place.Point == nil {
			unpinned = append(unpinned, item)
			continue
		}
		lat, lon := place.Point.Lat, place.Point.Lon
		item.Lat = &lat
		item.Lon = &lon
		if distance, ok := distances[place.ID]; ok {
			item.Distance = &distance
		}
		pinned = append(pinned, item)
	}
	if len(distances) != 0 {
		sort.SliceStable(pinned, func(i, j int) bool {
			first, second := pinned[i].Distance, pinned[j].Distance
			return first != nil && (second == nil || *first < *second)
		})
	}
	return append(pinned, unpinned...)
}

func telegramUserID(raw string, key []byte, now time.Time) int64 {
	if len(raw) > 8192 {
		return 0
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return 0
	}
	authDate, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil || authDate < now.Add(-10*time.Minute).Unix() || authDate > now.Add(time.Minute).Unix() {
		return 0
	}
	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return 0
	}
	fields := make([]string, 0, len(values)-1)
	for name, value := range values {
		if len(value) != 1 || strings.ContainsAny(name, "=\r\n") || strings.ContainsAny(value[0], "\r\n") {
			return 0
		}
		if name != "hash" {
			fields = append(fields, name+"="+value[0])
		}
	}
	sort.Strings(fields)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(strings.Join(fields, "\n")))
	if !hmac.Equal(mac.Sum(nil), hash) {
		return 0
	}
	var user struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil || user.ID <= 0 {
		return 0
	}
	return user.ID
}
