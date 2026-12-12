package mapweb

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	appcatalog "github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

const workspaceUnavailable = "Action temporarily unavailable"

type workspaceCity struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type workspaceCities struct {
	Cities      []workspaceCity `json:"cities"`
	PreferredID int64           `json:"preferred_id"`
	Preferred   *workspaceCity  `json:"preferred,omitempty"`
	Page        int             `json:"page"`
	Pages       int             `json:"pages"`
}

type workspaceRating struct {
	ID      int64        `json:"id"`
	PlaceID int64        `json:"place_id"`
	Kind    string       `json:"kind"`
	Name    string       `json:"name"`
	Score   domain.Score `json:"score"`
	Context string       `json:"context,omitempty"`
	City    string       `json:"city,omitempty"`
}

type workspaceSaved struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address,omitempty"`
}

type workspaceProfile struct {
	PublicName        bool              `json:"public_name"`
	Language          domain.Lang       `json:"language"`
	PreferredID       int64             `json:"preferred_id"`
	Preferred         *workspaceCity    `json:"preferred,omitempty"`
	RatingsCount      int               `json:"ratings_count"`
	PlacesAdded       int               `json:"places_added"`
	PioneeredCount    int               `json:"pioneered_count"`
	PhotoReviewsCount int               `json:"photo_reviews_count"`
	TextReviewsCount  int               `json:"text_reviews_count"`
	DishRatingsCount  int               `json:"dish_ratings_count"`
	CitiesRatedCount  int               `json:"cities_rated_count"`
	Rank              int               `json:"rank"`
	NextRank          int               `json:"next_rank"`
	Badges            []int             `json:"badges"`
	Ratings           []workspaceRating `json:"ratings"`
	Saved             []workspaceSaved  `json:"saved"`
}

func workspaceViewer(w http.ResponseWriter, r *http.Request, users userSource, key []byte) (domain.User, bool) {
	w.Header().Set("Cache-Control", "no-store")
	return authTelegramUser(w, r, users, key)
}

func workspacePreferredCity(ctx context.Context, catalog catalogSource, userID int64) (*workspaceCity, error) {
	city, err := catalog.PreferredCity(ctx, userID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	if city.ID == 0 {
		return nil, nil
	}
	return &workspaceCity{ID: city.ID, Name: city.Name}, nil
}

func handleWorkspaceCities(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := workspaceViewer(w, r, users, key)
		if !ok {
			return
		}
		q := r.URL.Query()
		for field, values := range q {
			if (field != "q" && field != "page") || len(values) != 1 {
				http.Error(w, "Invalid city filter", http.StatusBadRequest)
				return
			}
		}
		search := strings.TrimSpace(q.Get("q"))
		page := 1
		if raw := q.Get("page"); raw != "" {
			var err error
			page, err = strconv.Atoi(raw)
			if err != nil || page < 1 || page > 1000 || search != "" {
				http.Error(w, "Invalid city page", http.StatusBadRequest)
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		var cities []domain.CityStat
		var err error
		result := workspaceCities{Page: 1, Pages: 1}
		if search != "" {
			cities, err = catalog.FindCities(ctx, search)
		} else {
			var actualPage, total int
			cities, actualPage, total, err = catalog.CitiesPage(ctx, page-1, appcatalog.ListLimit)
			result.Page = actualPage + 1
			result.Pages = max(1, (total+appcatalog.ListLimit-1)/appcatalog.ListLimit)
		}
		if err != nil {
			writeCatalogErr(w, err, "City not found", "Invalid city filter", workspaceUnavailable)
			return
		}
		result.Preferred, err = workspacePreferredCity(ctx, catalog, u.ID)
		if err != nil {
			http.Error(w, workspaceUnavailable, http.StatusServiceUnavailable)
			return
		}
		if result.Preferred != nil {
			result.PreferredID = result.Preferred.ID
		}
		result.Cities = make([]workspaceCity, 0, len(cities))
		for _, city := range cities {
			result.Cities = append(result.Cities, workspaceCity{ID: city.ID, Name: city.Name})
		}
		writeJSON(w, result, workspaceUnavailable)
	}
}

func handleWorkspaceCity(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := workspaceViewer(w, r, users, key)
		if !ok {
			return
		}
		var req struct {
			CityID int64 `json:"city_id"`
		}
		if !decodeJSON(w, r, &req, 256) {
			return
		}
		if req.CityID <= 0 {
			http.Error(w, "Invalid city", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, u, workspaceUnavailable) {
			return
		}
		if err := catalog.SetPreferredCity(ctx, u.ID, req.CityID); err != nil {
			writeCatalogErr(w, err, "City not found", "Invalid city", workspaceUnavailable)
			return
		}
		writeJSON(w, map[string]bool{"ok": true}, workspaceUnavailable)
	}
}

func handleWorkspaceAddPlace(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := workspaceViewer(w, r, users, key)
		if !ok {
			return
		}
		var req struct {
			CityID         int64    `json:"city_id"`
			Name           string   `json:"name"`
			Address        string   `json:"address"`
			Lat            *float64 `json:"lat"`
			Lon            *float64 `json:"lon"`
			ConfirmedPoint bool     `json:"confirmed_point"`
		}
		if !decodeJSON(w, r, &req, 4096) {
			return
		}
		if req.CityID <= 0 || strings.TrimSpace(req.Name) == "" {
			http.Error(w, "Invalid place", http.StatusBadRequest)
			return
		}
		var point *domain.Point
		if req.Lat != nil || req.Lon != nil || req.ConfirmedPoint {
			if req.Lat == nil || req.Lon == nil || !req.ConfirmedPoint ||
				math.IsNaN(*req.Lat) || math.IsNaN(*req.Lon) || *req.Lat < -90 || *req.Lat > 90 || *req.Lon < -180 || *req.Lon > 180 {
				http.Error(w, "Invalid coordinates", http.StatusBadRequest)
				return
			}
			point = &domain.Point{Lat: *req.Lat, Lon: *req.Lon}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		if _, err := catalog.City(ctx, req.CityID); err != nil {
			writeCatalogErr(w, err, "City not found", "Invalid city", workspaceUnavailable)
			return
		}
		if !registerMapUser(ctx, w, users, u, workspaceUnavailable) {
			return
		}
		id, err := catalog.AddPlace(ctx, u.ID, req.CityID, req.Name, req.Address, point)
		if err != nil {
			writeCatalogErr(w, err, "City not found", "Invalid place", workspaceUnavailable)
			return
		}
		writeJSON(w, map[string]int64{"id": id}, workspaceUnavailable)
	}
}

func handleWorkspaceProfile(catalog catalogSource, users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := workspaceViewer(w, r, users, key)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		profile, err := users.Profile(ctx, u.ID)
		if errors.Is(err, domain.ErrNotFound) {
			if !registerMapUser(ctx, w, users, u, workspaceUnavailable) {
				return
			}
			profile, err = users.Profile(ctx, u.ID)
		}
		if err != nil {
			http.Error(w, workspaceUnavailable, http.StatusServiceUnavailable)
			return
		}
		preferred, err := workspacePreferredCity(ctx, catalog, u.ID)
		if err != nil {
			http.Error(w, workspaceUnavailable, http.StatusServiceUnavailable)
			return
		}
		ratings, err := catalog.UserRatings(ctx, u.ID)
		if err != nil {
			http.Error(w, workspaceUnavailable, http.StatusServiceUnavailable)
			return
		}
		saved, err := catalog.SavedPlaces(ctx, u.ID)
		if err != nil {
			http.Error(w, workspaceUnavailable, http.StatusServiceUnavailable)
			return
		}
		lang := users.ResolveLang(ctx, u.ID, u.LanguageCode)
		rank, next := profile.Rank()
		result := workspaceProfile{
			PublicName: profile.PublicName, Language: lang, Preferred: preferred,
			RatingsCount: profile.RatingsCount, PlacesAdded: profile.PlacesAdded, PioneeredCount: profile.PioneeredCount,
			PhotoReviewsCount: profile.PhotoReviewsCount, TextReviewsCount: profile.TextReviewsCount,
			DishRatingsCount: profile.DishRatingsCount, CitiesRatedCount: profile.CitiesRatedCount,
			Rank: rank, NextRank: next, Badges: make([]int, 0, domain.BadgeCount),
			Ratings: make([]workspaceRating, 0, len(ratings)), Saved: make([]workspaceSaved, 0, len(saved)),
		}
		if preferred != nil {
			result.PreferredID = preferred.ID
		}
		for _, badge := range profile.Badges() {
			result.Badges = append(result.Badges, int(badge))
		}
		for _, rating := range ratings {
			kind := "dish"
			if rating.Place {
				kind = "place"
			}
			result.Ratings = append(result.Ratings, workspaceRating{
				ID: rating.ID, PlaceID: rating.PlaceID, Kind: kind, Name: rating.DisplayName(lang), Score: rating.Score,
				Context: rating.DisplayContext(lang), City: rating.City,
			})
		}
		for _, place := range saved {
			result.Saved = append(result.Saved, workspaceSaved{ID: place.ID, Name: place.DisplayName(lang), Address: place.Address})
		}
		writeJSON(w, result, workspaceUnavailable)
	}
}

func handleWorkspaceProfileUpdate(users userSource, key []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok := workspaceViewer(w, r, users, key)
		if !ok {
			return
		}
		var req struct {
			PublicName *bool   `json:"public_name"`
			Language   *string `json:"language"`
		}
		if !decodeJSON(w, r, &req, 256) {
			return
		}
		if (req.PublicName == nil) == (req.Language == nil) {
			http.Error(w, "Invalid profile settings", http.StatusBadRequest)
			return
		}
		if req.Language != nil {
			if _, err := domain.ParseLang(*req.Language); err != nil {
				http.Error(w, "Invalid language", http.StatusBadRequest)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		if !registerMapUser(ctx, w, users, u, workspaceUnavailable) {
			return
		}
		var err error
		if req.Language != nil {
			_, err = users.SetLang(ctx, u.ID, *req.Language)
		} else {
			err = users.SetPublicName(ctx, u.ID, *req.PublicName)
		}
		if err != nil {
			writeCatalogErr(w, err, "Profile not found", "Invalid profile settings", workspaceUnavailable)
			return
		}
		writeJSON(w, map[string]bool{"ok": true}, workspaceUnavailable)
	}
}
