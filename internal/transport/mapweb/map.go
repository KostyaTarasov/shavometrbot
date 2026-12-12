package mapweb

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	appcatalog "github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type catalogSource interface {
	City(context.Context, int64) (domain.City, error)
	CitiesPage(context.Context, int, int) ([]domain.CityStat, int, int, error)
	FindCities(context.Context, string) ([]domain.CityStat, error)
	PreferredCity(context.Context, int64) (domain.City, error)
	AddPlace(context.Context, int64, int64, string, string, *domain.Point) (int64, error)
	UserRatings(context.Context, int64) ([]domain.UserRating, error)
	SavedPlaces(context.Context, int64) ([]domain.Place, error)
	CityMap(context.Context, int64) (domain.City, []domain.Place, error)
	Nearby(context.Context, domain.Point) ([]domain.Place, bool, error)
	SetPreferredCity(ctx context.Context, userID, cityID int64) error
	Place(context.Context, int64) (domain.Place, []domain.Dish, error)
	Dish(context.Context, int64) (domain.Dish, error)
	AddDish(ctx context.Context, userID, placeID int64, name, price string) (int64, error)
	UpdateDishPrice(ctx context.Context, userID, dishID int64, price string) error
	RatePlace(ctx context.Context, userID, placeID int64, score domain.Score) error
	RateDish(ctx context.Context, userID, dishID int64, score domain.Score) error
	DeletePlaceRating(ctx context.Context, userID, placeID int64) error
	DeleteDishRating(ctx context.Context, userID, dishID int64) error
	DeleteDish(ctx context.Context, userID, dishID int64) error
	HidePlaceReview(ctx context.Context, placeID, userID int64) error
	HideDishReview(ctx context.Context, dishID, userID int64) error
	SavePlaceReview(ctx context.Context, userID, placeID int64, review, photoFileID string, clearPhoto bool) (bool, error)
	SaveDishReview(ctx context.Context, userID, dishID int64, review, photoFileID string, clearPhoto bool) (bool, error)
	ToggleSavedPlace(ctx context.Context, userID, placeID int64) (bool, error)
	IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error)
	UserPlaceScore(ctx context.Context, userID, placeID int64) (domain.Score, error)
	UserPlaceScores(context.Context, int64) (map[int64]domain.Score, error)
	UserDishScore(ctx context.Context, userID, dishID int64) (domain.Score, error)
	UserPlaceDishScores(ctx context.Context, userID, placeID int64) (map[int64]domain.Score, error)
	SavedPlaceIDs(ctx context.Context, userID int64, ids []int64) (map[int64]bool, error)
	RandomRatedPlaces(ctx context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error)
	EditPlace(ctx context.Context, userID, placeID int64, edit appcatalog.PlaceEdit) error
	DeletePlace(ctx context.Context, userID, placeID int64) error
	HasForeignPlaceContent(ctx context.Context, placeID, authorID int64) (bool, error)
	PhotoExists(ctx context.Context, fileID string) (bool, error)
	SetPlaceLike(ctx context.Context, userID, placeID int64, value int8) error
	RemovePlaceLike(ctx context.Context, userID, placeID int64) error
	UserMatchStats(ctx context.Context, userID int64) (domain.MatchStats, error)
	GlobalMatchStats(ctx context.Context) (domain.MatchStats, error)
	PlaceLikeCountsBulk(ctx context.Context, placeIDs []int64) (map[int64]domain.PlaceLikeCounts, error)
	PlaceLikeRanking(ctx context.Context, userID int64, global bool, cityID int64) ([]domain.PlaceLikeRank, error)
}

type photoService interface {
	Upload(ctx context.Context, userID int64, filename string, data []byte) (string, error)
	Bytes(ctx context.Context, fileID string) ([]byte, string, error)
}

type userSource interface {
	Profile(context.Context, int64) (domain.AuthorProfile, error)
	ResolveLang(context.Context, int64, string) domain.Lang
	SetLang(context.Context, int64, string) (domain.Lang, error)
	SetPublicName(context.Context, int64, bool) error
	User(ctx context.Context, userID int64) (domain.User, bool, error)
	NearbyPoint(userID int64, ref string) (domain.Point, bool)
	Register(ctx context.Context, u domain.User, payload string) (domain.Lang, bool, error)
	RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool) error
	RecordMiniAppOpen(ctx context.Context, userID int64, version string) error
}

type mapPlace struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	LatinName string       `json:"en_name,omitempty"`
	Aliases   []string     `json:"aliases,omitempty"`
	Address   string       `json:"address,omitempty"`
	Lat       *float64     `json:"lat,omitempty"`
	Lon       *float64     `json:"lon,omitempty"`
	Score     domain.Score `json:"score,omitempty"`
	MyScore   domain.Score `json:"my_score,omitempty"`
	Count     int          `json:"count"`
	Distance  *int         `json:"distance_m,omitempty"`
	Uncertain bool         `json:"uncertain,omitempty"`
	Saved     bool         `json:"saved"`
	Likes     int          `json:"likes,omitempty"`
	Dislikes  int          `json:"dislikes,omitempty"`
}

type mapReview struct {
	Author      string       `json:"author,omitempty"`
	Score       domain.Score `json:"score"`
	Text        string       `json:"text,omitempty"`
	Mine        bool         `json:"mine,omitempty"`
	PhotoFileID string       `json:"photo_file_id,omitempty"`
}

type mapDish struct {
	ID             int64        `json:"id"`
	Name           string       `json:"name"`
	Price          string       `json:"price,omitempty"`
	PriceUpdatedAt int64        `json:"price_updated_at,omitempty"`
	Score          domain.Score `json:"score,omitempty"`
	MyScore        domain.Score `json:"my_score,omitempty"`
	Count          int          `json:"count"`
	Mine           bool         `json:"mine,omitempty"`
	Reviews        []mapReview  `json:"reviews,omitempty"`
}

type placesResponse struct {
	BotUsername string     `json:"bot_username"`
	City        string     `json:"city,omitempty"`
	Places      []mapPlace `json:"places"`
}

type placeDetailResponse struct {
	BotUsername      string      `json:"bot_username,omitempty"`
	Place            mapPlace    `json:"place"`
	City             string      `json:"city,omitempty"`
	CityID           int64       `json:"city_id,omitempty"`
	Saved            bool        `json:"saved"`
	CanEdit          bool        `json:"can_edit"`
	CanDelete        bool        `json:"can_delete"`
	PioneerName      string      `json:"pioneer_name,omitempty"`
	YandexReviewsURL string      `json:"yandex_reviews_url,omitempty"`
	Reviews          []mapReview `json:"reviews"`
	Dishes           []mapDish   `json:"dishes"`
}

type rateRequest struct {
	PlaceID int64        `json:"place_id"`
	DishID  int64        `json:"dish_id,omitempty"`
	Score   domain.Score `json:"score"`
}

type rateResponse struct {
	PlaceID   int64        `json:"place_id,omitempty"`
	DishID    int64        `json:"dish_id,omitempty"`
	Score     domain.Score `json:"score"`
	Count     int          `json:"count"`
	MyScore   domain.Score `json:"my_score"`
	Uncertain bool         `json:"uncertain,omitempty"`
	Saved     bool         `json:"saved"`
}

type savePlaceRequest struct {
	PlaceID int64 `json:"place_id"`
}

type savePlaceResponse struct {
	PlaceID int64 `json:"place_id"`
	Saved   bool  `json:"saved"`
}

type addDishRequest struct {
	PlaceID int64  `json:"place_id"`
	Name    string `json:"name"`
	Price   string `json:"price"`
}

type addDishResponse struct {
	DishID int64     `json:"dish_id"`
	Dishes []mapDish `json:"dishes"`
}

type updatePriceRequest struct {
	DishID int64  `json:"dish_id"`
	Price  string `json:"price"`
}

type reviewRequest struct {
	PlaceID    int64  `json:"place_id,omitempty"`
	DishID     int64  `json:"dish_id,omitempty"`
	Text       string `json:"text"`
	ClearPhoto bool   `json:"clear_photo,omitempty"`
}

type reviewResponse struct {
	Reviews []mapReview `json:"reviews"`
}

type nearbyRequest struct {
	Lat      *float64 `json:"lat"`
	Lon      *float64 `json:"lon"`
	KeepCity bool     `json:"keep_city,omitempty"`
}

type clientInfoRequest struct {
	Version string `json:"version"`
}

type editPlaceRequest struct {
	PlaceID int64    `json:"place_id"`
	Name    *string  `json:"name,omitempty"`
	Address *string  `json:"address,omitempty"`
	CityID  *int64   `json:"city_id,omitempty"`
	Lat     *float64 `json:"lat,omitempty"`
	Lon     *float64 `json:"lon,omitempty"`
}

const panelTokenHeader = "X-Map-Panel-Token"

const panelTokenWindow = 30 * 24 * time.Hour

func NewSigningKey(token string) []byte {
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	_, _ = secret.Write([]byte(token))
	return secret.Sum(nil)
}

func PanelToken(key []byte, userID int64, now time.Time) string {
	return panelToken(key, userID, now.Truncate(panelTokenWindow).Add(2*panelTokenWindow).Unix())
}

func panelToken(key []byte, userID, expires int64) string {
	mac := hmac.New(sha256.New, key)
	_, _ = fmt.Fprintf(mac, "map-panel:%d:%d", userID, expires)
	return strconv.FormatInt(userID, 10) + "." + strconv.FormatInt(expires, 10) + "." + hex.EncodeToString(mac.Sum(nil))
}

func panelTokenUser(raw string, key []byte, now time.Time) (int64, bool) {
	if raw == "" || len(raw) > 256 || len(key) == 0 {
		return 0, false
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return 0, false
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || userID <= 0 {
		return 0, false
	}
	expires, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || expires < now.Unix() {
		return 0, false
	}
	signature, err := hex.DecodeString(parts[2])
	if err != nil || len(signature) != sha256.Size {
		return 0, false
	}
	mac := hmac.New(sha256.New, key)
	_, _ = fmt.Fprintf(mac, "map-panel:%d:%d", userID, expires)
	if !hmac.Equal(mac.Sum(nil), signature) {
		return 0, false
	}
	return userID, true
}

func New(assets fs.FS, catalog catalogSource, users userSource, botUsername, token string, photos photoService) http.Handler {
	key := NewSigningKey(token)
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", http.FileServerFS(assets))
	mux.Handle("GET /app.js", http.FileServerFS(assets))
	mux.Handle("GET /workspace.js", http.FileServerFS(assets))
	mux.Handle("GET /telegram-expand.js", http.FileServerFS(assets))
	mux.Handle("GET /style.css", http.FileServerFS(assets))
	mux.Handle("GET /dish-added.webp", http.FileServerFS(assets))
	mux.Handle("GET /low-rating.webp", http.FileServerFS(assets))
	mux.Handle("GET /mid-rating.webp", http.FileServerFS(assets))
	mux.Handle("GET /top-rating.webp", http.FileServerFS(assets))
	mux.Handle("GET /match-cat.webp", http.FileServerFS(assets))
	mux.Handle("GET /match-cat-loop.webp", http.FileServerFS(assets))
	mux.HandleFunc("GET /landing", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "landing.html")
	})
	mux.HandleFunc("GET /landing-en", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "landing.en.html")
	})
	mux.Handle("GET /landing.css", http.FileServerFS(assets))
	mux.Handle("GET /logo.jpg", http.FileServerFS(assets))
	mux.HandleFunc("GET /privacy", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "privacy.html")
	})
	mux.Handle("GET /privacy.css", http.FileServerFS(assets))
	mux.HandleFunc("GET /api/places", handlePlaces(catalog, users, botUsername, key))
	mux.HandleFunc("GET /api/cities", handleWorkspaceCities(catalog, users, key))
	mux.HandleFunc("POST /api/city", handleWorkspaceCity(catalog, users, key))
	mux.HandleFunc("POST /api/places", handleWorkspaceAddPlace(catalog, users, key))
	mux.HandleFunc("GET /api/profile", handleWorkspaceProfile(catalog, users, key))
	mux.HandleFunc("POST /api/profile", handleWorkspaceProfileUpdate(users, key))
	mux.HandleFunc("POST /api/nearby", handleNearbyPlaces(catalog, users, botUsername, key))
	mux.HandleFunc("POST /api/client", handleClientInfo(users, key))
	mux.HandleFunc("GET /api/place", handlePlaceDetail(catalog, users, botUsername, key))
	mux.HandleFunc("POST /api/place/edit", handlePlaceEdit(catalog, users, botUsername, key))
	mux.HandleFunc("DELETE /api/place", handlePlaceDelete(catalog, users, key))
	mux.HandleFunc("GET /api/discover", handleDiscover(catalog, users, botUsername, key))
	mux.HandleFunc("GET /api/discover/stats", handleMatchStats(catalog, users, key))
	mux.HandleFunc("GET /api/discover/stats/global", handleGlobalMatchStats(catalog, users, key))
	mux.HandleFunc("GET /api/discover/likes", handlePlaceLikeRanking(catalog, users, key, false))
	mux.HandleFunc("GET /api/discover/likes/top", handlePlaceLikeRanking(catalog, users, key, true))
	mux.HandleFunc("POST /api/place-like", handlePlaceLike(catalog, users, key))
	mux.HandleFunc("POST /api/rate", handleRate(catalog, users, key))
	mux.HandleFunc("DELETE /api/rate", handleDeleteRate(catalog, users, key))
	mux.HandleFunc("DELETE /api/dish", handleDeleteDish(catalog, users, key))
	mux.HandleFunc("POST /api/place/save", handleSavePlace(catalog, users, key))
	mux.HandleFunc("POST /api/dishes", handleAddDish(catalog, users, key))
	mux.HandleFunc("POST /api/dishes/price", handleUpdateDishPrice(catalog, users, key))
	mux.HandleFunc("POST /api/review", handleReview(catalog, users, key))
	mux.HandleFunc("DELETE /api/review", handleDeleteReview(catalog, users, key))
	mux.HandleFunc("POST /api/photo", handlePhotoUpload(photos, catalog, users, key))
	mux.HandleFunc("GET /api/photo", handlePhotoProxy(photos, catalog))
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
		switch {
		case len(query["city"]) == 1:
			id, parseErr := strconv.ParseInt(query.Get("city"), 10, 64)
			if parseErr != nil || id <= 0 {
				http.Error(w, "Invalid city", http.StatusBadRequest)
				return
			}
			writeCityPlaces(ctx, w, catalog, botUsername, id, optionalViewerID(ctx, r, users, key), nil)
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
			syncMiniAppHeader(ctx, r, users, tgUser.ID)
			point, ok := users.NearbyPoint(tgUser.ID, ref)
			if !ok {
				http.Error(w, "Nearby search expired", http.StatusGone)
				return
			}
			writeNearbyPlaces(ctx, w, catalog, botUsername, tgUser.ID, point, false)
		default:
			http.Error(w, "Invalid map request", http.StatusBadRequest)
		}
	}
}

func handleNearbyPlaces(catalog catalogSource, users userSource, botUsername string, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req nearbyRequest
		if !decodeJSON(w, r, &req, 512) {
			return
		}
		if req.Lat == nil || req.Lon == nil ||
			math.IsNaN(*req.Lat) || math.IsNaN(*req.Lon) ||
			*req.Lat < -90 || *req.Lat > 90 || *req.Lon < -180 || *req.Lon > 180 {
			http.Error(w, "Invalid coordinates", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		syncMiniAppHeader(ctx, r, users, tgUser.ID)
		writeNearbyPlaces(ctx, w, catalog, botUsername, tgUser.ID, domain.Point{Lat: *req.Lat, Lon: *req.Lon}, req.KeepCity)
	}
}

func handleClientInfo(users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req clientInfoRequest
		if !decodeJSON(w, r, &req, 256) {
			return
		}
		version := strings.TrimSpace(req.Version)
		if version == "" {
			version = strings.TrimSpace(r.Header.Get("X-Telegram-WebApp-Version"))
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		if err := users.RecordMiniAppOpen(ctx, tgUser.ID, version); err != nil {
			http.Error(w, "Action temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, map[string]bool{"ok": true}, "Action temporarily unavailable")
	}
}

func writeNearbyPlaces(ctx context.Context, w http.ResponseWriter, catalog catalogSource, botUsername string, viewerID int64, point domain.Point, keepCity bool) {
	nearby, _, nearbyErr := catalog.Nearby(ctx, point)
	if nearbyErr != nil {
		if errors.Is(nearbyErr, domain.ErrValidation) {
			http.Error(w, "Invalid coordinates", http.StatusBadRequest)
			return
		}
		http.Error(w, "Map temporarily unavailable", http.StatusServiceUnavailable)
		return
	}
	if len(nearby) == 0 {
		writeJSON(w, placesResponse{BotUsername: botUsername, Places: []mapPlace{}}, "Map temporarily unavailable")
		return
	}
	cityID := nearby[0].CityID
	if !keepCity {
		if err := catalog.SetPreferredCity(ctx, viewerID, cityID); err != nil {
			slog.Error("set preferred city", "error", err, "user_id", viewerID)
		}
	}
	distances := make(map[int64]int, len(nearby))
	for _, place := range nearby {
		if place.CityID == cityID {
			distances[place.ID] = place.Distance
		}
	}
	writeCityPlaces(ctx, w, catalog, botUsername, cityID, viewerID, distances)
}

func writeCityPlaces(ctx context.Context, w http.ResponseWriter, catalog catalogSource, botUsername string, cityID, viewerID int64, distances map[int64]int) {
	result := placesResponse{BotUsername: botUsername, Places: []mapPlace{}}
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
	result.Places = buildMapPlaces(ctx, catalog, viewerID, places, distances)
	writeJSON(w, result, "Map temporarily unavailable")
}

func handlePlaceDetail(catalog catalogSource, users userSource, botUsername string, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		placeID, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil || placeID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		writePlaceDetailBody(ctx, w, catalog, users, botUsername, placeID, r, key)
	}
}

func writePlaceDetailBody(ctx context.Context, w http.ResponseWriter, catalog catalogSource, users userSource, botUsername string, placeID int64, r *http.Request, key []byte) {
	place, dishes, err := catalog.Place(ctx, placeID)
	if err != nil {
		writeCatalogErr(w, err, "Place not found", "Invalid request", "Place temporarily unavailable")
		return
	}
	viewerID := optionalViewerID(ctx, r, users, key)
	var (
		myScore    domain.Score
		saved      bool
		dishScores map[int64]domain.Score
	)
	if viewerID > 0 {
		if sc, scErr := catalog.UserPlaceScore(ctx, viewerID, place.ID); scErr == nil {
			myScore = sc
		}
		if sv, svErr := catalog.IsPlaceSaved(ctx, viewerID, place.ID); svErr == nil {
			saved = sv
		}
		if ds, dsErr := catalog.UserPlaceDishScores(ctx, viewerID, place.ID); dsErr == nil {
			dishScores = ds
		}
	}
	canEdit := false
	if viewerID > 0 && place.CreatedBy == viewerID {
		if foreign, foreignErr := catalog.HasForeignPlaceContent(ctx, place.ID, viewerID); foreignErr == nil {
			canEdit = !foreign
		}
	}
	canDelete := canEdit && place.Rating.Count <= 1
	var counts domain.PlaceLikeCounts
	if bulk, bulkErr := catalog.PlaceLikeCountsBulk(ctx, []int64{place.ID}); bulkErr == nil {
		counts = bulk[place.ID]
	}
	item := toMapPlace(place, myScore, nil, saved, counts)
	writeJSON(w, placeDetailResponse{
		BotUsername:      botUsername,
		Place:            item,
		City:             place.CityName,
		CityID:           place.CityID,
		Saved:            saved,
		CanEdit:          canEdit,
		CanDelete:        canDelete,
		PioneerName:      place.PioneerName,
		YandexReviewsURL: place.YandexReviewsURL,
		Reviews:          buildMapReviews(place.Reviews, viewerID),
		Dishes:           buildMapDishes(dishes, dishScores, viewerID),
	}, "Place temporarily unavailable")
}

func handleDiscover(catalog catalogSource, users userSource, botUsername string, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		query := r.URL.Query()
		limit := 20
		if raw := query.Get("limit"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 1 || value > 50 {
				http.Error(w, "Invalid limit", http.StatusBadRequest)
				return
			}
			limit = value
		}
		var exclude []int64
		if raw := strings.TrimSpace(query.Get("exclude")); raw != "" {
			for part := range strings.SplitSeq(raw, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					http.Error(w, "Invalid exclude", http.StatusBadRequest)
					return
				}
				id, err := strconv.ParseInt(part, 10, 64)
				if err != nil || id <= 0 {
					http.Error(w, "Invalid exclude", http.StatusBadRequest)
					return
				}
				exclude = append(exclude, id)
			}
			if len(exclude) > 1000 {
				http.Error(w, "Invalid exclude", http.StatusBadRequest)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		places, err := catalog.RandomRatedPlaces(ctx, tgUser.ID, exclude, limit)
		if err != nil {
			http.Error(w, "Discover temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, placesResponse{BotUsername: botUsername, Places: buildMapPlaces(ctx, catalog, tgUser.ID, places, nil)}, "Discover temporarily unavailable")
	}
}

func handleMatchStats(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		stats, err := catalog.UserMatchStats(ctx, tgUser.ID)
		if err != nil {
			http.Error(w, "Match stats temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, stats, "Match stats temporarily unavailable")
	}
}

func handleGlobalMatchStats(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		_, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		stats, err := catalog.GlobalMatchStats(ctx)
		if err != nil {
			http.Error(w, "Match stats temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, stats, "Match stats temporarily unavailable")
	}
}

func handlePlaceLikeRanking(catalog catalogSource, users userSource, key []byte, global bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var userID int64
		if global {
			if tgUser, ok := telegramUser(r.Header.Get("X-Telegram-Init-Data"), key, time.Now()); ok {
				userID = tgUser.ID
			} else if pid, ok := panelTokenUser(r.Header.Get(panelTokenHeader), key, time.Now()); ok {
				userID = pid
			}
		} else {
			tgUser, ok := authTelegramUser(w, r, users, key)
			if !ok {
				return
			}
			userID = tgUser.ID
		}
		query := r.URL.Query()
		var cityID int64
		if raw := query.Get("city"); raw != "" {
			value, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || value < 0 {
				http.Error(w, "Invalid city", http.StatusBadRequest)
				return
			}
			cityID = value
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		ranks, err := catalog.PlaceLikeRanking(ctx, userID, global, cityID)
		if err != nil {
			http.Error(w, "Discover temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		if ranks == nil {
			ranks = []domain.PlaceLikeRank{}
		}
		writeJSON(w, ranks, "Discover temporarily unavailable")
	}
}

func handlePlaceLike(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req struct {
			PlaceID int64 `json:"place_id"`
			Value   int   `json:"value"`
		}
		if r.ContentLength > 0 {
			if !decodeJSON(w, r, &req, 4096) {
				return
			}
		} else {
			q := r.URL.Query()
			pid, err := strconv.ParseInt(q.Get("place_id"), 10, 64)
			if err != nil {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			req.PlaceID = pid
			v, err := strconv.Atoi(q.Get("value"))
			if err != nil {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			req.Value = v
		}
		placeID := req.PlaceID
		value := req.Value
		if placeID <= 0 || (value != 1 && value != -1 && value != 0) {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		if value == 0 {
			if err := catalog.RemovePlaceLike(ctx, tgUser.ID, placeID); err != nil {
				writeCatalogErr(w, err, "Place not found", "Invalid request", "Action temporarily unavailable")
				return
			}
		} else {
			if err := catalog.SetPlaceLike(ctx, tgUser.ID, placeID, int8(value)); err != nil {
				writeCatalogErr(w, err, "Place not found", "Invalid request", "Action temporarily unavailable")
				return
			}
		}
		writeJSON(w, map[string]bool{"ok": true}, "Action temporarily unavailable")
	}
}

func handlePlaceEdit(catalog catalogSource, users userSource, botUsername string, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req editPlaceRequest
		if !decodeJSON(w, r, &req, 4096) {
			return
		}
		if req.PlaceID <= 0 {
			http.Error(w, "Invalid place", http.StatusBadRequest)
			return
		}
		if (req.Lat == nil) != (req.Lon == nil) {
			http.Error(w, "Coordinates come in pair", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Edit temporarily unavailable") {
			return
		}
		point := (*domain.Point)(nil)
		if req.Lat != nil {
			point = &domain.Point{Lat: *req.Lat, Lon: *req.Lon}
		}
		edit := appcatalog.PlaceEdit{Name: req.Name, Address: req.Address, CityID: req.CityID}
		if point != nil {
			edit.Lat, edit.Lon = &point.Lat, &point.Lon
		}
		if err := catalog.EditPlace(ctx, tgUser.ID, req.PlaceID, edit); err != nil {
			if errors.Is(err, domain.ErrForeignContent) {
				http.Error(w, "Place has contributions from other users", http.StatusForbidden)
				return
			}
			writeCatalogErr(w, err, "Place not found", "Invalid place", "Edit temporarily unavailable")
			return
		}
		writePlaceDetailBody(ctx, w, catalog, users, botUsername, req.PlaceID, r, key)
	}
}

func handlePlaceDelete(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		q := r.URL.Query()
		placeRaw := q.Get("place_id")
		if len(q) != 1 || placeRaw == "" {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		placeID, err := strconv.ParseInt(placeRaw, 10, 64)
		if err != nil || placeID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Delete temporarily unavailable") {
			return
		}
		if err := catalog.DeletePlace(ctx, tgUser.ID, placeID); err != nil {
			if errors.Is(err, domain.ErrForeignContent) {
				http.Error(w, "Place has contributions from other users", http.StatusForbidden)
				return
			}
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Delete temporarily unavailable")
			return
		}
		writeJSON(w, map[string]bool{"deleted": true}, "Delete temporarily unavailable")
	}
}

const (
	maxPhotoUploadBytes = 5 << 20
	maxPhotoFileIDLen   = 256
)

func sniffImageType(data []byte) string {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	default:
		return ""
	}
}

func photoExtension(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	default:
		return ""
	}
}

func photoExtensionAllowed(contentType, filename string) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".jpg", ".jpeg":
		return contentType == "image/jpeg"
	case ".png":
		return contentType == "image/png"
	case ".webp":
		return contentType == "image/webp"
	default:
		return false
	}
}

func handlePhotoUpload(photos photoService, catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxPhotoUploadBytes+256*1024)
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			http.Error(w, "Expected multipart form", http.StatusBadRequest)
			return
		}
		if err := r.ParseMultipartForm(maxPhotoUploadBytes); err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				http.Error(w, "Photo too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		placeRaw, dishRaw := r.FormValue("place_id"), r.FormValue("dish_id")
		if (placeRaw == "") == (dishRaw == "") {
			http.Error(w, "Provide exactly one of place_id or dish_id", http.StatusBadRequest)
			return
		}
		var placeID, dishID int64
		if placeRaw != "" {
			placeID, err = strconv.ParseInt(placeRaw, 10, 64)
			if err == nil && placeID <= 0 {
				err = errors.New("invalid place")
			}
		} else {
			dishID, err = strconv.ParseInt(dishRaw, 10, 64)
			if err == nil && dishID <= 0 {
				err = errors.New("invalid dish")
			}
		}
		if err != nil {
			http.Error(w, "Invalid target", http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("photo")
		if err != nil {
			http.Error(w, "Missing photo", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()
		if header.Size > maxPhotoUploadBytes {
			http.Error(w, "Photo too large", http.StatusRequestEntityTooLarge)
			return
		}
		data, err := io.ReadAll(io.LimitReader(file, maxPhotoUploadBytes+1))
		if err != nil {
			http.Error(w, "Invalid photo", http.StatusBadRequest)
			return
		}
		if len(data) > maxPhotoUploadBytes {
			http.Error(w, "Photo too large", http.StatusRequestEntityTooLarge)
			return
		}
		declared, _, declaredErr := mime.ParseMediaType(header.Header.Get("Content-Type"))
		if declaredErr != nil {
			declared = ""
		}
		sniffed := sniffImageType(data)
		if sniffed == "" || declared != sniffed || !photoExtensionAllowed(sniffed, header.Filename) {
			http.Error(w, "Unsupported photo type", http.StatusUnsupportedMediaType)
			return
		}
		if photos == nil {
			http.Error(w, "Photo temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		if placeRaw != "" {
			if _, _, err := catalog.Place(ctx, placeID); err != nil {
				writeCatalogErr(w, err, "Place not found", "Invalid request", "Photo temporarily unavailable")
				return
			}
		} else {
			if _, err := catalog.Dish(ctx, dishID); err != nil {
				writeCatalogErr(w, err, "Dish not found", "Invalid request", "Photo temporarily unavailable")
				return
			}
		}
		if !registerMapUser(ctx, w, users, tgUser, "Photo temporarily unavailable") {
			return
		}
		fileID, err := photos.Upload(ctx, tgUser.ID, "photo"+photoExtension(sniffed), data)
		if err != nil {
			http.Error(w, "Photo temporarily unavailable", http.StatusBadGateway)
			return
		}
		if placeRaw != "" {
			if _, err := catalog.SavePlaceReview(ctx, tgUser.ID, placeID, "", fileID, false); err != nil {
				writeCatalogErr(w, err, "Place not found", "Invalid request", "Photo temporarily unavailable")
				return
			}
			place, _, err := catalog.Place(ctx, placeID)
			if err != nil {
				writeCatalogErr(w, err, "Place not found", "Invalid request", "Photo temporarily unavailable")
				return
			}
			writeJSON(w, reviewResponse{Reviews: buildMapReviews(place.Reviews, tgUser.ID)}, "Photo temporarily unavailable")
			return
		}
		if _, err := catalog.SaveDishReview(ctx, tgUser.ID, dishID, "", fileID, false); err != nil {
			writeCatalogErr(w, err, "Dish not found", "Invalid request", "Photo temporarily unavailable")
			return
		}
		dish, err := catalog.Dish(ctx, dishID)
		if err != nil {
			writeCatalogErr(w, err, "Dish not found", "Invalid request", "Photo temporarily unavailable")
			return
		}
		writeJSON(w, reviewResponse{Reviews: buildMapReviews(dish.Reviews, tgUser.ID)}, "Photo temporarily unavailable")
	}
}

func handlePhotoProxy(photos photoService, catalog catalogSource) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fileID := r.URL.Query().Get("file_id")
		if fileID == "" || len(fileID) > maxPhotoFileIDLen || strings.TrimSpace(fileID) != fileID {
			http.Error(w, "Invalid file_id", http.StatusBadRequest)
			return
		}
		if photos == nil {
			http.Error(w, "Photo temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		exists, err := catalog.PhotoExists(ctx, fileID)
		if err != nil {
			http.Error(w, "Photo temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		if !exists {
			http.Error(w, "Photo not found", http.StatusNotFound)
			return
		}
		data, contentType, err := photos.Bytes(ctx, fileID)
		if err != nil {
			http.Error(w, "Photo temporarily unavailable", http.StatusBadGateway)
			return
		}
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil || !strings.HasPrefix(mediaType, "image/") {
			http.Error(w, "Photo temporarily unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", mediaType)
		w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}
}

func buildMapPlaces(ctx context.Context, catalog catalogSource, viewerID int64, places []domain.Place, distances map[int64]int) []mapPlace {
	ids := make([]int64, 0, len(places))
	for _, place := range places {
		ids = append(ids, place.ID)
	}
	var myScores map[int64]domain.Score
	var saved map[int64]bool
	if viewerID > 0 && len(ids) > 0 {
		if scores, scoresErr := catalog.UserPlaceScores(ctx, viewerID); scoresErr == nil {
			myScores = scores
		}
		if set, savedErr := catalog.SavedPlaceIDs(ctx, viewerID, ids); savedErr == nil {
			saved = set
		}
	}
	var likes map[int64]domain.PlaceLikeCounts
	if len(ids) > 0 {
		if counts, countsErr := catalog.PlaceLikeCountsBulk(ctx, ids); countsErr == nil {
			likes = counts
		}
	}
	return cityMarkers(places, distances, myScores, saved, likes)
}

func handleRate(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req rateRequest
		if !decodeJSON(w, r, &req, 1024) {
			return
		}
		if (req.PlaceID > 0) == (req.DishID > 0) || req.PlaceID < 0 || req.DishID < 0 || req.Score < domain.MinScore || req.Score > domain.MaxScore {
			http.Error(w, "Invalid rating", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Rating temporarily unavailable") {
			return
		}
		if req.DishID > 0 {
			if err := catalog.RateDish(ctx, tgUser.ID, req.DishID, req.Score); err != nil {
				writeCatalogErr(w, err, "Dish not found", "Invalid rating", "Rating temporarily unavailable")
				return
			}
			_ = users.RecordEvent(ctx, tgUser.ID, domain.EventRatingSaved, "map", false)
			writeDishRateResponse(ctx, w, catalog, req.DishID, req.Score)
			return
		}
		if err := catalog.RatePlace(ctx, tgUser.ID, req.PlaceID, req.Score); err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid rating", "Rating temporarily unavailable")
			return
		}
		_ = users.RecordEvent(ctx, tgUser.ID, domain.EventRatingSaved, "map", false)
		writePlaceRateResponse(ctx, w, catalog, req.PlaceID, req.Score)
	}
}

func handleDeleteRate(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		q := r.URL.Query()
		placeRaw, dishRaw := q.Get("place_id"), q.Get("dish_id")
		if (placeRaw != "") == (dishRaw != "") {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if dishRaw != "" {
			dishID, err := strconv.ParseInt(dishRaw, 10, 64)
			if err != nil || dishID <= 0 {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			if !registerMapUser(ctx, w, users, tgUser, "Rating temporarily unavailable") {
				return
			}
			if err := catalog.DeleteDishRating(ctx, tgUser.ID, dishID); err != nil && !errors.Is(err, domain.ErrNotFound) {
				writeCatalogErr(w, err, "Dish not found", "Invalid request", "Rating temporarily unavailable")
				return
			}
			writeDishRateResponse(ctx, w, catalog, dishID, 0)
			return
		}
		placeID, err := strconv.ParseInt(placeRaw, 10, 64)
		if err != nil || placeID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if !registerMapUser(ctx, w, users, tgUser, "Rating temporarily unavailable") {
			return
		}
		if err := catalog.DeletePlaceRating(ctx, tgUser.ID, placeID); err != nil && !errors.Is(err, domain.ErrNotFound) {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Rating temporarily unavailable")
			return
		}
		writePlaceRateResponse(ctx, w, catalog, placeID, 0)
	}
}

func handleDeleteDish(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		q := r.URL.Query()
		dishRaw := q.Get("dish_id")
		if dishRaw == "" {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		dishID, err := strconv.ParseInt(dishRaw, 10, 64)
		if err != nil || dishID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Dish temporarily unavailable") {
			return
		}
		if err := catalog.DeleteDish(ctx, tgUser.ID, dishID); err != nil && !errors.Is(err, domain.ErrNotFound) {
			writeCatalogErr(w, err, "Dish not found", "Invalid request", "Dish temporarily unavailable")
			return
		}
		writeJSON(w, map[string]bool{"deleted": true}, "Dish temporarily unavailable")
	}
}

func handleSavePlace(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req savePlaceRequest
		if !decodeJSON(w, r, &req, 1024) {
			return
		}
		if req.PlaceID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		saved, err := catalog.ToggleSavedPlace(ctx, tgUser.ID, req.PlaceID)
		if err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Action temporarily unavailable")
			return
		}
		writeJSON(w, savePlaceResponse{PlaceID: req.PlaceID, Saved: saved}, "Action temporarily unavailable")
	}
}

func handleAddDish(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req addDishRequest
		if !decodeJSON(w, r, &req, 2048) {
			return
		}
		if req.PlaceID <= 0 || strings.TrimSpace(req.Name) == "" {
			http.Error(w, "Invalid dish", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		dishID, err := catalog.AddDish(ctx, tgUser.ID, req.PlaceID, req.Name, req.Price)
		if err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid dish", "Action temporarily unavailable")
			return
		}
		_, dishes, err := catalog.Place(ctx, req.PlaceID)
		if err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Action temporarily unavailable")
			return
		}
		dishScores, _ := catalog.UserPlaceDishScores(ctx, tgUser.ID, req.PlaceID)
		writeJSON(w, addDishResponse{DishID: dishID, Dishes: buildMapDishes(dishes, dishScores, tgUser.ID)}, "Action temporarily unavailable")
	}
}

func handleUpdateDishPrice(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req updatePriceRequest
		if !decodeJSON(w, r, &req, 1024) {
			return
		}
		if req.DishID <= 0 || strings.TrimSpace(req.Price) == "" {
			http.Error(w, "Invalid price", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		if err := catalog.UpdateDishPrice(ctx, tgUser.ID, req.DishID, req.Price); err != nil {
			writeCatalogErr(w, err, "Dish not found", "Invalid price", "Action temporarily unavailable")
			return
		}
		dish, err := catalog.Dish(ctx, req.DishID)
		if err != nil {
			writeCatalogErr(w, err, "Dish not found", "Invalid request", "Action temporarily unavailable")
			return
		}
		myScore, _ := catalog.UserDishScore(ctx, tgUser.ID, dish.ID)
		writeJSON(w, toMapDish(dish, myScore, tgUser.ID), "Action temporarily unavailable")
	}
}

func handleReview(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		var req reviewRequest
		if !decodeJSON(w, r, &req, 2048) {
			return
		}
		if (req.PlaceID > 0) == (req.DishID > 0) || req.PlaceID < 0 || req.DishID < 0 || (strings.TrimSpace(req.Text) == "" && !req.ClearPhoto) {
			http.Error(w, "Invalid review", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Action temporarily unavailable") {
			return
		}
		if req.DishID > 0 {
			if _, err := catalog.SaveDishReview(ctx, tgUser.ID, req.DishID, req.Text, "", req.ClearPhoto); err != nil {
				writeCatalogErr(w, err, "Dish not found", "Invalid review", "Action temporarily unavailable")
				return
			}
			dish, err := catalog.Dish(ctx, req.DishID)
			if err != nil {
				writeCatalogErr(w, err, "Dish not found", "Invalid request", "Action temporarily unavailable")
				return
			}
			writeJSON(w, reviewResponse{Reviews: buildMapReviews(dish.Reviews, tgUser.ID)}, "Action temporarily unavailable")
			return
		}
		if _, err := catalog.SavePlaceReview(ctx, tgUser.ID, req.PlaceID, req.Text, "", req.ClearPhoto); err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid review", "Action temporarily unavailable")
			return
		}
		place, _, err := catalog.Place(ctx, req.PlaceID)
		if err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Action temporarily unavailable")
			return
		}
		writeJSON(w, reviewResponse{Reviews: buildMapReviews(place.Reviews, tgUser.ID)}, "Action temporarily unavailable")
	}
}

func handleDeleteReview(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tgUser, ok := authTelegramUser(w, r, users, key)
		if !ok {
			return
		}
		q := r.URL.Query()
		placeRaw, dishRaw := q.Get("place_id"), q.Get("dish_id")
		if (placeRaw != "") == (dishRaw != "") {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, tgUser, "Review temporarily unavailable") {
			return
		}
		if dishRaw != "" {
			dishID, err := strconv.ParseInt(dishRaw, 10, 64)
			if err != nil || dishID <= 0 {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			if err := catalog.HideDishReview(ctx, dishID, tgUser.ID); err != nil && !errors.Is(err, domain.ErrNotFound) {
				writeCatalogErr(w, err, "Dish not found", "Invalid request", "Review temporarily unavailable")
				return
			}
			dish, err := catalog.Dish(ctx, dishID)
			if err != nil {
				writeCatalogErr(w, err, "Dish not found", "Invalid request", "Review temporarily unavailable")
				return
			}
			writeJSON(w, reviewResponse{Reviews: buildMapReviews(dish.Reviews, tgUser.ID)}, "Review temporarily unavailable")
			return
		}
		placeID, err := strconv.ParseInt(placeRaw, 10, 64)
		if err != nil || placeID <= 0 {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if err := catalog.HidePlaceReview(ctx, placeID, tgUser.ID); err != nil && !errors.Is(err, domain.ErrNotFound) {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Review temporarily unavailable")
			return
		}
		place, _, err := catalog.Place(ctx, placeID)
		if err != nil {
			writeCatalogErr(w, err, "Place not found", "Invalid request", "Review temporarily unavailable")
			return
		}
		writeJSON(w, reviewResponse{Reviews: buildMapReviews(place.Reviews, tgUser.ID)}, "Place temporarily unavailable")
	}
}

func optionalViewerID(ctx context.Context, r *http.Request, users userSource, key []byte) int64 {
	if rawInit := r.Header.Get("X-Telegram-Init-Data"); rawInit != "" {
		if tgUser, ok := telegramUser(rawInit, key, time.Now()); ok {
			syncMiniAppHeader(ctx, r, users, tgUser.ID)
			return tgUser.ID
		}
	}
	if userID, ok := panelTokenUser(r.Header.Get(panelTokenHeader), key, time.Now()); ok {
		return userID
	}
	return 0
}

func syncMiniAppHeader(ctx context.Context, r *http.Request, users userSource, userID int64) {
	if users == nil || userID <= 0 {
		return
	}
	if ver := strings.TrimSpace(r.Header.Get("X-Telegram-WebApp-Version")); ver != "" {
		_ = users.RecordMiniAppOpen(ctx, userID, ver)
	}
}

func authTelegramUser(w http.ResponseWriter, r *http.Request, users userSource, key []byte) (domain.User, bool) {
	if tgUser, ok := telegramUser(r.Header.Get("X-Telegram-Init-Data"), key, time.Now()); ok {
		return tgUser, true
	}
	if userID, ok := panelTokenUser(r.Header.Get(panelTokenHeader), key, time.Now()); ok && users != nil {
		if u, found, err := users.User(r.Context(), userID); err == nil && found {
			return u, true
		}
	}
	http.Error(w, "Open the map from Telegram", http.StatusUnauthorized)
	return domain.User{}, false
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
			return false
		}
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return false
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func registerMapUser(ctx context.Context, w http.ResponseWriter, users userSource, tgUser domain.User, unavailableMsg string) bool {
	if users == nil {
		http.Error(w, unavailableMsg, http.StatusServiceUnavailable)
		return false
	}
	if _, _, err := users.Register(ctx, tgUser, "src_map"); err != nil {
		http.Error(w, unavailableMsg, http.StatusServiceUnavailable)
		return false
	}
	return true
}

func writeCatalogErr(w http.ResponseWriter, err error, notFoundMsg, validationMsg, fallbackMsg string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		http.Error(w, notFoundMsg, http.StatusNotFound)
	case errors.Is(err, domain.ErrRateLimit), errors.Is(err, domain.ErrContributionLimit):
		http.Error(w, "Daily limit reached", http.StatusTooManyRequests)
	case errors.Is(err, domain.ErrValidation):
		http.Error(w, validationMsg, http.StatusBadRequest)
	default:
		http.Error(w, fallbackMsg, http.StatusServiceUnavailable)
	}
}

func writeJSON(w http.ResponseWriter, payload any, unavailableMsg string) {
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, unavailableMsg, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func writePlaceRateResponse(ctx context.Context, w http.ResponseWriter, catalog catalogSource, placeID int64, myScore domain.Score) {
	place, _, err := catalog.Place(ctx, placeID)
	if err != nil {
		writeCatalogErr(w, err, "Place not found", "Invalid request", "Rating temporarily unavailable")
		return
	}
	writeJSON(w, rateResponse{
		PlaceID:   place.ID,
		Score:     place.Rating.Score,
		Count:     place.Rating.Count,
		MyScore:   myScore,
		Uncertain: place.NeedsShawarmaConfirmation(),
	}, "Rating temporarily unavailable")
}

func writeDishRateResponse(ctx context.Context, w http.ResponseWriter, catalog catalogSource, dishID int64, myScore domain.Score) {
	dish, err := catalog.Dish(ctx, dishID)
	if err != nil {
		writeCatalogErr(w, err, "Dish not found", "Invalid request", "Rating temporarily unavailable")
		return
	}
	writeJSON(w, rateResponse{
		DishID:  dish.ID,
		Score:   dish.Rating.Score,
		Count:   dish.Rating.Count,
		MyScore: myScore,
	}, "Rating temporarily unavailable")
}

func buildMapReviews(reviews []domain.Review, viewerID int64) []mapReview {
	out := make([]mapReview, 0, len(reviews))
	for _, rv := range reviews {
		out = append(out, mapReview{
			Author:      rv.Author,
			Score:       rv.Score,
			Text:        rv.Text,
			Mine:        viewerID > 0 && rv.UserID == viewerID,
			PhotoFileID: rv.PhotoFileID,
		})
	}
	return out
}

func buildMapDishes(dishes []domain.Dish, myScores map[int64]domain.Score, viewerID int64) []mapDish {
	out := make([]mapDish, 0, len(dishes))
	for _, d := range dishes {
		out = append(out, toMapDish(d, myScores[d.ID], viewerID))
	}
	return out
}

func toMapDish(d domain.Dish, myScore domain.Score, viewerID int64) mapDish {
	var price string
	var priceUpdatedAt int64
	if d.Price != nil {
		price = d.Price.String()
		if d.PriceUpdatedAt != nil && !d.PriceUpdatedAt.IsZero() {
			priceUpdatedAt = d.PriceUpdatedAt.Unix()
		}
	}
	return mapDish{
		ID:             d.ID,
		Name:           d.Name,
		Price:          price,
		PriceUpdatedAt: priceUpdatedAt,
		Score:          d.Rating.Score,
		MyScore:        myScore,
		Count:          d.Rating.Count,
		Mine:           viewerID > 0 && d.CreatedBy == viewerID,
		Reviews:        buildMapReviews(d.Reviews, viewerID),
	}
}

func toMapPlace(place domain.Place, myScore domain.Score, distances map[int64]int, saved bool, likes domain.PlaceLikeCounts) mapPlace {
	latinName := place.LatinName()
	item := mapPlace{
		ID:        place.ID,
		Name:      place.Name,
		LatinName: latinName,
		Aliases:   placeSearchAliases(place, latinName),
		Address:   place.Address,
		Score:     place.Rating.Score,
		MyScore:   myScore,
		Count:     place.Rating.Count,
		Uncertain: place.NeedsShawarmaConfirmation(),
		Saved:     saved,
		Likes:     likes.Likes,
		Dislikes:  likes.Dislikes,
	}
	if place.Point != nil {
		lat, lon := place.Point.Lat, place.Point.Lon
		item.Lat = &lat
		item.Lon = &lon
		if distance, ok := distances[place.ID]; ok {
			item.Distance = &distance
		}
	}
	return item
}

func placeSearchAliases(place domain.Place, latinName string) []string {
	candidates := domain.TransliterateAliases(place.Name, place.Aliases, 0)
	if len(candidates) == 0 {
		return nil
	}
	name := strings.TrimSpace(place.Name)
	latin := strings.TrimSpace(latinName)
	out := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		trimmed := strings.TrimSpace(candidate)
		if trimmed == "" || strings.EqualFold(trimmed, name) || (latin != "" && strings.EqualFold(trimmed, latin)) {
			continue
		}
		dup := false
		for _, existing := range out {
			if strings.EqualFold(trimmed, existing) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cityMarkers(places []domain.Place, distances map[int64]int, myScores map[int64]domain.Score, saved map[int64]bool, likes map[int64]domain.PlaceLikeCounts) []mapPlace {
	pinned := make([]mapPlace, 0, len(places))
	var unpinned []mapPlace
	for _, place := range places {
		if strings.TrimSpace(place.Name) == "" {
			continue
		}
		item := toMapPlace(place, myScores[place.ID], distances, saved[place.ID], likes[place.ID])
		if place.Point == nil {
			unpinned = append(unpinned, item)
			continue
		}
		pinned = append(pinned, item)
	}
	if len(distances) != 0 {
		slices.SortStableFunc(pinned, func(a, b mapPlace) int {
			switch {
			case a.Distance == nil && b.Distance == nil:
				return 0
			case a.Distance == nil:
				return 1
			case b.Distance == nil:
				return -1
			default:
				return cmp.Compare(*a.Distance, *b.Distance)
			}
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
	slices.Sort(fields)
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
