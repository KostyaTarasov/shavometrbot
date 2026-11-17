package mapweb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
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
	Place(context.Context, int64) (domain.Place, []domain.Dish, error)
	RatePlace(context.Context, int64, int64, domain.Score) error
	DeletePlaceRating(context.Context, int64, int64) error
	UserPlaceScores(context.Context, int64) (map[int64]domain.Score, error)
}

type userSource interface {
	NearbyPoint(userID int64, ref string) (domain.Point, bool)
	Register(ctx context.Context, u domain.User, payload string) (domain.Lang, bool, error)
	RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool) error
}

type mapPlace struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	LatinName string       `json:"en_name,omitempty"`
	Address   string       `json:"address,omitempty"`
	Lat       *float64     `json:"lat,omitempty"`
	Lon       *float64     `json:"lon,omitempty"`
	Score     domain.Score `json:"score,omitempty"`
	MyScore   domain.Score `json:"my_score,omitempty"`
	Count     int          `json:"count"`
	Distance  *int         `json:"distance_m,omitempty"`
	Uncertain bool         `json:"uncertain,omitempty"`
}

type placesResponse struct {
	BotUsername string     `json:"bot_username"`
	City        string     `json:"city,omitempty"`
	Places      []mapPlace `json:"places"`
}

type rateRequest struct {
	PlaceID int64        `json:"place_id"`
	Score   domain.Score `json:"score"`
}

type rateResponse struct {
	PlaceID   int64        `json:"place_id"`
	Score     domain.Score `json:"score"`
	Count     int          `json:"count"`
	MyScore   domain.Score `json:"my_score"`
	Uncertain bool         `json:"uncertain"`
}

func New(assets fs.FS, catalog catalogSource, users userSource, botUsername, token string) http.Handler {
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
	mux.HandleFunc("GET /api/places", handlePlaces(catalog, users, botUsername, key))
	mux.HandleFunc("POST /api/rate", handleRate(catalog, users, key))
	mux.HandleFunc("DELETE /api/rate", handleDeleteRate(catalog, users, key))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self' https://telegram.org https://cdn.jsdelivr.net; style-src 'self' https://cdn.jsdelivr.net; connect-src 'self' https://tiles.openfreemap.org; img-src 'self' data: blob: https://tiles.openfreemap.org; worker-src blob:; base-uri 'none'; form-action 'none'")
		mux.ServeHTTP(w, r)
	})
}

func handlePlaces(catalog catalogSource, users userSource, botUsername string, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		var viewerID int64
		var distances map[int64]int
		switch {
		case len(query["city"]) == 1:
			id, parseErr := strconv.ParseInt(query.Get("city"), 10, 64)
			if parseErr != nil || id <= 0 {
				http.Error(w, "Invalid city", http.StatusBadRequest)
				return
			}
			cityID = id
			if rawInit := r.Header.Get("X-Telegram-Init-Data"); rawInit != "" {
				if tgUser, ok := telegramUser(rawInit, key, time.Now()); ok {
					viewerID = tgUser.ID
				}
			}
		case len(query["nearby"]) == 1:
			ref := query.Get("nearby")
			if ref == "" || len(ref) > 128 {
				http.Error(w, "Invalid nearby reference", http.StatusBadRequest)
				return
			}
			tgUser, ok := telegramUser(r.Header.Get("X-Telegram-Init-Data"), key, time.Now())
			if !ok {
				http.Error(w, "Open the map from Telegram", http.StatusUnauthorized)
				return
			}
			if users == nil {
				http.Error(w, "Nearby search expired", http.StatusGone)
				return
			}
			point, ok := users.NearbyPoint(tgUser.ID, ref)
			if !ok {
				http.Error(w, "Nearby search expired", http.StatusGone)
				return
			}
			viewerID = tgUser.ID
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
			var myScores map[int64]domain.Score
			if viewerID > 0 {
				if scores, scoresErr := catalog.UserPlaceScores(ctx, viewerID); scoresErr == nil {
					myScores = scores
				}
			}
			result.City = city.Name
			result.Places = cityMarkers(places, distances, myScores)
		}
		body, err := json.Marshal(result)
		if err != nil {
			http.Error(w, "Map temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}

func handleRate(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := telegramUser(r.Header.Get("X-Telegram-Init-Data"), key, time.Now())
		if !ok {
			http.Error(w, "Open the map from Telegram", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req rateRequest
		if err := dec.Decode(&req); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if req.PlaceID <= 0 || req.Score < domain.MinScore || req.Score > domain.MaxScore || req.Score%10 != 0 {
			http.Error(w, "Invalid rating", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerRateUser(ctx, w, users, tgUser) {
			return
		}
		if err := catalog.RatePlace(ctx, tgUser.ID, req.PlaceID, req.Score); err != nil {
			switch {
			case errors.Is(err, domain.ErrNotFound):
				http.Error(w, "Place not found", http.StatusNotFound)
			case errors.Is(err, domain.ErrRateLimit):
				http.Error(w, "Daily rating limit reached", http.StatusTooManyRequests)
			case errors.Is(err, domain.ErrValidation):
				http.Error(w, "Invalid rating", http.StatusBadRequest)
			default:
				http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
			}
			return
		}
		_ = users.RecordEvent(ctx, tgUser.ID, domain.EventRatingSaved, "map", false)
		writeRateResponse(ctx, w, catalog, req.PlaceID, req.Score)
	}
}

func handleDeleteRate(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := telegramUser(r.Header.Get("X-Telegram-Init-Data"), key, time.Now())
		if !ok {
			http.Error(w, "Open the map from Telegram", http.StatusUnauthorized)
			return
		}
		placeID, err := strconv.ParseInt(r.URL.Query().Get("place_id"), 10, 64)
		if err != nil || placeID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerRateUser(ctx, w, users, tgUser) {
			return
		}
		if err := catalog.DeletePlaceRating(ctx, tgUser.ID, placeID); err != nil && !errors.Is(err, domain.ErrNotFound) {
			if errors.Is(err, domain.ErrValidation) {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeRateResponse(ctx, w, catalog, placeID, 0)
	}
}

func registerRateUser(ctx context.Context, w http.ResponseWriter, users userSource, tgUser domain.User) bool {
	if users == nil {
		http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
		return false
	}
	if _, _, err := users.Register(ctx, tgUser, "src_map"); err != nil {
		http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func writeRateResponse(ctx context.Context, w http.ResponseWriter, catalog catalogSource, placeID int64, myScore domain.Score) {
	place, _, err := catalog.Place(ctx, placeID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.Error(w, "Place not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	body, err := json.Marshal(rateResponse{
		PlaceID:   place.ID,
		Score:     place.Rating.Score,
		Count:     place.Rating.Count,
		MyScore:   myScore,
		Uncertain: place.NeedsShawarmaConfirmation(),
	})
	if err != nil {
		http.Error(w, "Rating temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func cityMarkers(places []domain.Place, distances map[int64]int, myScores map[int64]domain.Score) []mapPlace {
	pinned := make([]mapPlace, 0, len(places))
	var unpinned []mapPlace
	for _, place := range places {
		if strings.TrimSpace(place.Name) == "" {
			continue
		}
		item := mapPlace{
			ID:        place.ID,
			Name:      place.Name,
			LatinName: place.LatinName(),
			Address:   place.Address,
			Score:     place.Rating.Score,
			MyScore:   myScores[place.ID],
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

func telegramUser(raw string, key []byte, now time.Time) (domain.User, bool) {
	if len(raw) > 8192 {
		return domain.User{}, false
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return domain.User{}, false
	}
	authDate, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil || authDate < now.Add(-10*time.Minute).Unix() || authDate > now.Add(time.Minute).Unix() {
		return domain.User{}, false
	}
	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return domain.User{}, false
	}
	fields := make([]string, 0, len(values)-1)
	for name, value := range values {
		if len(value) != 1 || strings.ContainsAny(name, "=\r\n") || strings.ContainsAny(value[0], "\r\n") {
			return domain.User{}, false
		}
		if name != "hash" {
			fields = append(fields, name+"="+value[0])
		}
	}
	sort.Strings(fields)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(strings.Join(fields, "\n")))
	if !hmac.Equal(mac.Sum(nil), hash) {
		return domain.User{}, false
	}
	var user struct {
		ID           int64  `json:"id"`
		Username     string `json:"username"`
		FirstName    string `json:"first_name"`
		LanguageCode string `json:"language_code"`
	}
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil || user.ID <= 0 {
		return domain.User{}, false
	}
	return domain.User{
		ID:           user.ID,
		Username:     user.Username,
		FirstName:    user.FirstName,
		LanguageCode: user.LanguageCode,
	}, true
}
