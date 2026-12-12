package telegram

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/app/user"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	updateTimeout        = 15 * time.Second
	profilePhotoTimeout  = 1500 * time.Millisecond
	reminderPollInterval = time.Minute
)

var tgTimeTagPattern = regexp.MustCompile(`<tg-time\b[^>]*>([^<]*)</tg-time>`)

type Users interface {
	Register(ctx context.Context, u domain.User, payload string) (domain.Lang, bool, error)
	ResolveLang(ctx context.Context, userID int64, languageCode string) domain.Lang
	SetLang(ctx context.Context, userID int64, code string) (domain.Lang, error)
	WidgetAdminState(ctx context.Context, userID int64) (domain.WidgetAdminState, error)
	SetWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error
	SetGlobalWidgetMode(ctx context.Context, userID int64, mode domain.WidgetMode) error
	ResetAdminWidgetCheck(ctx context.Context, userID int64) error
	PrepareWidget(ctx context.Context, userID int64) (bool, bool, error)
	RecordWidgetProbe(ctx context.Context, userID int64) error
	MarkWidgetSupported(ctx context.Context, userID int64) error
	MarkWidgetUnsupported(ctx context.Context, userID int64) error
	ResetWidgetProbe(ctx context.Context, userID int64) error
	Dialog(ctx context.Context, userID int64) (domain.Dialog, error)
	SaveDialog(ctx context.Context, userID int64, d domain.Dialog) error
	ResetDialog(ctx context.Context, userID int64) error
	SaveNearby(userID int64, p domain.Point) string
	CurrentNearby(userID int64) (domain.Point, string)
	NearbyPoint(userID int64, ref string) (domain.Point, bool)
	ClearNearby(userID int64)
	Delete(ctx context.Context, userID int64) error
	Profile(ctx context.Context, userID int64) (domain.AuthorProfile, error)
	ClaimBadgeNotifications(ctx context.Context, userID int64, badges []domain.Badge) ([]domain.Badge, error)
	TogglePublicName(ctx context.Context, userID int64) (bool, error)
	RecordEvent(ctx context.Context, userID int64, event, detail string, flag bool) error
	PurgeHistory(ctx context.Context) error
	Stats(ctx context.Context, userID int64) (domain.UserStats, error)
	IsAdmin(userID int64) bool
	AdminIDs() []int64
}

type Catalog interface {
	PreferredCity(ctx context.Context, userID int64) (domain.City, error)
	SetPreferredCity(ctx context.Context, userID, cityID int64) error
	FindCities(ctx context.Context, query string) ([]domain.CityStat, error)
	Nearby(ctx context.Context, p domain.Point) ([]domain.Place, bool, error)
	NearbyPlacesPage(ctx context.Context, p domain.Point, extended, byRating, confirmedOnly bool, page int) ([]domain.Place, int, int, error)
	NearbyDishesPage(ctx context.Context, p domain.Point, extended, byRating bool, page int) ([]domain.Dish, int, int, error)
	Search(ctx context.Context, userID int64, query string) ([]domain.Place, []domain.Dish, error)
	InlineSearch(ctx context.Context, userID int64, query string, loc *domain.Point) ([]domain.Place, []domain.Dish, error)
	SimilarPlaces(ctx context.Context, cityID int64, name, address string, p *domain.Point) ([]domain.Place, error)
	AddPlace(ctx context.Context, userID, cityID int64, name, address string, p *domain.Point) (int64, error)
	SetYandexReviewsURL(ctx context.Context, userID, placeID int64, link string) error
	PrepareDish(ctx context.Context, placeID int64, name string) (string, *domain.Dish, error)
	AddDish(ctx context.Context, userID, placeID int64, name, price string) (int64, error)
	UpdateDishPrice(ctx context.Context, userID, dishID int64, price string) error
	CanRate(ctx context.Context, userID int64) error
	RatePlace(ctx context.Context, userID, placeID int64, s domain.Score) error
	RateDish(ctx context.Context, userID, dishID int64, s domain.Score) error
	SavePlaceReview(ctx context.Context, userID, placeID int64, review, photoFileID string, clearPhoto bool) (bool, error)
	SaveDishReview(ctx context.Context, userID, dishID int64, review, photoFileID string, clearPhoto bool) (bool, error)
	HidePlaceReview(ctx context.Context, placeID, userID int64) error
	HideDishReview(ctx context.Context, dishID, userID int64) error
	DeletePlaceRating(ctx context.Context, userID, placeID int64) error
	DeleteDishRating(ctx context.Context, userID, dishID int64) error
	DeletePlace(ctx context.Context, userID, placeID int64) error
	HasForeignPlaceContent(ctx context.Context, placeID, authorID int64) (bool, error)
	ReportPlace(ctx context.Context, userID, placeID int64, reason domain.ReportReason) (domain.Place, bool, error)
	ReportDish(ctx context.Context, userID, dishID int64, reason domain.ReportReason) (domain.Dish, bool, error)
	ToggleSavedPlace(ctx context.Context, userID, placeID int64) (bool, error)
	IsPlaceSaved(ctx context.Context, userID, placeID int64) (bool, error)
	SetRatingReminder(ctx context.Context, userID, placeID int64) (bool, error)
	CancelRatingReminder(ctx context.Context, userID, placeID int64) error
	DueRatingReminders(ctx context.Context) ([]domain.RatingReminder, error)
	SavedPlaces(ctx context.Context, userID int64) ([]domain.Place, error)
	UserPlaceScore(ctx context.Context, userID, placeID int64) (domain.Score, error)
	UserDishScore(ctx context.Context, userID, dishID int64) (domain.Score, error)
	UserRatings(ctx context.Context, userID int64) ([]domain.UserRating, error)
	Place(ctx context.Context, id int64) (domain.Place, []domain.Dish, error)
	Dish(ctx context.Context, id int64) (domain.Dish, error)
	CitiesPage(ctx context.Context, page, size int) ([]domain.CityStat, int, int, error)
	City(ctx context.Context, id int64) (domain.City, error)
	CityTop(ctx context.Context, cityID int64) (domain.City, []domain.Place, error)
	CityPlacesPage(ctx context.Context, cityID int64, byCount, confirmedOnly bool, page int) ([]domain.Place, int, int, error)
	CityDishesPage(ctx context.Context, cityID int64, byCount bool, page int) ([]domain.Dish, int, int, error)
	HidePlace(ctx context.Context, placeID int64) error
	UnhidePlace(ctx context.Context, placeID int64) error
	HideDish(ctx context.Context, dishID int64) error
	MergePlace(ctx context.Context, targetID, duplicateID int64) error
}

type RandomCatalog interface {
	RandomRatedPlaces(ctx context.Context, userID int64, exclude []int64, limit int) ([]domain.Place, error)
}

type Handler struct {
	users              Users
	catalog            Catalog
	random             RandomCatalog
	username           string
	mapURL             string
	mapToken           func(int64) string
	privacyURL         string
	profilePhoto       []byte
	profilePhotoMu     sync.RWMutex
	profilePhotoFileID string
	badgeAnimationID   string
	logger             *slog.Logger
	albumMu            sync.Mutex
	reviewAlbums       map[int64]string
	menuButtonsMu      sync.Mutex
	menuButtons        map[int64]string
	placePhotosMu      sync.Mutex
	placePhotos        map[int64]pendingPlacePhoto
	widgetBreaker      *widgetBreaker
}

type pendingPlacePhoto struct {
	placeID int64
	fileID  string
	text    string
}

func New(users Users, catalog Catalog, logger *slog.Logger) *Handler {
	random, _ := catalog.(RandomCatalog)
	return &Handler{
		users:         users,
		catalog:       catalog,
		random:        random,
		username:      defaultBotUsername,
		logger:        logger,
		reviewAlbums:  make(map[int64]string),
		menuButtons:   make(map[int64]string),
		placePhotos:   make(map[int64]pendingPlacePhoto),
		widgetBreaker: newWidgetBreaker(),
	}
}

func (h *Handler) WithWidgetsDisabled(disabled bool) *Handler {
	h.widgetBreaker.setDisabled(disabled)
	return h
}

func (h *Handler) WithUsername(username string) *Handler {
	if username != "" {
		h.username = username
	}
	return h
}

func (h *Handler) WithPrivacyURL(privacyURL string) *Handler {
	h.privacyURL = privacyURL
	return h
}

func (h *Handler) WithMapURL(mapURL string) *Handler {
	h.mapURL = mapURL
	return h
}

func (h *Handler) WithMapToken(token func(int64) string) *Handler {
	h.mapToken = token
	return h
}

func (h *Handler) WithBadgeAnimation(fileID string) *Handler {
	h.badgeAnimationID = fileID
	return h
}

func (h *Handler) WithProfilePhoto(photo []byte) *Handler {
	h.profilePhoto = photo
	return h
}

func (h *Handler) SetupProfile(ctx context.Context, b *bot.Bot) {
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	for _, item := range []struct {
		code string
		lang domain.Lang
	}{
		{code: "", lang: domain.LangRU},
		{code: string(domain.LangRU), lang: domain.LangRU},
		{code: string(domain.LangEN), lang: domain.LangEN},
		{code: string(domain.LangKA), lang: domain.LangKA},
	} {
		t := tr(item.lang)
		cmds := []models.BotCommand{
			{Command: "nearby", Description: t.cmdNearbyDesc},
			{Command: "top", Description: t.cmdTopDesc},
			{Command: "saved", Description: t.cmdSavedDesc},
			{Command: "me", Description: t.cmdMeDesc},
			{Command: "add", Description: t.cmdAddDesc},
			{Command: "lang", Description: t.cmdLangDesc},
			{Command: "help", Description: t.cmdHelpDesc},
			{Command: "privacy", Description: t.cmdPrivacyDesc},
		}
		if _, err := b.SetMyCommands(ctx, &bot.SetMyCommandsParams{Commands: cmds, LanguageCode: item.code}); err != nil {
			h.logger.WarnContext(ctx, "не удалось обновить меню команд", ErrorAttrs(err, "event", "bot_commands_failed", "lang", item.code)...)
		}
		if item.code != "" {
			h.syncName(ctx, b, item.code, t.botName)
		}
		if _, err := b.SetMyShortDescription(ctx, &bot.SetMyShortDescriptionParams{ShortDescription: t.botShortDesc, LanguageCode: item.code}); err != nil {
			h.logger.WarnContext(ctx, "не удалось обновить короткое описание бота", ErrorAttrs(err, "event", "bot_profile_failed", "lang", item.code)...)
		}
		if _, err := b.SetMyDescription(ctx, &bot.SetMyDescriptionParams{Description: t.botDesc, LanguageCode: item.code}); err != nil {
			h.logger.WarnContext(ctx, "не удалось обновить описание бота", ErrorAttrs(err, "event", "bot_profile_failed", "lang", item.code)...)
		}
	}
}

func (h *Handler) syncName(ctx context.Context, b *bot.Bot, code, want string) {
	if cur, err := b.GetMyName(ctx, &bot.GetMyNameParams{LanguageCode: code}); err == nil {
		if want != "" && cur.Name == want {
			return
		}
		if want == "" {
			if def, err := b.GetMyName(ctx, &bot.GetMyNameParams{}); err == nil && cur.Name == def.Name {
				return
			}
		}
	}
	if _, err := b.SetMyName(ctx, &bot.SetMyNameParams{Name: want, LanguageCode: code}); err != nil {
		h.logger.WarnContext(ctx, "не удалось обновить имя бота", ErrorAttrs(err, "event", "bot_profile_failed", "lang", code)...)
	}
}

func (h *Handler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	switch {
	case update.Message != nil && update.Message.From != nil && update.Message.Chat.Type == models.ChatTypePrivate:
		h.onMessage(ctx, b, update.Message)
	case update.CallbackQuery != nil:
		q := update.CallbackQuery
		lang, _, ok := h.register(ctx, &q.From, "")
		if ok && strings.HasPrefix(q.Data, "sv:") {
			h.onToggleSaved(ctx, b, q, lang)
			return
		}
		if ok && q.Data == "pubname" {
			h.onTogglePublicName(ctx, b, q, lang)
			return
		}
		if ok && (strings.HasPrefix(q.Data, "spc:") || strings.HasPrefix(q.Data, "sdc:")) {
			h.onRateCard(ctx, b, q, lang)
			return
		}
		if ok && strings.HasPrefix(q.Data, "wg:") {
			h.onWidgetAdmin(ctx, b, q, lang)
			return
		}
		if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID}); err != nil {
			h.logger.WarnContext(ctx, "не удалось ответить на нажатие", ErrorAttrs(err, "event", "callback_answer_failed", "user_id", q.From.ID)...)
		}
		if ok {
			if strings.HasPrefix(q.Data, "l:") {
				if query, valid := parseListWidgetQuery(q.Data); valid && query.mode != "k" {
					h.onListTextPage(ctx, b, q, lang, query)
				}
				return
			}
			if strings.HasPrefix(q.Data, "ct:") || strings.HasPrefix(q.Data, "nt:") || strings.HasPrefix(q.Data, "cc:") || strings.HasPrefix(q.Data, "nc:") || strings.HasPrefix(q.Data, "cp:") || strings.HasPrefix(q.Data, "cu:") {
				h.onShowList(ctx, b, q, lang)
				return
			}
			h.onCallback(ctx, b, q, lang)
		}
	case update.WidgetQuery != nil:
		h.onWidgetQuery(ctx, b, update.WidgetQuery)
	case update.InlineQuery != nil:
		h.onInlineQuery(ctx, b, update.InlineQuery)
	case update.ChosenInlineResult != nil:
		h.onChosenInlineResult(ctx, update.ChosenInlineResult)
	}
}

func (h *Handler) register(ctx context.Context, u *models.User, payload string) (domain.Lang, bool, bool) {
	lang, created, err := h.users.Register(ctx, domain.User{
		ID:           u.ID,
		Username:     u.Username,
		FirstName:    u.FirstName,
		LanguageCode: u.LanguageCode,
	}, payload)
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось сохранить пользователя", "event", "registration_failed", "user_id", u.ID, "error_kind", ErrorKind(err))
	}
	return lang, created, err == nil
}

func (h *Handler) recordEvent(ctx context.Context, userID int64, event, detail string, flag bool) {
	if err := h.users.RecordEvent(ctx, userID, event, detail, flag); err != nil {
		h.logger.WarnContext(ctx, "не удалось сохранить событие аналитики", "event", "analytics_event_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) onMessage(ctx context.Context, b *bot.Bot, msg *models.Message) {
	userID := msg.From.ID
	text := strings.TrimSpace(msg.Text)
	rawCmd, payload, _ := strings.Cut(text, " ")
	command := ""
	if strings.HasPrefix(rawCmd, "/") {
		command, _, _ = strings.Cut(rawCmd, "@")
	}
	if command != "/start" {
		payload = ""
	}
	lang, isNew, ok := h.register(ctx, msg.From, payload)
	if !ok {
		return
	}
	if payload == "src_site_en" {
		next, err := h.users.SetLang(ctx, userID, string(domain.LangEN))
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		lang = next
	}
	if msg.MediaGroupID == "" {
		h.clearReviewAlbum(userID)
	}
	t := tr(lang)
	location := msg.Location
	if msg.Venue != nil {
		location = &msg.Venue.Location
	}
	if location == nil && (command == "/me" || isProfileButton(text)) {
		h.reset(ctx, userID)
		h.showProfile(ctx, b, userID, lang)
		return
	}
	d := h.dialog(ctx, userID)
	if location != nil {
		h.syncChatMenuButton(ctx, b, userID, lang)
		p := domain.Point{Lat: location.Latitude, Lon: location.Longitude}
		switch d.Step {
		case domain.StepPlaceWhere:
			h.placeAt(ctx, b, userID, lang, d, p, msg.Venue)
		case domain.StepPlaceCity, domain.StepPlaceName, domain.StepConfirmPlace:
			h.send(ctx, b, userID, view{text: t.placeLocationStepText})
		default:
			h.nearby(ctx, b, userID, lang, p, "", d.Step == domain.StepNearby)
		}
		return
	}
	if command == "/start" {
		h.logger.InfoContext(ctx, "пользователь запустил бота", "event", "bot_start", "user_id", userID)
		h.forgetPlacePhoto(userID)
		h.reset(ctx, userID)
		if link, ok := user.ParseDeepLink(payload); ok {
			h.logger.InfoContext(ctx, "открыта глубокая ссылка", "event", "deep_link_opened", "user_id", userID, "kind", string(link.Kind), "is_new", isNew)
			h.recordEvent(ctx, userID, domain.EventDeepLinkOpened, string(link.Kind), isNew)
			h.syncChatMenuButton(ctx, b, userID, lang)
			h.openDeepLink(ctx, b, userID, lang, link)
			return
		}
		h.resetWidgetProbe(ctx, userID)
		h.syncChatMenuButton(ctx, b, userID, lang)
		if payload == "map_cities" {
			h.cities(ctx, b, userID, lang)
			return
		}
		h.send(ctx, b, userID, view{text: t.welcomeText, markup: h.userMainMenu(ctx, userID, lang)})
		if panelURL := h.panelAddURL(lang); panelURL != "" {
			h.send(ctx, b, userID, addPanelView(lang, panelURL, t.btnAddMenu))
		}
		return
	}
	h.syncChatMenuButton(ctx, b, userID, lang)
	switch {
	case command == "/stats":
		stats, err := h.users.Stats(ctx, userID)
		switch {
		case errors.Is(err, user.ErrForbidden):
			h.send(ctx, b, userID, view{text: statsForbiddenText})
		case err != nil:
			h.logger.ErrorContext(ctx, "не удалось собрать отчёт", "event", "stats_failed", "user_id", userID, "error_kind", ErrorKind(err))
			h.send(ctx, b, userID, view{text: t.internalErrorText})
		default:
			h.send(ctx, b, userID, statsView(stats))
		}
		return
	case command == "/widgets" || isWidgetsButton(text):
		state, err := h.users.WidgetAdminState(ctx, userID)
		h.sendWidgetMode(ctx, b, nil, userID, state, err)
		return
	case command == "/help":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.commandHelpText, markup: h.userMainMenu(ctx, userID, lang)})
		return
	case command == "/privacy":
		h.users.ClearNearby(userID)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, privacyView(lang, h.privacyURL))
		return
	case command == "/delete_me":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, deleteConfirmView(lang))
		return
	case command == "/nearby" || isNearbyButton(text):
		h.startNearby(ctx, b, userID, lang)
		return
	case command == "/cancel" || isCancelButton(text):
		h.users.ClearNearby(userID)
		h.forgetPlacePhoto(userID)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.cancelledText, markup: h.userMainMenu(ctx, userID, lang)})
		return
	case command == "/lang":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, langView(lang, false))
		return
	case isLangButton(text):
		h.reset(ctx, userID)
		h.send(ctx, b, userID, langView(lang, true))
		return
	case isMyCityButton(text):
		h.reset(ctx, userID)
		v, err := h.citiesPage(ctx, lang, 0, true)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, v)
		return
	case isCitiesButton(text):
		h.send(ctx, b, userID, view{text: t.chooseCityText, markup: h.userMainMenu(ctx, userID, lang)})
		h.reset(ctx, userID)
		h.cities(ctx, b, userID, lang)
		return
	case command == "/top" || isTopButton(text):
		h.reset(ctx, userID)
		h.best(ctx, b, userID, lang)
		return
	case command == "/saved" || isSavedButton(text):
		h.reset(ctx, userID)
		h.savedPlaces(ctx, b, userID, lang)
		return
	case isRandomPlaceButton(text):
		h.reset(ctx, userID)
		h.openRandomPlace(ctx, b, userID, lang)
		return
	case isPublicNameButton(text):
		h.reset(ctx, userID)
		h.onPublicNameButton(ctx, b, userID, lang)
		return
	case isBackMainButton(text):
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.backToMainText, markup: h.userMainMenu(ctx, userID, lang)})
		return
	case command == "/add":
		h.startPlace(ctx, b, userID, lang)
		return
	case isAddButton(text):
		if panelURL := h.panelAddURL(lang); panelURL != "" {
			h.send(ctx, b, userID, addPanelView(lang, panelURL, t.btnOpenAdd))
			return
		}
		h.startPlace(ctx, b, userID, lang)
		return
	}
	switch d.Step {
	case domain.StepPlaceCity:
		h.pickPlaceCity(ctx, b, userID, lang, text)
	case domain.StepPlaceWhere:
		if text == t.btnSkipAddress {
			text = ""
		}
		d.Address = strings.Join(strings.Fields(text), " ")
		h.askPlaceName(ctx, b, userID, lang, d)
	case domain.StepPlaceName, domain.StepConfirmPlace:
		h.savePlace(ctx, b, userID, lang, d, text)
	case domain.StepYandexReviews:
		if !h.users.IsAdmin(userID) {
			h.reset(ctx, userID)
			h.send(ctx, b, userID, view{text: statsForbiddenText, markup: h.userMainMenu(ctx, userID, lang)})
			return
		}
		if err := h.catalog.SetYandexReviewsURL(ctx, userID, d.TargetID, text); err != nil {
			if !errors.Is(err, domain.ErrValidation) {
				h.reset(ctx, userID)
			}
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.yandexUpdatedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.onModeration(ctx, b, userID, lang, "modp", d.TargetID, "")
	case domain.StepDishName:
		cleanName, existing, err := h.catalog.PrepareDish(ctx, d.TargetID, text)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if existing != nil {
			h.send(ctx, b, userID, duplicateDishView(lang, *existing))
			return
		}
		d.Step, d.DishName = domain.StepDishPrice, cleanName
		h.setDialog(ctx, userID, d)
		h.send(ctx, b, userID, view{text: fmt.Sprintf(t.askDishPriceText, html.EscapeString(cleanName)), markup: stepKeyboard(lang, t.phDishPrice)})
	case domain.StepDishPrice:
		id, err := h.catalog.AddDish(ctx, userID, d.TargetID, d.DishName, text)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "добавлено блюдо", "event", "dish_added", "user_id", userID, "place_id", d.TargetID, "dish_id", id)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.dishSavedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, d.TargetID)
	case domain.StepDishPriceUpdate:
		if err := h.catalog.UpdateDishPrice(ctx, userID, d.TargetID, text); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "обновлена цена блюда", "event", "dish_price_updated", "user_id", userID, "dish_id", d.TargetID)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.dishPriceUpdatedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showDish(ctx, b, userID, lang, d.TargetID)
	case domain.StepPlaceReview, domain.StepDishReview:
		if msg.MediaGroupID != "" && h.isHandledReviewAlbum(userID, msg.MediaGroupID) {
			return
		}
		reviewText := text
		if reviewText == "" {
			reviewText = strings.TrimSpace(msg.Caption)
		}
		photoID := ""
		if len(msg.Photo) > 0 {
			photoID = msg.Photo[len(msg.Photo)-1].FileID
		}
		if h.saveReview(ctx, b, userID, lang, d.Step == domain.StepPlaceReview, d.TargetID, reviewText, photoID) && msg.MediaGroupID != "" {
			h.rememberReviewAlbum(userID, msg.MediaGroupID)
		}
	default:
		if msg.MediaGroupID != "" && h.isHandledReviewAlbum(userID, msg.MediaGroupID) {
			return
		}
		if len(msg.Photo) > 0 && msg.MediaGroupID == "" && d.Step == domain.StepNone && !strings.HasPrefix(text, "/") {
			if placeID := h.lastPlaceForPhoto(userID); placeID > 0 {
				reviewText := text
				if reviewText == "" {
					reviewText = strings.TrimSpace(msg.Caption)
				}
				h.rememberPlacePhoto(userID, pendingPlacePhoto{placeID: placeID, fileID: msg.Photo[len(msg.Photo)-1].FileID, text: reviewText})
				h.send(ctx, b, userID, view{text: t.photoForPlaceText, markup: h.userMainMenu(ctx, userID, lang)})
				h.promptRate(ctx, b, userID, lang, true, placeID, "")
				return
			}
		}
		if text == "" || strings.HasPrefix(text, "/") {
			h.send(ctx, b, userID, view{text: t.helpText, markup: h.userMainMenu(ctx, userID, lang)})
			return
		}
		h.search(ctx, b, userID, lang, text)
	}
}

func (h *Handler) onCallback(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	h.syncChatMenuButton(ctx, b, userID, lang)
	t := tr(lang)
	action, arg, _ := strings.Cut(q.Data, ":")
	idText, extra, _ := strings.Cut(arg, ":")
	id, _ := strconv.ParseInt(idText, 10, 64)
	switch action {
	case "x":
		h.users.ClearNearby(userID)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.cancelledText, markup: h.userMainMenu(ctx, userID, lang)})
	case "lang":
		newLang, err := h.users.SetLang(ctx, userID, idText)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "изменён язык", "event", "language_changed", "user_id", userID, "lang", newLang)
		h.reset(ctx, userID)
		h.syncChatMenuButton(ctx, b, userID, newLang)
		var menu models.ReplyMarkup = h.userMainMenu(ctx, userID, newLang)
		if extra == "p" {
			menu = h.profileReplyMarkup(ctx, userID, newLang)
		}
		h.send(ctx, b, userID, view{text: tr(newLang).langSavedText, markup: menu})
	case "langmenu":
		h.send(ctx, b, userID, langView(lang, true))
	case "cities":
		h.cities(ctx, b, userID, lang)
	case "mycity":
		v, err := h.citiesPage(ctx, lang, 0, true)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, v)
	case "me":
		h.showProfile(ctx, b, userID, lang)
	case "myr", "mys":
		h.savedPlaces(ctx, b, userID, lang)
	case "c":
		if err := h.showCityErr(ctx, b, userID, lang, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
		}
	case "top":
		h.best(ctx, b, userID, lang)
	case "nearby":
		h.requestNearby(ctx, b, userID, lang)
	case "usec", "addc":
		if action == "addc" && h.dialog(ctx, userID).Step != domain.StepPlaceCity {
			return
		}
		city, err := h.catalog.City(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if err := h.catalog.SetPreferredCity(ctx, userID, city.ID); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if action == "addc" {
			h.askPlaceWhere(ctx, b, userID, lang, city)
			return
		}
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: fmt.Sprintf(t.preferredCitySavedText, html.EscapeString(city.Name)), markup: h.profileReplyMarkup(ctx, userID, lang)})
	case "p":
		h.showPlace(ctx, b, userID, lang, id)
	case "yarev":
		if !h.users.IsAdmin(userID) {
			h.send(ctx, b, userID, view{text: statsForbiddenText})
			return
		}
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if err := h.users.SaveDialog(ctx, userID, domain.Dialog{Step: domain.StepYandexReviews, TargetID: place.ID}); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, yandexReviewsEditView(lang, place))
	case "pd":
		page, _ := strconv.Atoi(extra)
		h.showPlaceDishes(ctx, b, userID, lang, id, page)
	case "d":
		h.showDish(ctx, b, userID, lang, id)
	case "ap", "ah":
		h.startPlace(ctx, b, userID, lang)
	case "apf":
		d := h.dialog(ctx, userID)
		if d.Step != domain.StepConfirmPlace || d.PlaceName == "" || d.DraftID == "" || d.DraftID != arg {
			h.reset(ctx, userID)
			h.send(ctx, b, userID, view{text: t.placeDraftExpiredText, markup: h.userMainMenu(ctx, userID, lang)})
			return
		}
		h.createPlace(ctx, b, userID, lang, d, d.PlaceName)
	case "dupopen":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.dupOpenedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, id)
	case "dupd":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.dupDishOpenedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showDish(ctx, b, userID, lang, id)
	case "ad":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.setDialog(ctx, userID, domain.Dialog{Step: domain.StepDishName, TargetID: place.ID})
		h.send(ctx, b, userID, view{text: fmt.Sprintf(t.askDishNameText, html.EscapeString(place.DisplayName(lang))), markup: stepKeyboard(lang, t.phDishName)})
	case "up":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.setDialog(ctx, userID, domain.Dialog{Step: domain.StepDishPriceUpdate, TargetID: dish.ID, DishName: dish.Name})
		h.send(ctx, b, userID, view{text: fmt.Sprintf(t.askUpdateDishPriceText, html.EscapeString(dish.Name)), markup: stepKeyboard(lang, t.phDishPriceUpdate)})
	case "rp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.startRate(ctx, b, userID, lang, true, place.ID, place.DisplayName(lang))
	case "rd":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.startRate(ctx, b, userID, lang, false, dish.ID, dish.Name)
	case "sp", "sd":
		n, err := strconv.Atoi(extra)
		if err != nil || n < 1 || n > 5 {
			return
		}
		h.saveScore(ctx, b, q, lang, action == "sp", id, domain.Score(n*10), "button")
	case "rvp", "rvd":
		step := domain.StepDishReview
		if action == "rvp" {
			step = domain.StepPlaceReview
		}
		h.setDialog(ctx, userID, domain.Dialog{Step: step, TargetID: id})
		h.send(ctx, b, userID, view{text: t.askReviewText, markup: stepKeyboard(lang, t.phReview)})
	case "xpask":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, deleteRatingConfirmView(lang, true, place.ID, place.DisplayName(lang)))
	case "xdask":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, deleteRatingConfirmView(lang, false, dish.ID, dish.Name))
	case "xp", "xd":
		target, remove, show := "dish", h.catalog.DeleteDishRating, h.showDish
		if action == "xp" {
			target, remove, show, id = "place", h.catalog.DeletePlaceRating, h.showPlace, h.placeID(ctx, id)
		}
		err := remove(ctx, userID, id)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if err == nil {
			h.logger.InfoContext(ctx, "оценка удалена автором", "event", "rating_deleted", "user_id", userID, "target", target, "target_id", id)
		}
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.ratingDeletedText, markup: h.userMainMenu(ctx, userID, lang)})
		show(ctx, b, userID, lang, id)
	case "xplaceask":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if place.CreatedBy != userID {
			h.fail(ctx, b, userID, lang, domain.ErrNotFound)
			return
		}
		if !h.canDeletePlace(ctx, userID, place) {
			h.send(ctx, b, userID, view{text: t.placeDeleteBlockedText, markup: h.userMainMenu(ctx, userID, lang)})
			return
		}
		h.send(ctx, b, userID, deletePlaceConfirmView(lang, place.ID, place.DisplayName(lang)))
	case "xplace":
		if err := h.catalog.DeletePlace(ctx, userID, id); err != nil {
			if errors.Is(err, domain.ErrForeignContent) {
				h.send(ctx, b, userID, view{text: t.placeDeleteBlockedText, markup: h.userMainMenu(ctx, userID, lang)})
				return
			}
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "заведение удалено автором", "event", "place_deleted", "user_id", userID, "place_id", id)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.placeDeletedText, markup: h.userMainMenu(ctx, userID, lang)})
	case "rm":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if myScore, sErr := h.catalog.UserPlaceScore(ctx, userID, place.ID); sErr == nil && myScore > 0 {
			h.showPlace(ctx, b, userID, lang, place.ID)
			return
		}
		morning, err := h.catalog.SetRatingReminder(ctx, userID, place.ID)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "создано напоминание об оценке", "event", "reminder_set", "user_id", userID, "place_id", place.ID)
		h.send(ctx, b, userID, reminderSetView(lang, place, morning))
	case "rmx":
		if err := h.catalog.CancelRatingReminder(ctx, userID, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "отменено напоминание об оценке", "event", "reminder_cancelled", "user_id", userID, "place_id", id)
		h.send(ctx, b, userID, view{text: t.reminderCancelledText, markup: h.userMainMenu(ctx, userID, lang)})
	case "loc":
		h.showLocation(ctx, b, userID, lang, id)
	case "php", "phd":
		h.showPhoto(ctx, b, userID, lang, action == "php", id)
	case "fgp", "fgd":
		if extra == "" {
			if action == "fgp" {
				place, _, err := h.catalog.Place(ctx, id)
				if err != nil {
					h.fail(ctx, b, userID, lang, err)
					return
				}
				h.send(ctx, b, userID, reportReasonsView(lang, true, place.ID, place.DisplayName(lang)))
				return
			}
			dish, err := h.catalog.Dish(ctx, id)
			if err != nil {
				h.fail(ctx, b, userID, lang, err)
				return
			}
			h.send(ctx, b, userID, reportReasonsView(lang, false, dish.ID, dish.Name))
			return
		}
		h.report(ctx, b, userID, lang, action == "fgp", id, domain.ReportReason(extra))
	case "delask":
		h.reset(ctx, userID)
		h.send(ctx, b, userID, deleteConfirmView(lang))
	case "delok":
		if err := h.users.Delete(ctx, userID); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "данные пользователя удалены", "event", "user_deleted", "user_id", userID)
		h.send(ctx, b, userID, view{text: t.deletedMeText, markup: h.userMainMenu(ctx, userID, lang)})
	case "modp", "hpask", "hdask", "hp", "hd", "unhp", "mp", "mto", "hmp", "hmd":
		h.onModeration(ctx, b, userID, lang, action, id, extra)
	}
}

func (h *Handler) onWidgetAdmin(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	m := q.Message.Message
	if !h.users.IsAdmin(userID) || m == nil || m.Chat.ID != userID || m.Chat.Type != models.ChatTypePrivate {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		return
	}
	scope, modeText, _ := strings.Cut(strings.TrimPrefix(q.Data, "wg:"), ":")
	var (
		state domain.WidgetAdminState
		err   error
		toast string
	)
	switch scope {
	case "me", "all":
		mode, convErr := strconv.ParseInt(modeText, 10, 64)
		if convErr != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
			return
		}
		if scope == "me" {
			err = h.users.SetWidgetMode(ctx, userID, domain.WidgetMode(mode))
		} else {
			err = h.users.SetGlobalWidgetMode(ctx, userID, domain.WidgetMode(mode))
			if err == nil && domain.WidgetMode(mode) != domain.WidgetModeOff {
				h.widgetBreaker.reset()
			}
		}
		if err == nil {
			h.syncChatMenuButton(ctx, b, userID, lang)
		}
	case "recheck":
		h.widgetBreaker.reset()
		if err = h.users.ResetAdminWidgetCheck(ctx, userID); err == nil {
			h.syncChatMenuButton(ctx, b, userID, lang)
			toast = widgetPauseResetToast
		}
	default:
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		return
	}
	state, stateErr := h.users.WidgetAdminState(ctx, userID)
	if err == nil {
		err = stateErr
	}
	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID, Text: toast})
	h.sendWidgetMode(ctx, b, q, userID, state, err)
}

func (h *Handler) sendWidgetMode(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, userID int64, state domain.WidgetAdminState, err error) {
	var v view
	switch {
	case errors.Is(err, user.ErrForbidden):
		v = view{text: statsForbiddenText}
	case err != nil:
		h.logger.ErrorContext(ctx, "не удалось сменить режим виджетов", "event", "widget_mode_failed", "user_id", userID, "error_kind", ErrorKind(err))
		v = view{text: tr(domain.LangRU).internalErrorText}
	default:
		v = widgetModeView(state, h.widgetBreaker.status())
	}
	if q != nil {
		h.updateCallbackText(ctx, b, q, v, true, "не удалось обновить статус виджетов", "widget_mode_edit_failed")
		return
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) onModeration(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, action string, id int64, extra string) {
	if !h.users.IsAdmin(userID) {
		h.send(ctx, b, userID, view{text: statsForbiddenText})
		return
	}
	t := tr(lang)
	switch action {
	case "modp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, placeModerationView(lang, place))
	case "hpask":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, hideConfirmView(lang, true, place.ID, place.DisplayName(lang)))
	case "hdask":
		dish, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, hideConfirmView(lang, false, dish.ID, dish.Name))
	case "hp":
		if err := h.catalog.HidePlace(ctx, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "заведение скрыто", "event", "place_hidden", "user_id", userID, "place_id", id)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.placeHiddenText, markup: inline(button(t.btnModUnhidePlace, "unhp:"+strconv.FormatInt(id, 10)))})
	case "unhp":
		if err := h.catalog.UnhidePlace(ctx, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "заведение возвращено в каталог", "event", "place_unhidden", "user_id", userID, "place_id", id)
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.placeUnhiddenText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, id)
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
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.dishHiddenText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, dish.PlaceID)
	case "mp":
		place, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		similar, err := h.catalog.SimilarPlaces(ctx, place.CityID, place.Name, place.Address, place.Point)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		_, top, err := h.catalog.CityTop(ctx, place.CityID)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.send(ctx, b, userID, mergeView(lang, place, mergeCandidates(similar, top)))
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
		h.reset(ctx, userID)
		h.send(ctx, b, userID, view{text: t.placeMergedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, targetID)
	case "hmp", "hmd":
		authorID, err := strconv.ParseInt(extra, 10, 64)
		if err != nil {
			return
		}
		hide, show := h.catalog.HideDishReview, h.showDish
		if action == "hmp" {
			hide, show = h.catalog.HidePlaceReview, h.showPlace
		}
		if err := hide(ctx, id, authorID); err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "отзыв скрыт", "event", "review_hidden", "user_id", userID, "target_id", id)
		h.send(ctx, b, userID, view{text: t.reviewHiddenText, markup: h.userMainMenu(ctx, userID, lang)})
		show(ctx, b, userID, lang, id)
	}
}

func (h *Handler) nearby(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, p domain.Point, ref string, restoreMenu bool) {
	h.reset(ctx, userID)
	if restoreMenu || h.mapURL == "" || !h.inlineCardStars(ctx, userID) {
		h.send(ctx, b, userID, view{text: tr(lang).nearbyLoadingText, markup: h.userMainMenu(ctx, userID, lang)})
	}
	v, err := h.loadNearbyView(ctx, userID, lang, p, ref, false)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) loadNearbyView(ctx context.Context, userID int64, lang domain.Lang, p domain.Point, ref string, textOnly bool) (view, error) {
	places, extended, err := h.catalog.Nearby(ctx, p)
	if err != nil {
		return view{}, err
	}
	h.logger.InfoContext(ctx, "поиск рядом", "event", "nearby_search", "user_id", userID, "result_count", len(places), "extended", extended)
	if ref == "" {
		h.rememberCity(ctx, userID, dominantCity(places))
		ref = h.users.SaveNearby(userID, p)
	}
	total := len(places)
	if len(places) > 0 {
		if len(places) >= catalog.ListLimit {
			if _, _, cnt, pErr := h.catalog.NearbyPlacesPage(ctx, p, extended, false, false, 0); pErr == nil && cnt > total {
				total = cnt
			}
		}
	}
	panelOnly := !textOnly && h.mapURL != "" && h.inlineCardStars(ctx, userID) && len(places) > 0 && ref != ""
	compact := !textOnly && h.mapURL != "" && len(places) > 0 && ref != ""
	v := nearbyView(lang, ref, places, total, extended, compact)
	if textOnly {
		v.widget = nil
	}
	if panelOnly {
		title := tr(lang).nearbyTitle
		if extended {
			title = tr(lang).nearbyExtTitle
		}
		v.text = title
		v.markup = inline()
	}
	if len(places) > 0 {
		h.addMapButton(&v, userID, lang, "nearby", ref, "", panelOnly)
	}
	return v, nil
}

func (h *Handler) addMapButton(v *view, userID int64, lang domain.Lang, key, value, sort string, primary bool) {
	if value == "" {
		return
	}
	query := url.Values{key: {value}, "lang": {string(lang)}}
	if sort != "" {
		query.Set("sort", sort)
	}
	panelURL := h.mapLink(userID, query)
	if panelURL == "" {
		return
	}
	btn := models.InlineKeyboardButton{
		Text:   tr(lang).btnPlacesMap,
		WebApp: &models.WebAppInfo{URL: panelURL},
	}
	if primary {
		btn.Style = btnStylePrimary
	}
	row := []models.InlineKeyboardButton{btn}
	if text, ok := v.markup.(*models.InlineKeyboardMarkup); ok {
		text.InlineKeyboard = append([][]models.InlineKeyboardButton{row}, text.InlineKeyboard...)
	}
	if widget, ok := v.widgetMarkup.(*models.InlineKeyboardMarkup); ok {
		widget.InlineKeyboard = append([][]models.InlineKeyboardButton{row}, widget.InlineKeyboard...)
	}
}

func (h *Handler) cities(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	v, err := h.citiesPage(ctx, lang, 0, false)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) citiesPage(ctx context.Context, lang domain.Lang, page int, pick bool) (view, error) {
	cities, page, total, err := h.catalog.CitiesPage(ctx, page, catalog.ListLimit)
	if err != nil {
		return view{}, err
	}
	v := citiesView(lang, cities, page, total, pick)
	if !pick && page == 0 && len(cities) > 0 {
		v.widget = citiesListWidget(lang, cities, total)
		v.widgetMarkup = inline(button(tr(lang).btnNearby, "nearby"))
	}
	return v, nil
}

func (h *Handler) best(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	city, err := h.catalog.PreferredCity(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if city.ID == 0 {
		h.cities(ctx, b, userID, lang)
		return
	}
	if err := h.showCityErr(ctx, b, userID, lang, city.ID); err != nil {
		h.fail(ctx, b, userID, lang, err)
	}
}

func (h *Handler) rememberCity(ctx context.Context, userID, cityID int64) {
	if cityID <= 0 {
		return
	}
	current, err := h.catalog.PreferredCity(ctx, userID)
	if err != nil {
		h.logger.WarnContext(ctx, "не удалось прочитать город", ErrorAttrs(err, "event", "city_read_failed")...)
		return
	}
	if current.ID != 0 {
		return
	}
	if err := h.catalog.SetPreferredCity(ctx, userID, cityID); err != nil {
		h.logger.WarnContext(ctx, "не удалось запомнить город", ErrorAttrs(err, "event", "city_remember_failed", "city_id", cityID)...)
	}
}

func dominantCity(places []domain.Place) int64 {
	count := map[int64]int{}
	var best int64
	for _, p := range places {
		count[p.CityID]++
		if count[p.CityID] > count[best] {
			best = p.CityID
		}
	}
	return best
}

func (h *Handler) search(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, query string) {
	places, dishes, err := h.catalog.Search(ctx, userID, query)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	cities, err := h.catalog.FindCities(ctx, query)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if len(cities) > 0 {
		h.send(ctx, b, userID, view{text: fmt.Sprintf(tr(lang).searchCitiesTitle, html.EscapeString(query)), markup: inline(cityRows(lang, cities, "c")...)})
		if len(places) == 0 && len(dishes) == 0 {
			return
		}
	}
	h.logger.InfoContext(ctx, "поиск по названию", "event", "catalog_search", "user_id", userID, "places_count", len(places), "dishes_count", len(dishes))
	h.recordEvent(ctx, userID, domain.EventCatalogSearch, "", len(places) == 0 && len(dishes) == 0)
	views := searchViews(lang, query, places, dishes)
	h.venueButtonsToPanel(ctx, userID, lang, dishes, views)
	for _, v := range views {
		h.send(ctx, b, userID, v)
	}
}

func (h *Handler) venueButtonsToPanel(ctx context.Context, userID int64, lang domain.Lang, dishes []domain.Dish, views []view) {
	if h.mapURL == "" || !h.inlineCardStars(ctx, userID) {
		return
	}
	placeOfDish := make(map[int64]int64, len(dishes))
	for _, d := range dishes {
		placeOfDish[d.ID] = d.PlaceID
	}
	for vi := range views {
		markup, ok := views[vi].markup.(*models.InlineKeyboardMarkup)
		if !ok {
			continue
		}
		for ri := range markup.InlineKeyboard {
			for ci := range markup.InlineKeyboard[ri] {
				btn := &markup.InlineKeyboard[ri][ci]
				kind, idText, _ := strings.Cut(btn.CallbackData, ":")
				if kind != "p" && kind != "d" {
					continue
				}
				id, err := strconv.ParseInt(idText, 10, 64)
				if err != nil || id <= 0 {
					continue
				}
				placeID, dishID := id, int64(0)
				if kind == "d" {
					placeID, dishID = placeOfDish[id], id
				}
				panelURL := h.panelPlaceURL(userID, lang, placeID, dishID)
				if panelURL == "" {
					continue
				}
				*btn = models.InlineKeyboardButton{Text: btn.Text, WebApp: &models.WebAppInfo{URL: panelURL}}
			}
		}
	}
}

func (h *Handler) startNearby(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	if point, ref := h.users.CurrentNearby(userID); ref != "" {
		h.nearby(ctx, b, userID, lang, point, ref, false)
		return
	}
	h.requestNearby(ctx, b, userID, lang)
}

func (h *Handler) requestNearby(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	h.users.ClearNearby(userID)
	h.setDialog(ctx, userID, domain.Dialog{Step: domain.StepNearby})
	t := tr(lang)
	h.send(ctx, b, userID, view{text: t.askNearbyText, markup: locationKeyboard(lang)})
}

func (h *Handler) startPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	city, err := h.catalog.PreferredCity(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if city.ID == 0 {
		h.pickPlaceCity(ctx, b, userID, lang, "")
		return
	}
	h.askPlaceWhere(ctx, b, userID, lang, city)
}

func (h *Handler) pickPlaceCity(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, query string) {
	var cities []domain.CityStat
	var err error
	if query == "" {
		cities, _, _, err = h.catalog.CitiesPage(ctx, 0, catalog.ListLimit)
	} else {
		cities, err = h.catalog.FindCities(ctx, query)
	}
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.setDialog(ctx, userID, domain.Dialog{Step: domain.StepPlaceCity})
	h.send(ctx, b, userID, placeCitiesView(lang, cities, query != ""))
}

func (h *Handler) askPlaceWhere(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, city domain.City) {
	t := tr(lang)
	h.setDialog(ctx, userID, domain.Dialog{Step: domain.StepPlaceWhere, City: city})
	h.send(ctx, b, userID, view{text: fmt.Sprintf(t.askPlaceWhereText, html.EscapeString(city.Name)), markup: placeLocationKeyboard(lang)})
}

func (h *Handler) placeAt(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d domain.Dialog, p domain.Point, venue *models.Venue) {
	d.Point = &p
	if venue != nil {
		d.Address = venue.Address
		if strings.TrimSpace(venue.Title) != "" {
			h.savePlace(ctx, b, userID, lang, d, venue.Title)
			return
		}
	}
	h.askPlaceName(ctx, b, userID, lang, d)
}

func (h *Handler) placeID(ctx context.Context, id int64) int64 {
	if p, _, err := h.catalog.Place(ctx, id); err == nil {
		return p.ID
	}
	return id
}

func (h *Handler) userTargetScore(ctx context.Context, userID int64, place bool, id int64) domain.Score {
	if place {
		score, _ := h.catalog.UserPlaceScore(ctx, userID, id)
		return score
	}
	score, _ := h.catalog.UserDishScore(ctx, userID, id)
	return score
}

func (h *Handler) startRate(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, name string) {
	err := h.catalog.CanRate(ctx, userID)
	if errors.Is(err, domain.ErrRateLimit) && h.userTargetScore(ctx, userID, place, id) > 0 {
		err = nil
	}
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.promptRate(ctx, b, userID, lang, place, id, name)
}

func (h *Handler) promptRate(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, name string) {
	kind := "d"
	if place {
		kind = "p"
	}
	h.reset(ctx, userID)
	myScore := h.userTargetScore(ctx, userID, place, id)
	var placeCard domain.Place
	var hasPlace bool
	if place {
		if p, _, err := h.catalog.Place(ctx, id); err == nil {
			placeCard, hasPlace = p, true
			if p.ID != id {
				id = p.ID
				myScore, _ = h.catalog.UserPlaceScore(ctx, userID, p.ID)
			}
			name = p.DisplayName(lang)
		}
	}
	v := rateView(lang, name, kind, id, myScore)
	if place {
		if hasPlace {
			v.widget = placeWidget(lang, placeCard, myScore)
		}
	} else {
		if d, err := h.catalog.Dish(ctx, id); err == nil {
			v.widget = dishWidget(lang, d, myScore)
		}
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) report(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, reason domain.ReportReason) {
	if place {
		p, fresh, err := h.catalog.ReportPlace(ctx, userID, id, reason)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.logger.InfoContext(ctx, "отправлена жалоба", "event", "report_submitted", "user_id", userID, "target", "place", "target_id", p.ID, "reason", string(reason), "is_new", fresh)
		h.send(ctx, b, userID, view{text: tr(lang).reportSavedText})
		if fresh {
			h.notifyAdmins(ctx, b, true, p.ID, func(adminLang domain.Lang, at texts) string {
				return fmt.Sprintf(at.modReportPlaceText, html.EscapeString(p.DisplayName(adminLang)), html.EscapeString(p.CityName), html.EscapeString(reportReasonLabel(at, reason)))
			})
		}
		return
	}
	d, fresh, err := h.catalog.ReportDish(ctx, userID, id, reason)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "отправлена жалоба", "event", "report_submitted", "user_id", userID, "target", "dish", "target_id", d.ID, "reason", string(reason), "is_new", fresh)
	h.send(ctx, b, userID, view{text: tr(lang).reportSavedText})
	if fresh {
		h.notifyAdmins(ctx, b, false, d.ID, func(adminLang domain.Lang, at texts) string {
			return fmt.Sprintf(at.modReportDishText, html.EscapeString(d.Name), html.EscapeString(d.DisplayPlaceName(adminLang)), html.EscapeString(reportReasonLabel(at, reason)))
		})
	}
}

func (h *Handler) askPlaceName(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d domain.Dialog) {
	t := tr(lang)
	d.Step = domain.StepPlaceName
	h.setDialog(ctx, userID, d)
	where := d.City.Name
	if d.Address != "" {
		where += ", " + d.Address
	}
	h.send(ctx, b, userID, view{text: fmt.Sprintf(t.askPlaceNameText, html.EscapeString(where)), markup: h.userMainMenu(ctx, userID, lang)})
}

func (h *Handler) savePlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d domain.Dialog, name string) {
	similar, err := h.catalog.SimilarPlaces(ctx, d.City.ID, name, d.Address, d.Point)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	d.Step = domain.StepConfirmPlace
	d.PlaceName = name
	d.DraftID = rand.Text()
	h.setDialog(ctx, userID, d)
	h.send(ctx, b, userID, duplicatePlacesView(lang, name, d.City, d.Address, similar, d.DraftID))
}

func (h *Handler) userBadges(ctx context.Context, userID int64) ([]domain.Badge, bool) {
	prof, err := h.users.Profile(ctx, userID)
	if err != nil {
		h.logger.WarnContext(ctx, "не удалось загрузить бейджи профиля", "event", "profile_badges_failed", "user_id", userID, "error_kind", ErrorKind(err))
		return nil, false
	}
	return prof.Badges(), true
}

func (h *Handler) notifyNewBadges(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, before []domain.Badge, ok bool) {
	if !ok {
		return
	}
	after, afterOK := h.userBadges(ctx, userID)
	if !afterOK {
		return
	}
	candidates := domain.NewBadges(before, after)
	if len(candidates) == 0 {
		return
	}
	unlocked, err := h.users.ClaimBadgeNotifications(ctx, userID, candidates)
	if err != nil {
		h.logger.WarnContext(ctx, "не удалось учесть уведомление о бейдже", "event", "badge_notification_failed", "user_id", userID, "error_kind", ErrorKind(err))
		return
	}
	if len(unlocked) == 0 {
		return
	}
	h.logger.InfoContext(ctx, "открыт новый бейдж", "event", "badge_unlocked", "user_id", userID, "count", len(unlocked))
	if h.badgeAnimationID != "" && slices.Contains(unlocked, domain.BadgeDishCritic) {
		animationCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		_, err := b.SendAnimation(animationCtx, &bot.SendAnimationParams{
			ChatID:              userID,
			Animation:           &models.InputFileString{Data: h.badgeAnimationID},
			DisableNotification: true,
		})
		cancel()
		if err != nil {
			h.logger.WarnContext(ctx, "не удалось отправить анимацию бейджа", "event", "badge_animation_failed", "user_id", userID, "error_kind", ErrorKind(err))
		}
	}
	h.send(ctx, b, userID, badgeUnlockedView(lang, unlocked))
}

func (h *Handler) createPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, d domain.Dialog, name string) {
	beforeBadges, badgesOK := h.userBadges(ctx, userID)
	id, err := h.catalog.AddPlace(ctx, userID, d.City.ID, name, d.Address, d.Point)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "добавлено заведение", "event", "place_added", "user_id", userID, "place_id", id, "city_id", d.City.ID)
	h.rememberPlacePhoto(userID, pendingPlacePhoto{placeID: id})
	h.reset(ctx, userID)
	if h.inlineCardStars(ctx, userID) {
		h.send(ctx, b, userID, placeAddedView(lang, d.City.Name, name, h.panelPlaceURL(userID, lang, id, 0)))
	} else {
		h.send(ctx, b, userID, view{text: tr(lang).placeSavedText, markup: h.userMainMenu(ctx, userID, lang)})
		h.showPlace(ctx, b, userID, lang, id)
	}
	h.notifyNewBadges(ctx, b, userID, lang, beforeBadges, badgesOK)
}

func (h *Handler) saveScore(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang, place bool, id int64, score domain.Score, source string) {
	userID := q.From.ID
	beforeBadges, badgesOK := h.userBadges(ctx, userID)
	rate := h.catalog.RateDish
	target := "dish"
	if place {
		p, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		id = p.ID
		rate = h.catalog.RatePlace
		target = "place"
	}
	if err := rate(ctx, userID, id, score); err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "сохранена оценка", "event", "rating_saved", "user_id", userID, "target", target, "target_id", id, "source", source)
	h.recordEvent(ctx, userID, domain.EventRatingSaved, source, false)
	if place {
		h.flushPlacePhoto(ctx, userID, id)
	}
	h.reset(ctx, userID)
	h.updateRateText(ctx, b, q, rateSavedView(lang, place, id, score), true)
	h.notifyNewBadges(ctx, b, userID, lang, beforeBadges, badgesOK)
}

func (h *Handler) updateRateText(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, v view, alwaysDeliver bool) {
	h.updateCallbackText(ctx, b, q, v, alwaysDeliver, "не удалось обновить сообщение оценки", "rate_text_edit_failed")
}

func (h *Handler) updateCallbackText(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, v view, alwaysDeliver bool, logMsg, logEvent string) {
	userID := q.From.ID
	if m := q.Message.Message; m != nil && m.ID > 0 && m.Chat.ID == userID && m.Chat.Type == models.ChatTypePrivate && m.Widget == nil && m.Text != "" {
		_, err := b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:             userID,
			MessageID:          m.ID,
			Text:               v.text,
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
			ReplyMarkup:        v.markup,
		})
		if err == nil || messageNotModified(err) {
			return
		}
		h.logger.WarnContext(ctx, logMsg, ErrorAttrs(err, "event", logEvent, "user_id", userID)...)
		if !alwaysDeliver && !errors.Is(err, bot.ErrorBadRequest) && !errors.Is(err, bot.ErrorNotFound) {
			return
		}
	}
	h.sendText(ctx, b, userID, v)
}

func messageNotModified(err error) bool {
	return errors.Is(err, bot.ErrorBadRequest) && strings.Contains(strings.ToLower(TelegramError(err)), "message is not modified")
}

func (h *Handler) saveReview(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64, reviewText, photoID string) bool {
	beforeBadges, badgesOK := h.userBadges(ctx, userID)
	save, show := h.catalog.SaveDishReview, h.showDish
	target := "dish"
	if place {
		id = h.placeID(ctx, id)
		save, show = h.catalog.SavePlaceReview, h.showPlace
		target = "place"
	}
	freshPhoto, err := save(ctx, userID, id, reviewText, photoID, false)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return false
	}
	h.logger.InfoContext(ctx, "сохранён отзыв", "event", "review_saved", "user_id", userID, "target", target, "target_id", id)
	h.reset(ctx, userID)
	h.send(ctx, b, userID, view{text: tr(lang).reviewSavedText, markup: h.userMainMenu(ctx, userID, lang)})
	show(ctx, b, userID, lang, id)
	h.notifyNewBadges(ctx, b, userID, lang, beforeBadges, badgesOK)
	if freshPhoto {
		if place {
			if p, _, err := h.catalog.Place(ctx, id); err == nil {
				h.notifyAdmins(ctx, b, true, p.ID, func(adminLang domain.Lang, t texts) string {
					return fmt.Sprintf(t.modPhotoPlaceText, html.EscapeString(p.DisplayName(adminLang)), html.EscapeString(p.CityName))
				})
			}
		} else {
			if d, err := h.catalog.Dish(ctx, id); err == nil {
				h.notifyAdmins(ctx, b, false, d.ID, func(adminLang domain.Lang, t texts) string {
					return fmt.Sprintf(t.modPhotoDishText, html.EscapeString(d.Name), html.EscapeString(d.DisplayPlaceName(adminLang)))
				})
			}
		}
	}
	return true
}

func (h *Handler) showPlaceDishes(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, placeID int64, page int) {
	place, dishes, err := h.catalog.Place(ctx, placeID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, placeDishesView(lang, place, dishes, page))
}

func mergeCandidates(similar, top []domain.Place) []domain.Place {
	seen := make(map[int64]bool, len(similar)+len(top))
	out := make([]domain.Place, 0, len(similar)+len(top))
	for _, p := range similar {
		if !seen[p.ID] {
			seen[p.ID] = true
			out = append(out, p)
		}
	}
	for _, p := range top {
		if !seen[p.ID] && len(out) < catalog.ListLimit {
			seen[p.ID] = true
			out = append(out, p)
		}
	}
	return out
}

func (h *Handler) rememberReviewAlbum(userID int64, groupID string) {
	h.albumMu.Lock()
	h.reviewAlbums[userID] = groupID
	h.albumMu.Unlock()
}

func (h *Handler) clearReviewAlbum(userID int64) {
	h.albumMu.Lock()
	delete(h.reviewAlbums, userID)
	h.albumMu.Unlock()
}

func (h *Handler) isHandledReviewAlbum(userID int64, groupID string) bool {
	h.albumMu.Lock()
	defer h.albumMu.Unlock()
	return groupID != "" && h.reviewAlbums[userID] == groupID
}

func (h *Handler) notifyAdmins(ctx context.Context, b *bot.Bot, place bool, targetID int64, buildText func(domain.Lang, texts) string) {
	cbPrefix := "d:"
	if place {
		cbPrefix = "p:"
	}
	cbData := cbPrefix + strconv.FormatInt(targetID, 10)
	for _, adminID := range h.users.AdminIDs() {
		adminLang := h.users.ResolveLang(ctx, adminID, "ru")
		t := tr(adminLang)
		btnText := t.btnModOpenDish
		if place {
			btnText = t.btnModOpenPlace
		}
		h.send(ctx, b, adminID, view{
			text:   buildText(adminLang, t),
			markup: inline([]models.InlineKeyboardButton{{Text: btnText, CallbackData: cbData, Style: btnStylePrimary}}),
		})
	}
}

func (h *Handler) showLocation(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) {
	place, _, err := h.catalog.Place(ctx, id)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if place.Point == nil {
		h.send(ctx, b, userID, view{text: tr(lang).notFoundText})
		return
	}
	if place.Address != "" {
		if _, err := b.SendVenue(ctx, &bot.SendVenueParams{
			ChatID:    userID,
			Latitude:  place.Point.Lat,
			Longitude: place.Point.Lon,
			Title:     place.DisplayName(lang),
			Address:   place.Address,
		}); err != nil {
			h.logger.ErrorContext(ctx, "не удалось отправить точку заведения", ErrorAttrs(err, "event", "send_venue_failed", "user_id", userID)...)
		}
		return
	}
	if _, err := b.SendLocation(ctx, &bot.SendLocationParams{
		ChatID:    userID,
		Latitude:  place.Point.Lat,
		Longitude: place.Point.Lon,
	}); err != nil {
		h.logger.ErrorContext(ctx, "не удалось отправить координаты заведения", ErrorAttrs(err, "event", "send_location_failed", "user_id", userID)...)
	}
}

func (h *Handler) showPhoto(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, place bool, id int64) {
	var reviews []domain.Review
	if place {
		p, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		reviews = p.Reviews
	} else {
		d, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		reviews = d.Reviews
	}
	for _, r := range reviews {
		if r.PhotoFileID == "" {
			continue
		}
		if _, err := b.SendPhoto(ctx, &bot.SendPhotoParams{
			ChatID: userID,
			Photo:  &models.InputFileString{Data: r.PhotoFileID},
		}); err != nil {
			h.logger.ErrorContext(ctx, "не удалось отправить фото", ErrorAttrs(err, "event", "send_photo_failed", "user_id", userID)...)
		}
		return
	}
	h.send(ctx, b, userID, view{text: tr(lang).notFoundText})
}

func (h *Handler) openDeepLink(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, link domain.DeepLink) {
	var err error
	switch link.Kind {
	case domain.DeepLinkPlace, domain.DeepLinkQR:
		err = h.showPlaceErr(ctx, b, userID, lang, link.ID)
	case domain.DeepLinkDish:
		err = h.showDishErr(ctx, b, userID, lang, link.ID)
	}
	if errors.Is(err, domain.ErrNotFound) {
		h.send(ctx, b, userID, view{text: tr(lang).welcomeText, markup: h.userMainMenu(ctx, userID, lang)})
		return
	}
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, view{text: tr(lang).deepLinkMenuHint, markup: h.userMainMenu(ctx, userID, lang)})
}

func (h *Handler) RunBackground(ctx context.Context, b *bot.Bot) {
	ticker := time.NewTicker(reminderPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.sendDueReminders(ctx, b)
			h.purgeHistory(ctx)
		}
	}
}

func (h *Handler) purgeHistory(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	if err := h.users.PurgeHistory(ctx); err != nil {
		h.logger.WarnContext(ctx, "не удалось очистить старую историю", "event", "history_purge_failed", "error_kind", ErrorKind(err))
	}
}

func (h *Handler) sendDueReminders(ctx context.Context, b *bot.Bot) {
	loadCtx, cancel := context.WithTimeout(ctx, updateTimeout)
	due, err := h.catalog.DueRatingReminders(loadCtx)
	cancel()
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось выбрать напоминания об оценке", "event", "reminders_load_failed", "error_kind", ErrorKind(err))
		return
	}
	baseCtx := context.WithoutCancel(ctx)
	for _, r := range due {
		sendCtx, sendCancel := context.WithTimeout(baseCtx, updateTimeout)
		ok := h.sendText(sendCtx, b, r.UserID, reminderView(r))
		sendCancel()
		if ok {
			h.logger.InfoContext(baseCtx, "отправлено напоминание об оценке", "event", "reminder_sent", "user_id", r.UserID, "place_id", r.PlaceID)
		}
	}
}

func (h *Handler) showCityErr(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) error {
	v, err := h.loadCityView(ctx, userID, lang, id, false)
	if err != nil {
		return err
	}
	h.send(ctx, b, userID, v)
	return nil
}

func (h *Handler) loadCityView(ctx context.Context, userID int64, lang domain.Lang, id int64, textOnly bool) (view, error) {
	c, places, err := h.catalog.CityTop(ctx, id)
	if err != nil {
		return view{}, err
	}
	total := len(places)
	if len(places) >= catalog.ListLimit {
		if _, _, cnt, pErr := h.catalog.CityPlacesPage(ctx, id, false, false, 0); pErr == nil && cnt > total {
			total = cnt
		}
	}
	h.logger.InfoContext(ctx, "загружен топ города", "event", "city_top_loaded", "user_id", userID, "city_id", id, "result_count", len(places))
	panelOnly := !textOnly && h.mapURL != "" && h.inlineCardStars(ctx, userID) && len(places) > 0
	compact := (!textOnly && h.mapURL != "" && c.HasMapPlaces && len(places) > 0) || panelOnly
	v := cityView(lang, h.username, c, places, total, compact)
	if panelOnly {
		v.text = fmt.Sprintf(tr(lang).cityTitle, html.EscapeString(c.Name))
		v.markup = inline()
	}
	if c.HasMapPlaces || panelOnly {
		h.addMapButton(&v, userID, lang, "city", strconv.FormatInt(c.ID, 10), "reviews", panelOnly)
	}
	if textOnly {
		v.widget = nil
	}
	return v, nil
}

func (h *Handler) onShowList(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	action, arg, _ := strings.Cut(q.Data, ":")
	switch action {
	case "cp", "cu":
		page, err := strconv.Atoi(arg)
		if err != nil || page < 0 {
			return
		}
		v, err := h.citiesPage(ctx, lang, page, action == "cu")
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		h.updateListText(ctx, b, q, v)
	case "ct", "cc":
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil || id <= 0 {
			return
		}
		expand := action == "ct"
		v, err := h.loadCityView(ctx, userID, lang, id, expand)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if expand {
			v = withCollapse(v, lang, "cc:"+arg)
		}
		h.updateListText(ctx, b, q, v)
	case "nt", "nc":
		point, ok := h.users.NearbyPoint(userID, arg)
		if !ok {
			h.updateListText(ctx, b, q, view{text: tr(lang).nearbyExpiredText})
			return
		}
		expand := action == "nt"
		v, err := h.loadNearbyView(ctx, userID, lang, point, arg, expand)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		if expand {
			v = withCollapse(v, lang, "nc:"+arg)
		}
		h.updateListText(ctx, b, q, v)
	}
}

func withCollapse(v view, lang domain.Lang, data string) view {
	if m, ok := v.markup.(*models.InlineKeyboardMarkup); ok {
		m.InlineKeyboard = append(m.InlineKeyboard, button(tr(lang).btnCollapseList, data))
	}
	return v
}

func (h *Handler) showPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) {
	if err := h.showPlaceErr(ctx, b, userID, lang, id); err != nil {
		h.fail(ctx, b, userID, lang, err)
	}
}

func (h *Handler) inlineCardStars(ctx context.Context, userID int64) bool {
	if h.widgetBreaker.isBlocked() {
		return true
	}
	useWidget, _, err := h.users.PrepareWidget(ctx, userID)
	return err == nil && !useWidget
}

func (h *Handler) userMainMenu(ctx context.Context, userID int64, lang domain.Lang) *models.ReplyKeyboardMarkup {
	menu := mainMenuFor(lang)
	if h.mapURL == "" {
		return menu
	}
	search, actions := menu.Keyboard[0], menu.Keyboard[1]
	menu.Keyboard = [][]models.KeyboardButton{{actions[0], search[1], actions[1]}}
	if h.inlineCardStars(ctx, userID) {
		city, err := h.catalog.PreferredCity(ctx, userID)
		if err != nil {
			h.logger.WarnContext(ctx, "не удалось прочитать город для мэтча", ErrorAttrs(err, "event", "discover_city_read_failed", "user_id", userID)...)
		}
		menu.Keyboard[0][1].WebApp = &models.WebAppInfo{URL: h.panelDiscoverURL(userID, lang, city)}
	}
	return menu
}

func (h *Handler) onRateCard(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	action, arg, _ := strings.Cut(q.Data, ":")
	idText, starText, ok := strings.Cut(arg, ":")
	id, err := strconv.ParseInt(idText, 10, 64)
	n, starErr := strconv.Atoi(starText)
	if !ok || (action != "spc" && action != "sdc") || err != nil || id <= 0 || starErr != nil || n < 1 || n > 5 {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		return
	}
	score := domain.Score(n * 10)
	isPlace := action == "spc"
	rate, target := h.catalog.RateDish, "dish"
	var (
		myScore  domain.Score
		scoreErr error
	)
	if isPlace {
		p, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
			h.fail(ctx, b, userID, lang, err)
			return
		}
		id = p.ID
		rate, target = h.catalog.RatePlace, "place"
		myScore, scoreErr = h.catalog.UserPlaceScore(ctx, userID, id)
	} else {
		myScore, scoreErr = h.catalog.UserDishScore(ctx, userID, id)
	}
	if scoreErr == nil && myScore == score {
		h.deleteCardRating(ctx, b, q, lang, isPlace, id)
		return
	}
	beforeBadges, badgesOK := h.userBadges(ctx, userID)
	if err := rate(ctx, userID, id, score); err != nil {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		h.fail(ctx, b, userID, lang, err)
		return
	}
	toast := fmt.Sprintf(tr(lang).toastRatingSavedFmt, score)
	if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID, Text: toast}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на нажатие", ErrorAttrs(err, "event", "callback_answer_failed", "user_id", userID)...)
	}
	h.logger.InfoContext(ctx, "сохранена оценка", "event", "rating_saved", "user_id", userID, "target", target, "target_id", id, "source", "button")
	h.recordEvent(ctx, userID, domain.EventRatingSaved, "button", false)
	if isPlace {
		h.flushPlacePhoto(ctx, userID, id)
	}
	h.reset(ctx, userID)
	updated := false
	if m := q.Message.Message; m != nil && m.ID > 0 && m.Chat.ID == userID && m.Chat.Type == models.ChatTypePrivate && m.Widget == nil {
		if v, ok := h.inlineCardView(ctx, userID, lang, isPlace, id); ok {
			updated = h.updateCardMessage(ctx, b, q, v)
		}
	}
	if !updated {
		h.send(ctx, b, userID, rateSavedView(lang, isPlace, id, score))
	}
	h.notifyNewBadges(ctx, b, userID, lang, beforeBadges, badgesOK)
}

func (h *Handler) deleteCardRating(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang, isPlace bool, id int64) {
	userID := q.From.ID
	target, remove, show := "dish", h.catalog.DeleteDishRating, h.showDish
	if isPlace {
		target, remove, show = "place", h.catalog.DeletePlaceRating, h.showPlace
	}
	err := remove(ctx, userID, id)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if err == nil {
		h.logger.InfoContext(ctx, "оценка удалена автором", "event", "rating_deleted", "user_id", userID, "target", target, "target_id", id)
	}
	toast := tr(lang).ratingDeletedText
	if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID, Text: toast}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на нажатие", ErrorAttrs(err, "event", "callback_answer_failed", "user_id", userID)...)
	}
	h.reset(ctx, userID)
	updated := false
	if m := q.Message.Message; m != nil && m.ID > 0 && m.Chat.ID == userID && m.Chat.Type == models.ChatTypePrivate && m.Widget == nil {
		if v, ok := h.inlineCardView(ctx, userID, lang, isPlace, id); ok {
			updated = h.updateCardMessage(ctx, b, q, v)
		}
	}
	if !updated {
		h.send(ctx, b, userID, view{text: toast, markup: h.userMainMenu(ctx, userID, lang)})
		show(ctx, b, userID, lang, id)
	}
}

func (h *Handler) inlineCardView(ctx context.Context, userID int64, lang domain.Lang, isPlace bool, id int64) (view, bool) {
	if isPlace {
		place, dishes, err := h.catalog.Place(ctx, id)
		if err != nil {
			return view{}, false
		}
		saved, _ := h.catalog.IsPlaceSaved(ctx, userID, place.ID)
		myScore, _ := h.catalog.UserPlaceScore(ctx, userID, place.ID)
		v := placeView(lang, h.username, place, dishes, myScore, saved, h.users.IsAdmin(userID), true, h.canDeletePlace(ctx, userID, place))
		usePanelCard(&v, lang, h.panelPlaceURL(userID, lang, place.ID, 0))
		return v, true
	}
	dish, err := h.catalog.Dish(ctx, id)
	if err != nil {
		return view{}, false
	}
	myScore, _ := h.catalog.UserDishScore(ctx, userID, id)
	v := dishView(lang, h.username, dish, myScore, h.users.IsAdmin(userID), true)
	usePanelCard(&v, lang, h.panelPlaceURL(userID, lang, dish.PlaceID, dish.ID))
	return v, true
}

func (h *Handler) panelPlaceURL(userID int64, lang domain.Lang, placeID, dishID int64) string {
	if placeID <= 0 {
		return ""
	}
	query := url.Values{"place": {strconv.FormatInt(placeID, 10)}, "lang": {string(lang)}}
	if dishID > 0 {
		query.Set("dish", strconv.FormatInt(dishID, 10))
	}
	return h.mapLink(userID, query)
}

func (h *Handler) panelSavedCityURL(userID int64, lang domain.Lang, cityID int64) string {
	query := url.Values{"view": {"saved"}, "lang": {string(lang)}}
	if cityID > 0 {
		query.Set("city", strconv.FormatInt(cityID, 10))
	}
	return h.mapLink(userID, query)
}

func (h *Handler) panelAddURL(lang domain.Lang) string {
	u, err := url.Parse(h.mapURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return ""
	}
	query := u.Query()
	query.Set("view", "add")
	query.Set("lang", string(lang))
	u.RawQuery = query.Encode()
	return u.String()
}

func (h *Handler) panelDiscoverURL(userID int64, lang domain.Lang, city domain.City) string {
	query := url.Values{"view": {"discover"}, "lang": {string(lang)}}
	if city.ID > 0 {
		query.Set("city", strconv.FormatInt(city.ID, 10))
		query.Set("cityName", city.Name)
	}
	return h.mapLink(userID, query)
}

func (h *Handler) mapLink(userID int64, query url.Values) string {
	if h.mapURL == "" {
		return ""
	}
	if h.mapToken != nil && userID > 0 {
		if token := h.mapToken(userID); token != "" {
			query.Set("t", token)
		}
	}
	return h.mapURL + "?" + query.Encode()
}

func (h *Handler) updateCardMessage(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, v view) bool {
	userID := q.From.ID
	m := q.Message.Message
	if m == nil || m.ID <= 0 || m.Chat.ID != userID || m.Chat.Type != models.ChatTypePrivate || m.Widget != nil {
		return false
	}
	var edit func(string) error
	logMsg, logEvent := "не удалось обновить карточку", "card_edit_failed"
	if m.Text != "" {
		edit = func(text string) error {
			_, err := b.EditMessageText(ctx, &bot.EditMessageTextParams{
				ChatID:             userID,
				MessageID:          m.ID,
				Text:               text,
				ParseMode:          models.ParseModeHTML,
				LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
				ReplyMarkup:        v.markup,
			})
			return err
		}
	} else {
		if utf8.RuneCountInString(v.text) > maxCaptionRunes {
			return false
		}
		logMsg, logEvent = "не удалось обновить подпись карточки", "card_caption_edit_failed"
		edit = func(text string) error {
			_, err := b.EditMessageCaption(ctx, &bot.EditMessageCaptionParams{
				ChatID:      userID,
				MessageID:   m.ID,
				Caption:     text,
				ParseMode:   models.ParseModeHTML,
				ReplyMarkup: v.markup,
			})
			return err
		}
	}
	err := edit(v.text)
	if err == nil || messageNotModified(err) {
		return true
	}
	if strings.Contains(v.text, "<tg-time") {
		if retryErr := edit(stripTgTime(v.text)); retryErr == nil || messageNotModified(retryErr) {
			return true
		} else {
			err = retryErr
		}
	}
	h.logger.WarnContext(ctx, logMsg, ErrorAttrs(err, "event", logEvent, "user_id", userID)...)
	return false
}

func (h *Handler) showPlaceErr(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) error {
	place, dishes, err := h.catalog.Place(ctx, id)
	if err != nil {
		return err
	}
	saved, _ := h.catalog.IsPlaceSaved(ctx, userID, place.ID)
	myScore, _ := h.catalog.UserPlaceScore(ctx, userID, place.ID)
	h.logger.InfoContext(ctx, "загружена карточка заведения", "event", "place_card_loaded", "user_id", userID, "place_id", place.ID)
	h.recordEvent(ctx, userID, domain.EventCardOpened, "place", false)
	inlineStars := h.inlineCardStars(ctx, userID)
	v := placeView(lang, h.username, place, dishes, myScore, saved, h.users.IsAdmin(userID), inlineStars, h.canDeletePlace(ctx, userID, place))
	if inlineStars {
		usePanelCard(&v, lang, h.panelPlaceURL(userID, lang, place.ID, 0))
	}
	h.send(ctx, b, userID, v)
	return nil
}

func (h *Handler) canDeletePlace(ctx context.Context, userID int64, place domain.Place) bool {
	if place.CreatedBy != userID || place.Rating.Count > 1 {
		return false
	}
	foreign, err := h.catalog.HasForeignPlaceContent(ctx, place.ID, userID)
	return err == nil && !foreign
}

func (h *Handler) savedPlaces(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	city, err := h.catalog.PreferredCity(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if h.mapURL != "" {
		if city.ID == 0 {
			v, err := h.citiesPage(ctx, lang, 0, true)
			if err != nil {
				h.fail(ctx, b, userID, lang, err)
				return
			}
			h.send(ctx, b, userID, v)
			return
		}
		h.send(ctx, b, userID, savedPanelView(lang, h.panelSavedCityURL(userID, lang, city.ID)))
		return
	}
	places, err := h.catalog.SavedPlaces(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	items, err := h.catalog.UserRatings(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "загружено сохранённое", "event", "saved_loaded", "user_id", userID, "result_count", len(places)+len(items))
	h.send(ctx, b, userID, savedSectionsView(lang, items, places))
}

func (h *Handler) openRandomPlace(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	t := tr(lang)
	if h.inlineCardStars(ctx, userID) {
		city, err := h.catalog.PreferredCity(ctx, userID)
		if err != nil {
			h.logger.WarnContext(ctx, "не удалось прочитать город для мэтча", ErrorAttrs(err, "event", "match_city_read_failed", "user_id", userID)...)
		}
		if panelURL := h.panelDiscoverURL(userID, lang, city); panelURL != "" {
			h.send(ctx, b, userID, view{
				text:   t.wRandomHdr,
				markup: inline([]models.InlineKeyboardButton{{Text: t.btnOpenPanel, WebApp: &models.WebAppInfo{URL: panelURL}, Style: btnStylePrimary}}),
			})
			return
		}
	}
	if h.random == nil {
		h.send(ctx, b, userID, view{text: t.helpText, markup: h.userMainMenu(ctx, userID, lang)})
		return
	}
	places, err := h.random.RandomRatedPlaces(ctx, userID, nil, 1)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	v := view{text: t.wRandomHdr}
	if len(places) == 0 {
		v.text = t.wRandomEmpty
	} else {
		v.widget = randomWidget(lang, places[0])
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) showProfile(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	prof, err := h.users.Profile(ctx, userID)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.logger.InfoContext(ctx, "загружен профиль автора", "event", "author_profile_loaded", "user_id", userID)
	v := profileView(lang, prof, h.users.IsAdmin(userID))
	v.photoBytes = h.profilePhoto
	h.send(ctx, b, userID, v)
}

func (h *Handler) syncChatMenuButton(ctx context.Context, b *bot.Bot, userID int64, _ domain.Lang) {
	if h.mapURL == "" || userID <= 0 || b == nil {
		return
	}
	h.menuButtonsMu.Lock()
	_, seen := h.menuButtons[userID]
	h.menuButtonsMu.Unlock()
	if seen {
		return
	}
	menuBtn := models.InputMenuButton(&models.MenuButtonDefault{Type: models.MenuButtonTypeDefault})
	if _, err := b.SetChatMenuButton(ctx, &bot.SetChatMenuButtonParams{ChatID: userID, MenuButton: menuBtn}); err != nil {
		h.logger.WarnContext(ctx, "не удалось обновить кнопку меню", ErrorAttrs(err, "event", "menu_button_failed", "user_id", userID)...)
		return
	}
	h.menuButtonsMu.Lock()
	h.menuButtons[userID] = ""
	h.menuButtonsMu.Unlock()
}

func (h *Handler) profileReplyMarkup(ctx context.Context, userID int64, lang domain.Lang) *models.ReplyKeyboardMarkup {
	prof, err := h.users.Profile(ctx, userID)
	if err != nil {
		return profileMenu(lang, false, h.users.IsAdmin(userID))
	}
	return profileMenu(lang, prof.PublicName, h.users.IsAdmin(userID))
}

func (h *Handler) flipPublicName(ctx context.Context, userID int64, lang domain.Lang) (string, bool, error) {
	enabled, err := h.users.TogglePublicName(ctx, userID)
	if err != nil {
		return "", false, err
	}
	toast := tr(lang).toastPubNameOff
	if enabled {
		toast = tr(lang).toastPubNameOn
	}
	h.logger.InfoContext(ctx, "изменён показ имени первооткрывателя", "event", "public_name_toggled", "user_id", userID, "enabled", enabled)
	return toast, enabled, nil
}

func (h *Handler) onPublicNameButton(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang) {
	toast, enabled, err := h.flipPublicName(ctx, userID, lang)
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	h.send(ctx, b, userID, view{text: toast, markup: profileMenu(lang, enabled, h.users.IsAdmin(userID))})
}

func (h *Handler) onTogglePublicName(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	toast, _, err := h.flipPublicName(ctx, userID, lang)
	if err != nil {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		h.fail(ctx, b, userID, lang, err)
		return
	}
	if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID, Text: toast}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на нажатие", ErrorAttrs(err, "event", "callback_answer_failed", "user_id", userID)...)
	}
	prof, err := h.users.Profile(ctx, userID)
	if err != nil {
		return
	}
	v := profileView(lang, prof, h.users.IsAdmin(userID))
	v.photoBytes = h.profilePhoto
	if m := q.Message.Message; m != nil {
		isPhoto := len(m.Photo) > 0 || (m.Text == "" && m.Caption != "")
		if isPhoto {
			if utf8.RuneCountInString(v.text) > maxCaptionRunes {
				h.send(ctx, b, userID, v)
				return
			}
			if _, eErr := b.EditMessageCaption(ctx, &bot.EditMessageCaptionParams{
				ChatID:    m.Chat.ID,
				MessageID: m.ID,
				Caption:   v.text,
				ParseMode: models.ParseModeHTML,
			}); eErr != nil && !messageNotModified(eErr) {
				h.logger.WarnContext(ctx, "не удалось обновить профиль", ErrorAttrs(eErr, "event", "edit_profile_failed", "user_id", userID)...)
			}
			return
		}
		if _, eErr := b.EditMessageText(ctx, &bot.EditMessageTextParams{
			ChatID:    m.Chat.ID,
			MessageID: m.ID,
			Text:      v.text,
			ParseMode: models.ParseModeHTML,
		}); eErr != nil && !messageNotModified(eErr) {
			h.logger.WarnContext(ctx, "не удалось обновить профиль", ErrorAttrs(eErr, "event", "edit_profile_failed", "user_id", userID)...)
		}
		return
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) onToggleSaved(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang) {
	userID := q.From.ID
	placeID, err := strconv.ParseInt(strings.TrimPrefix(q.Data, "sv:"), 10, 64)
	if err != nil || placeID <= 0 {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		return
	}
	place, dishes, err := h.catalog.Place(ctx, placeID)
	if err != nil {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		h.fail(ctx, b, userID, lang, err)
		return
	}
	saved, err := h.catalog.ToggleSavedPlace(ctx, userID, place.ID)
	if err != nil {
		_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
		h.fail(ctx, b, userID, lang, err)
		return
	}
	toast := tr(lang).toastPlaceUnsaved
	if saved {
		toast = tr(lang).toastPlaceSaved
	}
	if _, err := b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID, Text: toast}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на нажатие", ErrorAttrs(err, "event", "callback_answer_failed", "user_id", userID)...)
	}
	h.logger.InfoContext(ctx, "изменён статус закладки", "event", "place_saved_toggled", "user_id", userID, "place_id", place.ID, "saved", saved)
	if q.Message.Message != nil {
		myScore, _ := h.catalog.UserPlaceScore(ctx, userID, place.ID)
		v := placeView(lang, h.username, place, dishes, myScore, saved, h.users.IsAdmin(userID), h.inlineCardStars(ctx, userID), h.canDeletePlace(ctx, userID, place))
		if _, eErr := b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
			ChatID:      q.Message.Message.Chat.ID,
			MessageID:   q.Message.Message.ID,
			ReplyMarkup: v.markup,
		}); eErr != nil {
			h.logger.WarnContext(ctx, "не удалось обновить кнопки карточки", ErrorAttrs(eErr, "event", "edit_markup_failed", "user_id", userID)...)
		}
	}
}

func (h *Handler) showDish(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) {
	if err := h.showDishErr(ctx, b, userID, lang, id); err != nil {
		h.fail(ctx, b, userID, lang, err)
	}
}

func (h *Handler) showDishErr(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, id int64) error {
	dish, err := h.catalog.Dish(ctx, id)
	if err != nil {
		return err
	}
	myScore, _ := h.catalog.UserDishScore(ctx, userID, id)
	h.logger.InfoContext(ctx, "загружена карточка блюда", "event", "dish_card_loaded", "user_id", userID, "dish_id", id)
	h.recordEvent(ctx, userID, domain.EventCardOpened, "dish", false)
	inlineStars := h.inlineCardStars(ctx, userID)
	v := dishView(lang, h.username, dish, myScore, h.users.IsAdmin(userID), inlineStars)
	if inlineStars {
		usePanelCard(&v, lang, h.panelPlaceURL(userID, lang, dish.PlaceID, dish.ID))
	}
	h.send(ctx, b, userID, v)
	return nil
}

func (h *Handler) fail(ctx context.Context, b *bot.Bot, userID int64, lang domain.Lang, err error) {
	t := tr(lang)
	text := t.internalErrorText
	switch {
	case errors.Is(err, domain.ErrValidation):
		text = fmt.Sprintf(invalidText, html.EscapeString(validationReason(lang, err)))
	case errors.Is(err, domain.ErrUnsupportedCountry):
		h.logger.InfoContext(ctx, "страна не поддерживается", "event", "unsupported_country", "user_id", userID)
		text = t.unsupportedText
	case errors.Is(err, domain.ErrNotFound):
		text = t.notFoundText
	case errors.Is(err, domain.ErrRateLimit):
		h.logger.InfoContext(ctx, "превышен лимит оценок", "event", "rating_rate_limited", "user_id", userID)
		text = t.rateLimitText
	case errors.Is(err, domain.ErrContributionLimit):
		h.logger.InfoContext(ctx, "превышен лимит добавлений, правок и жалоб", "event", "contribution_rate_limited", "user_id", userID)
		text = t.contributionLimitText
	default:
		h.logger.ErrorContext(ctx, "ошибка обработки", "event", "catalog_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
	v := view{text: text}
	if h.dialog(ctx, userID).Step == domain.StepNone {
		v.markup = h.userMainMenu(ctx, userID, lang)
	}
	h.send(ctx, b, userID, v)
}

func (h *Handler) send(ctx context.Context, b *bot.Bot, chatID int64, v view) {
	if v.widget != nil && chatID > 0 && !h.widgetBreaker.isBlocked() {
		useWidget, probe, err := h.users.PrepareWidget(ctx, chatID)
		if err != nil {
			h.logger.WarnContext(ctx, "не удалось проверить статус виджета", "event", "widget_state_failed", "user_id", chatID, "error_kind", ErrorKind(err))
		} else if useWidget {
			if allowed, isBreakerProbe := h.widgetBreaker.acquireSend(); allowed {
				htmlDoc, width, height, chatData := v.widget.params(probe)
				replyMarkup := v.markup
				if !probe && v.widgetMarkup != nil {
					replyMarkup = v.widgetMarkup
				}
				caption := v.text
				if v.widget.list != nil {
					caption = v.widget.list.caption(caption)
				}
				wParams := &bot.SendWidgetParams{
					ChatID:       chatID,
					HTML:         htmlDoc,
					Width:        width,
					Height:       height,
					ChatData:     chatData,
					Caption:      widgetCaption(caption),
					ParseMode:    models.ParseModeHTML,
					AllowQueries: true,
					ReplyMarkup:  replyMarkup,
				}
				if _, err := b.SendWidget(ctx, wParams); err == nil {
					h.widgetBreaker.record(isBreakerProbe, false)
					if probe {
						if err := h.users.RecordWidgetProbe(ctx, chatID); err != nil {
							h.logger.WarnContext(ctx, "не удалось записать отправку пробы виджета", "event", "widget_state_failed", "user_id", chatID, "error_kind", ErrorKind(err))
						}
					}
					h.logger.InfoContext(ctx, "виджет отправлен", "event", "widget_sent", "user_id", chatID)
					h.recordEvent(ctx, chatID, domain.EventWidgetSent, "", false)
					return
				} else {
					serverDisabled := isWidgetServerDisabled(err)
					openedNow := h.widgetBreaker.record(isBreakerProbe, serverDisabled)
					h.recordEvent(ctx, chatID, domain.EventWidgetFallback, ErrorKind(err), false)
					switch {
					case serverDisabled:
						if openedNow {
							h.logger.WarnContext(ctx, "глобальная пауза виджетов", ErrorAttrs(err, "event", "widget_breaker_opened", "user_id", chatID)...)
						}
					default:
						h.logger.WarnContext(ctx, "не удалось отправить виджет", ErrorAttrs(err, "event", "widget_fallback", "user_id", chatID)...)
						if isWidgetExplicitlyUnsupported(err) {
							h.markWidgetUnsupported(ctx, chatID)
						}
					}
				}
			}
		} else {
			h.logger.InfoContext(ctx, "возврат виджета к тексту", "event", "widget_fallback", "user_id", chatID, "reason", "unsupported")
			h.recordEvent(ctx, chatID, domain.EventWidgetFallback, "unsupported", false)
		}
	}
	if h.sendPhotoView(ctx, b, chatID, v) {
		return
	}
	h.sendText(ctx, b, chatID, v)
}

func (h *Handler) sendPhotoView(ctx context.Context, b *bot.Bot, chatID int64, v view) bool {
	if utf8.RuneCountInString(v.text) > maxCaptionRunes {
		return false
	}
	if v.photo != "" {
		if _, err := h.sendPhotoWithInput(ctx, b, chatID, func() models.InputFile {
			return &models.InputFileString{Data: v.photo}
		}, v); err == nil {
			return true
		} else {
			h.logger.WarnContext(ctx, "не удалось отправить карточку с фото", ErrorAttrs(err, "event", "photo_card_fallback", "user_id", chatID)...)
		}
		return false
	}
	if len(v.photoBytes) == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, profilePhotoTimeout)
	defer cancel()
	if cachedID := h.cachedProfilePhotoID(); cachedID != "" {
		if _, err := h.sendPhotoWithInput(ctx, b, chatID, func() models.InputFile {
			return &models.InputFileString{Data: cachedID}
		}, v); err == nil {
			return true
		} else {
			if ctx.Err() != nil {
				return false
			}
			h.logger.WarnContext(ctx, "не удалось отправить кэшированное фото профиля", ErrorAttrs(err, "event", "profile_photo_cache_miss", "user_id", chatID)...)
			h.clearProfilePhotoID(cachedID)
		}
	}
	msg, err := h.sendPhotoWithInput(ctx, b, chatID, func() models.InputFile {
		return &models.InputFileUpload{Filename: "logo.jpg", Data: bytes.NewReader(v.photoBytes)}
	}, v)
	if err != nil {
		h.logger.WarnContext(ctx, "не удалось отправить фото профиля", ErrorAttrs(err, "event", "profile_photo_fallback", "user_id", chatID)...)
		return false
	}
	if msg != nil && len(msg.Photo) > 0 {
		h.cacheProfilePhotoID(msg.Photo[len(msg.Photo)-1].FileID)
	}
	return true
}

func (h *Handler) sendPhotoWithInput(ctx context.Context, b *bot.Bot, chatID int64, makePhoto func() models.InputFile, v view) (*models.Message, error) {
	pParams := &bot.SendPhotoParams{
		ChatID:    chatID,
		Photo:     makePhoto(),
		Caption:   v.text,
		ParseMode: models.ParseModeHTML,
	}
	if v.markup != nil {
		pParams.ReplyMarkup = v.markup
	}
	msg, err := b.SendPhoto(ctx, pParams)
	if err == nil {
		return msg, nil
	}
	if strings.Contains(v.text, "<tg-time") {
		pParams.Photo = makePhoto()
		pParams.Caption = stripTgTime(v.text)
		if retryMsg, retryErr := b.SendPhoto(ctx, pParams); retryErr == nil {
			return retryMsg, nil
		} else {
			err = retryErr
		}
	}
	return nil, err
}

func (h *Handler) cachedProfilePhotoID() string {
	h.profilePhotoMu.RLock()
	defer h.profilePhotoMu.RUnlock()
	return h.profilePhotoFileID
}

func (h *Handler) cacheProfilePhotoID(fileID string) {
	if fileID == "" {
		return
	}
	h.profilePhotoMu.Lock()
	h.profilePhotoFileID = fileID
	h.profilePhotoMu.Unlock()
}

func (h *Handler) clearProfilePhotoID(fileID string) {
	h.profilePhotoMu.Lock()
	if h.profilePhotoFileID == fileID {
		h.profilePhotoFileID = ""
	}
	h.profilePhotoMu.Unlock()
}

func (h *Handler) sendText(ctx context.Context, b *bot.Bot, chatID int64, v view) bool {
	params := &bot.SendMessageParams{
		ChatID:             chatID,
		Text:               v.text,
		MessageEffectID:    v.effectID,
		ParseMode:          models.ParseModeHTML,
		LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
	}
	if v.markup != nil {
		params.ReplyMarkup = v.markup
	}
	_, err := b.SendMessage(ctx, params)
	if params.MessageEffectID != "" && errors.Is(err, bot.ErrorBadRequest) {
		params.MessageEffectID = ""
		_, err = b.SendMessage(ctx, params)
	}
	if err != nil {
		if strings.Contains(v.text, "<tg-time") {
			params.Text = stripTgTime(v.text)
			if _, retryErr := b.SendMessage(ctx, params); retryErr == nil {
				return true
			} else {
				err = retryErr
			}
		}
		h.logger.ErrorContext(ctx, "не удалось отправить сообщение", ErrorAttrs(err, "event", "send_failed", "user_id", chatID)...)
		return false
	}
	return true
}

func stripTgTime(s string) string {
	return tgTimeTagPattern.ReplaceAllString(s, "$1")
}

func (h *Handler) dialog(ctx context.Context, userID int64) domain.Dialog {
	d, err := h.users.Dialog(ctx, userID)
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось загрузить шаг диалога", "event", "dialog_load_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
	return d
}

func (h *Handler) setDialog(ctx context.Context, userID int64, d domain.Dialog) {
	if err := h.users.SaveDialog(ctx, userID, d); err != nil {
		h.logger.ErrorContext(ctx, "не удалось сохранить шаг диалога", "event", "dialog_save_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) reset(ctx context.Context, userID int64) {
	if err := h.users.ResetDialog(ctx, userID); err != nil {
		h.logger.ErrorContext(ctx, "не удалось сбросить шаг диалога", "event", "dialog_reset_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) rememberPlacePhoto(userID int64, p pendingPlacePhoto) {
	h.placePhotosMu.Lock()
	defer h.placePhotosMu.Unlock()
	h.placePhotos[userID] = p
}

func (h *Handler) lastPlaceForPhoto(userID int64) int64 {
	h.placePhotosMu.Lock()
	defer h.placePhotosMu.Unlock()
	return h.placePhotos[userID].placeID
}

func (h *Handler) takePlacePhoto(userID, placeID int64) pendingPlacePhoto {
	h.placePhotosMu.Lock()
	defer h.placePhotosMu.Unlock()
	p := h.placePhotos[userID]
	delete(h.placePhotos, userID)
	if p.placeID != placeID {
		return pendingPlacePhoto{}
	}
	return p
}

func (h *Handler) forgetPlacePhoto(userID int64) {
	h.placePhotosMu.Lock()
	defer h.placePhotosMu.Unlock()
	delete(h.placePhotos, userID)
}

func (h *Handler) flushPlacePhoto(ctx context.Context, userID, placeID int64) {
	p := h.takePlacePhoto(userID, placeID)
	if p.fileID == "" {
		return
	}
	if _, err := h.catalog.SavePlaceReview(ctx, userID, placeID, p.text, p.fileID, false); err != nil {
		h.logger.WarnContext(ctx, "не удалось прикрепить фото к заведению", ErrorAttrs(err, "event", "place_photo_failed", "user_id", userID)...)
	}
}
