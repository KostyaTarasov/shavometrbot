package telegram

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const inlineCacheSeconds = 15

func (h *Handler) onInlineQuery(ctx context.Context, b *bot.Bot, q *models.InlineQuery) {
	if q.ID == "" {
		return
	}
	lang := domain.LangRU
	var userID int64
	if q.From != nil {
		userID = q.From.ID
		lang = h.users.ResolveLang(ctx, userID, q.From.LanguageCode)
	}
	var loc *domain.Point
	if q.Location != nil {
		loc = &domain.Point{Lat: q.Location.Latitude, Lon: q.Location.Longitude}
	}
	places, dishes, err := h.catalog.InlineSearch(ctx, userID, q.Query, loc)
	if err != nil {
		h.logger.ErrorContext(ctx, "не удалось выполнить инлайн-поиск", "event", "inline_search_failed", "user_id", userID, "error_kind", ErrorKind(err))
		return
	}
	results := inlineResults(lang, h.username, places, dishes)
	if _, err := b.AnswerInlineQuery(ctx, &bot.AnswerInlineQueryParams{
		InlineQueryID: q.ID,
		Results:       results,
		CacheTime:     inlineCacheSeconds,
		IsPersonal:    true,
	}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на инлайн-запрос", ErrorAttrs(err, "event", "inline_answer_failed", "user_id", userID)...)
	}
}

func inlineResults(lang domain.Lang, botUsername string, places []domain.Place, dishes []domain.Dish) []models.InlineQueryResult {
	if botUsername == "" {
		botUsername = defaultBotUsername
	}
	results := make([]models.InlineQueryResult, 0, max(1, len(places)+len(dishes)))
	for _, p := range places {
		results = append(results, inlinePlaceResult(lang, botUsername, p))
	}
	for _, d := range dishes {
		results = append(results, inlineDishResult(lang, botUsername, d))
	}
	if len(results) == 0 {
		results = append(results, inlineEmptyResult(lang, botUsername))
	}
	return results
}

func inlinePlaceResult(lang domain.Lang, botUsername string, p domain.Place) *models.InlineQueryResultArticle {
	t := tr(lang)
	displayName := p.DisplayName(lang)
	title := displayName
	if p.Rating.Count > 0 {
		title = fmt.Sprintf(inlineTitleRatedFmt, displayName, p.Rating.Score)
	}
	where := p.CityName
	if p.Address != "" {
		where += inlineAddrSep + p.Address
	}
	descParts := []string{where}
	if p.Distance > 0 {
		descParts = append(descParts, distance(lang, p.Distance))
	}
	if p.Rating.Count > 0 {
		descParts = append(descParts, ratingBadge(lang, p.Rating))
	} else {
		descParts = append(descParts, t.noRatings)
	}
	if p.NeedsShawarmaConfirmation() {
		descParts = append(descParts, t.osmShawarmaUncertain)
	}
	lines := []string{
		fmt.Sprintf(placeCardTitle, html.EscapeString(displayName)),
		fmt.Sprintf(placeCardWhere, html.EscapeString(where)),
		ratingText(lang, p.Rating, p.LastRatedAt),
	}
	if status := osmPlaceStatus(lang, p); status != "" {
		lines = append(lines, status)
	}
	if p.OSMID > 0 {
		lines = append(lines, osmAttribution)
	}
	deepURL := fmt.Sprintf(deepLinkFormat, botUsername, string(domain.DeepLinkPlace), p.ID)
	row := []models.InlineKeyboardButton{
		{Text: t.btnOpenInBot, URL: deepURL},
		{Text: t.btnGoogleReviews, URL: googleMapsURLForPlace(p)},
	}
	return &models.InlineQueryResultArticle{
		ID:          inlinePlaceIDPrefix + strconv.FormatInt(p.ID, 10),
		Title:       title,
		Description: strings.Join(descParts, listSubSep),
		InputMessageContent: &models.InputTextMessageContent{
			MessageText:        strings.Join(lines, "\n"),
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		},
		ReplyMarkup: inline(row),
	}
}

func inlineDishResult(lang domain.Lang, botUsername string, d domain.Dish) *models.InlineQueryResultArticle {
	t := tr(lang)
	baseTitle := d.Name
	if d.Price != nil {
		baseTitle += dishPriceSep + d.Price.String()
	}
	title := btnDishPrefix + baseTitle
	if d.Rating.Count > 0 {
		title = fmt.Sprintf(inlineTitleRatedFmt, title, d.Rating.Score)
	}
	placeName := d.DisplayPlaceName(lang)
	descParts := []string{placeName, d.CityName}
	if d.Rating.Count > 0 {
		descParts = append(descParts, ratingBadge(lang, d.Rating))
	} else {
		descParts = append(descParts, t.noRatings)
	}
	placeWhere := placeName
	if d.CityName != "" {
		placeWhere += inlineAddrSep + d.CityName
	}
	lines := []string{
		fmt.Sprintf(dishCardTitle, html.EscapeString(baseTitle)),
		fmt.Sprintf(dishCardPlace, html.EscapeString(placeWhere)),
		ratingText(lang, d.Rating, d.LastRatedAt),
	}
	deepURL := fmt.Sprintf(deepLinkFormat, botUsername, string(domain.DeepLinkDish), d.ID)
	return &models.InlineQueryResultArticle{
		ID:          inlineDishIDPrefix + strconv.FormatInt(d.ID, 10),
		Title:       title,
		Description: strings.Join(descParts, listSubSep),
		InputMessageContent: &models.InputTextMessageContent{
			MessageText:        strings.Join(lines, "\n"),
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		},
		ReplyMarkup: inline([]models.InlineKeyboardButton{{Text: t.btnOpenInBot, URL: deepURL}}),
	}
}

func inlineEmptyResult(lang domain.Lang, botUsername string) *models.InlineQueryResultArticle {
	t := tr(lang)
	startURL := fmt.Sprintf(inlineStartLinkFmt, botUsername, inlineStartSource)
	return &models.InlineQueryResultArticle{
		ID:          inlineEmptyResultID,
		Title:       t.inlineEmptyTitle,
		Description: t.inlineEmptyDesc,
		InputMessageContent: &models.InputTextMessageContent{
			MessageText:        t.inlineEmptyMsg,
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: &models.LinkPreviewOptions{IsDisabled: bot.True()},
		},
		ReplyMarkup: inline([]models.InlineKeyboardButton{{Text: t.btnOpenInBot, URL: startURL}}),
	}
}

func (h *Handler) onChosenInlineResult(ctx context.Context, r *models.ChosenInlineResult) {
	if r == nil {
		return
	}
	kind := inlineEmptyResultID
	switch {
	case strings.HasPrefix(r.ResultID, inlinePlaceIDPrefix):
		kind = "place"
	case strings.HasPrefix(r.ResultID, inlineDishIDPrefix):
		kind = "dish"
	}
	h.logger.InfoContext(ctx, "выбран инлайн-результат", "event", "inline_chosen", "kind", kind)
	h.recordEvent(ctx, 0, domain.EventInlineChosen, kind, false)
}
