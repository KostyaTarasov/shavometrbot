package telegram

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const updateTimeout = 15 * time.Second

type Users interface {
	Register(ctx context.Context, u domain.User, payload string) error
	Stats(ctx context.Context, userID int64) (domain.UserStats, error)
	IsAdmin(userID int64) bool
}

type Catalog interface {
	Locate(context.Context, domain.Point) (domain.City, error)
	LocateUser(ctx context.Context, userID int64, p domain.Point) (domain.City, error)
	FindAddress(ctx context.Context, address string) (domain.Point, domain.City, error)
	Nearby(ctx context.Context, userID int64, p domain.Point) ([]domain.Place, error)
	AddPlace(ctx context.Context, userID, cityID int64, name, address string, p *domain.Point) (int64, error)
	AddDish(ctx context.Context, userID, placeID int64, name, price string) (int64, error)
	CanRate(ctx context.Context, userID, cityID int64) error
	RatePlace(ctx context.Context, userID, placeID int64, s domain.Score) error
	RateDish(ctx context.Context, userID, dishID int64, s domain.Score) error
	ReportPlace(ctx context.Context, userID, placeID int64) error
	ReportDish(ctx context.Context, userID, dishID int64) error
	Place(ctx context.Context, id int64) (domain.Place, []domain.Dish, error)
	Dish(ctx context.Context, id int64) (domain.Dish, error)
	Cities(context.Context) ([]domain.CityStat, error)
	CityTop(ctx context.Context, cityID int64) (domain.City, []domain.Place, error)
	HidePlace(ctx context.Context, placeID int64) error
	HideDish(ctx context.Context, dishID int64) error
	MergePlace(ctx context.Context, targetID, duplicateID int64) error
}

type step int

const (
	stepNone step = iota
	stepPlaceWhere
	stepPlaceName
	stepDishName
	stepDishPrice
	stepConfirmCity
	stepPlaceScore
	stepDishScore
)

type dialog struct {
	step      step
	city      domain.City
	point     *domain.Point
	address   string
	targetID  int64
	dishName  string
	ratePlace bool
	last      *domain.Point
}

type Handler struct {
	users   Users
	catalog Catalog
	logger  *slog.Logger

	mu      sync.Mutex
	dialogs map[int64]dialog
}

func New(users Users, catalog Catalog, logger *slog.Logger) *Handler {
	return &Handler{users: users, catalog: catalog, logger: logger, dialogs: map[int64]dialog{}}
}

func (h *Handler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	switch {
	case update.Message != nil && update.Message.From != nil && update.Message.Chat.Type == models.ChatTypePrivate:
		h.onMessage(ctx, b, update.Message)
	case update.CallbackQuery != nil:
		q := update.CallbackQuery
		if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID}); err != nil {
			h.logger.WarnContext(ctx, "не удалось ответить на нажатие", "event", "callback_answer_failed", "user_id", q.From.ID, "error_kind", ErrorKind(err))
		}
		if h.register(ctx, &q.From, "") {
			h.onCallback(ctx, b, q.From.ID, q.Data)
		}
	}
}

func (h *Handler) register(ctx context.Context, u *models.User, payload string) bool {
	err := h.users.Register(ctx, domain.User{ID: u.ID, Username: u.Username, FirstName: u.FirstName}, payload)
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось сохранить пользователя", "event", "registration_failed", "user_id", u.ID, "error_kind", ErrorKind(err))
	}
	return err == nil
}

func (h *Handler) onMessage(ctx context.Context, b *bot.Bot, msg *models.Message) {
	userID := msg.From.ID
	text := strings.TrimSpace(msg.Text)
	command, payload, _ := strings.Cut(text, " ")
	if command != "/start" {
		payload = ""
	}
	if !h.register(ctx, msg.From, payload) {
		return
	}
	d := h.dialog(userID)
	if msg.Venue != nil {
		msg.Location = &msg.Venue.Location
	}
	if msg.Location != nil {
		p := domain.Point{Lat: msg.Location.Latitude, Lon: msg.Location.Longitude}
		switch d.step {
		case stepPlaceWhere:
			h.placeAt(ctx, b, userID, p, msg.Venue)
		case stepConfirmCity:
			h.confirmCity(ctx, b, userID, d, p)
		default:
			h.nearby(ctx, b, userID, p)
		}
		return
	}
	if command == "/start" {
		h.logger.InfoContext(ctx, "пользователь запустил бота", "event", "bot_start", "user_id", userID)
		h.reset(userID)
		h.send(ctx, b, userID, view{welcomeText, mainMenu()})
		return
	}
	switch text {
	case "/stats":
		stats, err := h.users.Stats(ctx, userID)
		switch {
		case errors.Is(err, user.ErrForbidden):
			h.send(ctx, b, userID, view{statsForbiddenText, nil})
		case err != nil:
			h.logger.ErrorContext(ctx, "не удалось собрать отчёт", "event", "stats_failed", "user_id", userID, "error_kind", ErrorKind(err))
			h.send(ctx, b, userID, view{internalErrorText, nil})
		default:
			h.send(ctx, b, userID, statsView(stats))
		}
		return
	case "/cancel":
		h.reset(userID)
		h.send(ctx, b, userID, view{cancelledText, mainMenu()})
		return
	case btnCities:
		h.reset(userID)
		h.cities(ctx, b, userID)
		return
	case btnAdd:
		h.startPlace(ctx, b, userID)
		return
	}
	switch d.step {
	case stepPlaceWhere:
		p, city, err := h.catalog.FindAddress(ctx, text)
		if errors.Is(err, domain.ErrNotFound) {
			h.send(ctx, b, userID, view{addressNotFound, cancelKeyboard()})
			return
		}
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.askPlaceName(ctx, b, userID, dialog{step: stepPlaceName, city: city, point: &p, address: text})
	case stepPlaceName:
		h.savePlace(ctx, b, userID, d, text)
	case stepDishName:
		d.step, d.dishName = stepDishPrice, text
		h.setDialog(userID, d)
		h.send(ctx, b, userID, view{fmt.Sprintf(askDishPriceText, html.EscapeString(text)), cancelKeyboard()})
	case stepDishPrice:
		id, err := h.catalog.AddDish(ctx, userID, d.targetID, d.dishName, text)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.logger.InfoContext(ctx, "добавлено блюдо", "event", "dish_added", "user_id", userID, "place_id", d.targetID, "dish_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{dishSavedText, mainMenu()})
		h.showPlace(ctx, b, userID, d.targetID)
	case stepPlaceScore, stepDishScore:
		score, err := domain.ParseScore(text)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.saveScore(ctx, b, userID, d.step == stepPlaceScore, d.targetID, score)
	default:
		h.send(ctx, b, userID, view{helpText, mainMenu()})
	}
}

func (h *Handler) onCallback(ctx context.Context, b *bot.Bot, userID int64, data string) {
	action, arg, _ := strings.Cut(data, ":")
	idText, extra, _ := strings.Cut(arg, ":")
	id, _ := strconv.ParseInt(idText, 10, 64)
	switch action {
	case "x":
		h.reset(userID)
		h.send(ctx, b, userID, view{cancelledText, mainMenu()})
	case "cities":
		h.cities(ctx, b, userID)
	case "c":
		c, places, err := h.catalog.CityTop(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.logger.InfoContext(ctx, "загружен топ города", "event", "city_top_loaded", "user_id", userID, "city_id", id, "result_count", len(places))
		h.send(ctx, b, userID, cityView(c, places))
	case "p":
		h.showPlace(ctx, b, userID, id)
	case "d":
		h.showDish(ctx, b, userID, id)
	case "ap":
		h.startPlace(ctx, b, userID)
	case "ah":
		h.addHere(ctx, b, userID)
	case "ad":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.setDialog(userID, dialog{step: stepDishName, targetID: id})
		h.send(ctx, b, userID, view{fmt.Sprintf(askDishNameText, html.EscapeString(place.Name)), cancelKeyboard()})
	case "rp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.startRate(ctx, b, userID, true, id, place.Name, domain.City{ID: place.CityID, Name: place.CityName})
	case "rd":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.startRate(ctx, b, userID, false, id, dish.Name, domain.City{ID: dish.CityID, Name: dish.CityName})
	case "sp", "sd":
		n, err := strconv.Atoi(extra)
		if err != nil || n < 1 || n > 5 {
			return
		}
		h.saveScore(ctx, b, userID, action == "sp", id, domain.Score(n*10))
	case "fgp", "fgd":
		h.report(ctx, b, userID, action == "fgp", id)
	case "hp", "hd", "mp", "mto":
		h.onModeration(ctx, b, userID, action, id, extra)
	}
}

func (h *Handler) onModeration(ctx context.Context, b *bot.Bot, userID int64, action string, id int64, extra string) {
	if !h.users.IsAdmin(userID) {
		h.send(ctx, b, userID, view{statsForbiddenText, nil})
		return
	}
	switch action {
	case "hp":
		if err := h.catalog.HidePlace(ctx, id); err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.logger.InfoContext(ctx, "заведение скрыто", "event", "place_hidden", "user_id", userID, "place_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{placeHiddenText, mainMenu()})
	case "hd":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		if err := h.catalog.HideDish(ctx, id); err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.logger.InfoContext(ctx, "блюдо скрыто", "event", "dish_hidden", "user_id", userID, "dish_id", id, "place_id", dish.PlaceID)
		h.reset(userID)
		h.send(ctx, b, userID, view{dishHiddenText, mainMenu()})
		h.showPlace(ctx, b, userID, dish.PlaceID)
	case "mp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		_, places, err := h.catalog.CityTop(ctx, place.CityID)
		if err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.send(ctx, b, userID, mergeView(place, places))
	case "mto":
		targetID, err := strconv.ParseInt(extra, 10, 64)
		if err != nil {
			return
		}
		if err := h.catalog.MergePlace(ctx, targetID, id); err != nil {
			h.fail(ctx, b, userID, err)
			return
		}
		h.logger.InfoContext(ctx, "заведения объединены", "event", "place_merged", "user_id", userID, "place_id", targetID, "duplicate_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{placeMergedText, mainMenu()})
		h.showPlace(ctx, b, userID, targetID)
	}
}

func (h *Handler) nearby(ctx context.Context, b *bot.Bot, userID int64, p domain.Point) {
	h.setDialog(userID, dialog{last: &p})
	places, err := h.catalog.Nearby(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "поиск рядом", "event", "nearby_search", "user_id", userID, "result_count", len(places))
	city := ""
	if len(places) == 0 {
		if c, err := h.catalog.LocateUser(ctx, userID, p); err == nil {
			city = c.Name
		} else {
			h.logger.WarnContext(ctx, "не удалось определить город", "event", "city_lookup_failed", "user_id", userID, "error_kind", ErrorKind(err))
		}
	}
	h.send(ctx, b, userID, nearbyView(places, city))
}

func (h *Handler) cities(ctx context.Context, b *bot.Bot, userID int64) {
	cities, err := h.catalog.Cities(ctx)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.send(ctx, b, userID, citiesView(cities))
}

func (h *Handler) startPlace(ctx context.Context, b *bot.Bot, userID int64) {
	h.setDialog(userID, dialog{step: stepPlaceWhere})
	h.send(ctx, b, userID, view{askPlaceWhereText, cancelKeyboard()})
}

func (h *Handler) addHere(ctx context.Context, b *bot.Bot, userID int64) {
	last := h.dialog(userID).last
	if last == nil {
		h.startPlace(ctx, b, userID)
		return
	}
	h.placeAt(ctx, b, userID, *last, nil)
}

func (h *Handler) placeAt(ctx context.Context, b *bot.Bot, userID int64, p domain.Point, venue *models.Venue) {
	city, err := h.catalog.LocateUser(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	d := dialog{step: stepPlaceName, city: city, point: &p}
	if venue != nil {
		d.address = venue.Address
		if strings.TrimSpace(venue.Title) != "" {
			h.savePlace(ctx, b, userID, d, venue.Title)
			return
		}
	}
	h.askPlaceName(ctx, b, userID, d)
}

func (h *Handler) startRate(ctx context.Context, b *bot.Bot, userID int64, place bool, id int64, name string, city domain.City) {
	err := h.catalog.CanRate(ctx, userID, city.ID)
	switch {
	case errors.Is(err, domain.ErrCityNotVisited):
		h.setDialog(userID, dialog{step: stepConfirmCity, city: city, targetID: id, dishName: name, ratePlace: place})
		h.send(ctx, b, userID, view{fmt.Sprintf(askConfirmCityText, html.EscapeString(city.Name)), cancelKeyboard()})
	case err != nil:
		h.fail(ctx, b, userID, err)
	default:
		h.promptRate(ctx, b, userID, place, id, name)
	}
}

func (h *Handler) confirmCity(ctx context.Context, b *bot.Bot, userID int64, d dialog, p domain.Point) {
	city, err := h.catalog.LocateUser(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	if city.ID != d.city.ID {
		h.reset(userID)
		h.send(ctx, b, userID, view{fmt.Sprintf(cityMismatchText, html.EscapeString(city.Name), html.EscapeString(d.city.Name)), mainMenu()})
		return
	}
	h.promptRate(ctx, b, userID, d.ratePlace, d.targetID, d.dishName)
}

func (h *Handler) promptRate(ctx context.Context, b *bot.Bot, userID int64, place bool, id int64, name string) {
	s, kind := stepDishScore, "d"
	if place {
		s, kind = stepPlaceScore, "p"
	}
	h.setDialog(userID, dialog{step: s, targetID: id})
	h.send(ctx, b, userID, rateView(name, kind, id))
}

func (h *Handler) report(ctx context.Context, b *bot.Bot, userID int64, place bool, id int64) {
	rep, target := h.catalog.ReportDish, "dish"
	if place {
		rep, target = h.catalog.ReportPlace, "place"
	}
	if err := rep(ctx, userID, id); err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "отправлена жалоба", "event", "report_submitted", "user_id", userID, "target", target, "target_id", id)
	h.send(ctx, b, userID, view{reportSavedText, nil})
}

func (h *Handler) askPlaceName(ctx context.Context, b *bot.Bot, userID int64, d dialog) {
	h.setDialog(userID, d)
	where := d.city.Name
	if d.address != "" {
		where += ", " + d.address
	}
	h.send(ctx, b, userID, view{fmt.Sprintf(askPlaceNameText, html.EscapeString(where)), cancelKeyboard()})
}

func (h *Handler) savePlace(ctx context.Context, b *bot.Bot, userID int64, d dialog, name string) {
	id, err := h.catalog.AddPlace(ctx, userID, d.city.ID, name, d.address, d.point)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "добавлено заведение", "event", "place_added", "user_id", userID, "place_id", id, "city_id", d.city.ID)
	h.reset(userID)
	h.send(ctx, b, userID, view{placeSavedText, mainMenu()})
	h.showPlace(ctx, b, userID, id)
}

func (h *Handler) saveScore(ctx context.Context, b *bot.Bot, userID int64, place bool, id int64, score domain.Score) {
	rate, show := h.catalog.RateDish, h.showDish
	target := "dish"
	if place {
		rate, show = h.catalog.RatePlace, h.showPlace
		target = "place"
	}
	if err := rate(ctx, userID, id, score); err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "сохранена оценка", "event", "rating_saved", "user_id", userID, "target", target, "target_id", id)
	h.reset(userID)
	h.send(ctx, b, userID, view{fmt.Sprintf(rateSavedText, score), mainMenu()})
	show(ctx, b, userID, id)
}

func (h *Handler) showPlace(ctx context.Context, b *bot.Bot, userID, id int64) {
	place, dishes, err := h.catalog.Place(ctx, id)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "загружена карточка заведения", "event", "place_card_loaded", "user_id", userID, "place_id", id)
	h.send(ctx, b, userID, placeView(place, dishes, h.users.IsAdmin(userID)))
}

func (h *Handler) showDish(ctx context.Context, b *bot.Bot, userID, id int64) {
	dish, err := h.catalog.Dish(ctx, id)
	if err != nil {
		h.fail(ctx, b, userID, err)
		return
	}
	h.logger.InfoContext(ctx, "загружена карточка блюда", "event", "dish_card_loaded", "user_id", userID, "dish_id", id)
	h.send(ctx, b, userID, dishView(dish, h.users.IsAdmin(userID)))
}

func (h *Handler) fail(ctx context.Context, b *bot.Bot, userID int64, err error) {
	text := internalErrorText
	switch {
	case errors.Is(err, domain.ErrValidation):
		_, reason, _ := strings.Cut(err.Error(), ": ")
		text = fmt.Sprintf(invalidText, html.EscapeString(reason))
	case errors.Is(err, domain.ErrUnsupportedCountry):
		h.logger.InfoContext(ctx, "страна не поддерживается", "event", "unsupported_country", "user_id", userID)
		text = unsupportedText
	case errors.Is(err, domain.ErrNotFound):
		text = notFoundText
	case errors.Is(err, domain.ErrRateLimit):
		h.logger.InfoContext(ctx, "превышен лимит оценок", "event", "rating_rate_limited", "user_id", userID)
		text = rateLimitText
	case errors.Is(err, domain.ErrGeoUnavailable):
		h.logger.WarnContext(ctx, "геокодер недоступен", "event", "geocoder_failed", "user_id", userID, "error_kind", ErrorKind(err))
		text = geoFailedText
	default:
		h.logger.ErrorContext(ctx, "ошибка обработки", "event", "catalog_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
	h.send(ctx, b, userID, view{text, nil})
}

func (h *Handler) send(ctx context.Context, b *bot.Bot, chatID int64, v view) {
	params := &bot.SendMessageParams{
		ChatID:             chatID,
		Text:               v.text,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
	}
	if v.markup != nil {
		params.ReplyMarkup = v.markup
	}
	if _, err := b.SendMessage(ctx, params); err != nil {
		h.logger.ErrorContext(ctx, "не удалось отправить сообщение", "event", "send_failed", "user_id", chatID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) dialog(userID int64) dialog {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.dialogs[userID]
}

func (h *Handler) setDialog(userID int64, d dialog) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dialogs[userID] = d
}

func (h *Handler) reset(userID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	last := h.dialogs[userID].last
	h.dialogs[userID] = dialog{last: last}
}
