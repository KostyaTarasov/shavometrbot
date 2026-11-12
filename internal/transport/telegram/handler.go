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
	Register(ctx context.Context, u domain.User, payload string) (domain.Lang, error)
	SetLang(ctx context.Context, userID int64, code string) (domain.Lang, error)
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
		if lang, ok := h.register(ctx, &q.From, ""); ok {
			h.onCallback(ctx, b, q.From.ID, lang, q.Data)
		}
	}
}

func (h *Handler) register(ctx context.Context, u *models.User, payload string) (domain.Lang, bool) {
	lang, err := h.users.Register(ctx, domain.User{
		ID:           u.ID,
		Username:     u.Username,
		FirstName:    u.FirstName,
		LanguageCode: u.LanguageCode,
	}, payload)
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось сохранить пользователя", "event", "registration_failed", "user_id", u.ID, "error_kind", ErrorKind(err))
	}
	return lang, err == nil
}

func (h *Handler) onMessage(ctx context.Context, b *bot.Bot, msg *models.Message) {
	userID := msg.From.ID
	text := strings.TrimSpace(msg.Text)
	command, payload, _ := strings.Cut(text, " ")
	if command != "/start" {
		payload = ""
	}
	lang, ok := h.register(ctx, msg.From, payload)
	if !ok {
		return
	}
	t := tr(lang)
	d := h.dialog(userID)
	if msg.Venue != nil {
		msg.Location = &msg.Venue.Location
	}
	if msg.Location != nil {
		p := domain.Point{Lat: msg.Location.Latitude, Lon: msg.Location.Longitude}
		switch d.step {
		case stepPlaceWhere:
			h.placeAt(ctx, b, userID, lang, p, msg.Venue)
		case stepConfirmCity:
			h.confirmCity(ctx, b, userID, lang, d, p)
		default:
			h.nearby(ctx, b, userID, lang, p)
		}
		return
	}
	if command == "/start" {
		h.logger.InfoContext(ctx, "пользователь запустил бота", "event", "bot_start", "user_id", userID)
		h.reset(userID)
		h.send(ctx, b, userID, view{t.welcomeText, mainMenu(lang)})
		return
	}
	switch {
	case text == "/stats":
		stats, err := h.users.Stats(ctx, userID)
		switch {
		case errors.Is(err, user.ErrForbidden):
			h.send(ctx, b, userID, view{statsForbiddenText, nil})
		case err != nil:
			h.logger.ErrorContext(ctx, "не удалось собрать отчёт", "event", "stats_failed", "user_id", userID, "error_kind", ErrorKind(err))
			h.send(ctx, b, userID, view{t.internalErrorText, nil})
		default:
			h.send(ctx, b, userID, statsView(stats))
		}
		return
	case text == "/cancel":
		h.reset(userID)
		h.send(ctx, b, userID, view{t.cancelledText, mainMenu(lang)})
		return
	case text == "/lang" || isLangButton(text):
		h.reset(userID)
		h.send(ctx, b, userID, langView(lang))
		return
	case isCitiesButton(text):
		h.reset(userID)
		h.cities(ctx, b, userID, lang)
		return
	case isAddButton(text):
		h.startPlace(ctx, b, userID, lang)
		return
	}
	switch d.step {
	case stepPlaceWhere:
		p, city, err := h.catalog.FindAddress(ctx, text)
		if errors.Is(err, domain.ErrNotFound) {
			h.send(ctx, b, userID, view{t.addressNotFound, cancelKeyboard(lang)})
			return
		}
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.askPlaceName(ctx, b, userID, lang, dialog{step: stepPlaceName, city: city, point: &p, address: text})
	case stepPlaceName:
		h.savePlace(ctx, b, userID, lang, d, text)
	case stepDishName:
		d.step, d.dishName = stepDishPrice, text
		h.setDialog(userID, d)
		h.send(ctx, b, userID, view{fmt.Sprintf(t.askDishPriceText, html.EscapeString(text)), cancelKeyboard(lang)})
	case stepDishPrice:
		id, err := h.catalog.AddDish(ctx, userID, d.targetID, d.dishName, text)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "добавлено блюдо", "event", "dish_added", "user_id", userID, "place_id", d.targetID, "dish_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{t.dishSavedText, mainMenu(lang)})
		h.showPlace(ctx, b, userID, lang, d.targetID)
	case stepPlaceScore, stepDishScore:
		score, err := domain.ParseScore(text)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.saveScore(ctx, b, userID, lang, d.step == stepPlaceScore, d.targetID, score)
	default:
		h.send(ctx, b, userID, view{t.helpText, mainMenu(lang)})
	}
}

func (h *Handler) onCallback(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, data string) {
	t := tr(lang)
	action, arg, _ := strings.Cut(data, ":")
	idText, extra, _ := strings.Cut(arg, ":")
	id, _ := strconv.ParseInt(idText, 10, 64)
	switch action {
	case "x":
		h.reset(userID)
		h.send(ctx, b, userID, view{t.cancelledText, mainMenu(lang)})
	case "lang":
		newLang, err := h.users.SetLang(ctx, userID, idText)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "изменён язык", "event", "language_changed", "user_id", userID, "lang", newLang)
		h.reset(userID)
		h.send(ctx, b, userID, view{tr(newLang).langSavedText, mainMenu(newLang)})
	case "cities":
		h.cities(ctx, b, userID, lang)
	case "c":
		c, places, err := h.catalog.CityTop(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "загружен топ города", "event", "city_top_loaded", "user_id", userID, "city_id", id, "result_count", len(places))
		h.send(ctx, b, userID, cityView(lang, c, places))
	case "p":
		h.showPlace(ctx, b, userID, lang, id)
	case "d":
		h.showDish(ctx, b, userID, lang, id)
	case "ap":
		h.startPlace(ctx, b, userID, lang)
	case "ah":
		h.addHere(ctx, b, userID, lang)
	case "ad":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.setDialog(userID, dialog{step: stepDishName, targetID: id})
		h.send(ctx, b, userID, view{fmt.Sprintf(t.askDishNameText, html.EscapeString(place.Name)), cancelKeyboard(lang)})
	case "rp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.startRate(ctx, b, userID, lang, true, id, place.Name, domain.City{ID: place.CityID, Name: place.CityName})
	case "rd":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.startRate(ctx, b, userID, lang, false, id, dish.Name, domain.City{ID: dish.CityID, Name: dish.CityName})
	case "sp", "sd":
		n, err := strconv.Atoi(extra)
		if err != nil || n < 1 || n > 5 {
			return
		}
		h.saveScore(ctx, b, userID, lang, action == "sp", id, domain.Score(n*10))
	case "fgp", "fgd":
		h.report(ctx, b, userID, lang, action == "fgp", id)
	case "hp", "hd", "mp", "mto":
		h.onModeration(ctx, b, userID, lang, action, id, extra)
	}
}

func (h *Handler) onModeration(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, action string, id int64, extra string) {
	if !h.users.IsAdmin(userID) {
		h.send(ctx, b, userID, view{statsForbiddenText, nil})
		return
	}
	t := tr(lang)
	switch action {
	case "hp":
		if err := h.catalog.HidePlace(ctx, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "заведение скрыто", "event", "place_hidden", "user_id", userID, "place_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{t.placeHiddenText, mainMenu(lang)})
	case "hd":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if err := h.catalog.HideDish(ctx, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "блюдо скрыто", "event", "dish_hidden", "user_id", userID, "dish_id", id, "place_id", dish.PlaceID)
		h.reset(userID)
		h.send(ctx, b, userID, view{t.dishHiddenText, mainMenu(lang)})
		h.showPlace(ctx, b, userID, lang, dish.PlaceID)
	case "mp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		_, places, err := h.catalog.CityTop(ctx, place.CityID)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, mergeView(lang, place, places))
	case "mto":
		targetID, err := strconv.ParseInt(extra, 10, 64)
		if err != nil {
			return
		}
		if err := h.catalog.MergePlace(ctx, targetID, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "заведения объединены", "event", "place_merged", "user_id", userID, "place_id", targetID, "duplicate_id", id)
		h.reset(userID)
		h.send(ctx, b, userID, view{t.placeMergedText, mainMenu(lang)})
		h.showPlace(ctx, b, userID, lang, targetID)
	}
}

func (h *Handler) nearby(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, p domain.Point) {
	h.setDialog(userID, dialog{last: &p})
	places, err := h.catalog.Nearby(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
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
	h.send(ctx, b, userID, nearbyView(lang, places, city))
}

func (h *Handler) cities(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	cities, err := h.catalog.Cities(ctx)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, citiesView(lang, cities))
}

func (h *Handler) startPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	h.setDialog(userID, dialog{step: stepPlaceWhere})
	h.send(ctx, b, userID, view{tr(lang).askPlaceWhereText, cancelKeyboard(lang)})
}

func (h *Handler) addHere(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	last := h.dialog(userID).last
	if last == nil {
		h.startPlace(ctx, b, userID, lang)
		return
	}
	h.placeAt(ctx, b, userID, lang, *last, nil)
}

func (h *Handler) placeAt(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, p domain.Point, venue *models.Venue) {
	city, err := h.catalog.LocateUser(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	d := dialog{step: stepPlaceName, city: city, point: &p}
	if venue != nil {
		d.address = venue.Address
		if strings.TrimSpace(venue.Title) != "" {
			h.savePlace(ctx, b, userID, lang, d, venue.Title)
			return
		}
	}
	h.askPlaceName(ctx, b, userID, lang, d)
}

func (h *Handler) startRate(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, name string, city domain.City) {
	err := h.catalog.CanRate(ctx, userID, city.ID)
	switch {
	case errors.Is(err, domain.ErrCityNotVisited):
		h.setDialog(userID, dialog{step: stepConfirmCity, city: city, targetID: id, dishName: name, ratePlace: place})
		h.send(ctx, b, userID, view{fmt.Sprintf(tr(lang).askConfirmCityText, html.EscapeString(city.Name)), cancelKeyboard(lang)})
	case err != nil:
		h.fail(ctx, b, userID, lang, err)
	default:
		h.promptRate(ctx, b, userID, lang, place, id, name)
	}
}

func (h *Handler) confirmCity(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d dialog, p domain.Point) {
	city, err := h.catalog.LocateUser(ctx, userID, p)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if city.ID != d.city.ID {
		h.reset(userID)
		h.send(ctx, b, userID, view{fmt.Sprintf(tr(lang).cityMismatchText, html.EscapeString(city.Name), html.EscapeString(d.city.Name)), mainMenu(lang)})
		return
	}
	h.promptRate(ctx, b, userID, lang, d.ratePlace, d.targetID, d.dishName)
}

func (h *Handler) promptRate(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, name string) {
	s, kind := stepDishScore, "d"
	if place {
		s, kind = stepPlaceScore, "p"
	}
	h.setDialog(userID, dialog{step: s, targetID: id})
	h.send(ctx, b, userID, rateView(lang, name, kind, id))
}

func (h *Handler) report(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64) {
	rep, target := h.catalog.ReportDish, "dish"
	if place {
		rep, target = h.catalog.ReportPlace, "place"
	}
	if err := rep(ctx, userID, id); err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "отправлена жалоба", "event", "report_submitted", "user_id", userID, "target", target, "target_id", id)
	h.send(ctx, b, userID, view{tr(lang).reportSavedText, nil})
}

func (h *Handler) askPlaceName(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d dialog) {
	h.setDialog(userID, d)
	where := d.city.Name
	if d.address != "" {
		where += ", " + d.address
	}
	h.send(ctx, b, userID, view{fmt.Sprintf(tr(lang).askPlaceNameText, html.EscapeString(where)), cancelKeyboard(lang)})
}

func (h *Handler) savePlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d dialog, name string) {
	id, err := h.catalog.AddPlace(ctx, userID, d.city.ID, name, d.address, d.point)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "добавлено заведение", "event", "place_added", "user_id", userID, "place_id", id, "city_id", d.city.ID)
	h.reset(userID)
	h.send(ctx, b, userID, view{tr(lang).placeSavedText, mainMenu(lang)})
	h.showPlace(ctx, b, userID, lang, id)
}

func (h *Handler) saveScore(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, score domain.Score) {
	rate, show := h.catalog.RateDish, h.showDish
	target := "dish"
	if place {
		rate, show = h.catalog.RatePlace, h.showPlace
		target = "place"
	}
	if err := rate(ctx, userID, id, score); err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "сохранена оценка", "event", "rating_saved", "user_id", userID, "target", target, "target_id", id)
	h.reset(userID)
	h.send(ctx, b, userID, view{fmt.Sprintf(tr(lang).rateSavedText, score), mainMenu(lang)})
	show(ctx, b, userID, lang, id)
}

func (h *Handler) showPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) {
	place, dishes, err := h.catalog.Place(ctx, id)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "загружена карточка заведения", "event", "place_card_loaded", "user_id", userID, "place_id", id)
	h.send(ctx, b, userID, placeView(lang, place, dishes, h.users.IsAdmin(userID)))
}

func (h *Handler) showDish(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) {
	dish, err := h.catalog.Dish(ctx, id)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "загружена карточка блюда", "event", "dish_card_loaded", "user_id", userID, "dish_id", id)
	h.send(ctx, b, userID, dishView(lang, dish, h.users.IsAdmin(userID)))
}

func (h *Handler) fail(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, err error) {
	t := tr(lang)
	text := t.internalErrorText
	switch {
	case errors.Is(err, domain.ErrValidation):
		_, reason, _ := strings.Cut(err.Error(), ": ")
		text = fmt.Sprintf(invalidText, html.EscapeString(reason))
	case errors.Is(err, domain.ErrUnsupportedCountry):
		h.logger.InfoContext(ctx, "страна не поддерживается", "event", "unsupported_country", "user_id", userID)
		text = t.unsupportedText
	case errors.Is(err, domain.ErrNotFound):
		text = t.notFoundText
	case errors.Is(err, domain.ErrRateLimit):
		h.logger.InfoContext(ctx, "превышен лимит оценок", "event", "rating_rate_limited", "user_id", userID)
		text = t.rateLimitText
	case errors.Is(err, domain.ErrGeoUnavailable):
		h.logger.WarnContext(ctx, "геокодер недоступен", "event", "geocoder_failed", "user_id", userID, "error_kind", ErrorKind(err))
		text = t.geoFailedText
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
