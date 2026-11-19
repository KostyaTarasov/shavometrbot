package telegram

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

//go:embed widget.html
var widgetHTML string

//go:embed random_widget.html
var randomWidgetHTML string

const (
	widgetWidth        = 360
	widgetHeight       = 0
	maxWidgetDataBytes = 1024
	maxCaptionRunes    = 1024
	maxTitleBytes      = 180
	maxSubBytes        = 240
	maxErrBytes        = 160
)

type widgetSpec struct {
	kind    string
	id      int64
	title   string
	sub     string
	avg     int
	count   int
	myScore int
	errText string
	lang    domain.Lang
	list    *listWidgetSpec
}

func (w *widgetSpec) params(probe bool) (string, int, int, string) {
	if w.list != nil {
		return listWidgetHTML, listWidgetWidth, listWidgetHeight, buildListChatData(*w.list, probe)
	}
	if w.kind == "r" {
		return randomWidgetHTML, widgetWidth, widgetHeight, buildChatData(*w, probe)
	}
	return widgetHTML, widgetWidth, widgetHeight, buildChatData(*w, probe)
}

type widgetData struct {
	Kind    string    `json:"k"`
	ID      int64     `json:"i"`
	Title   string    `json:"t"`
	Sub     string    `json:"s,omitempty"`
	Avg     int       `json:"a,omitempty"`
	Count   int       `json:"c,omitempty"`
	MyScore int       `json:"m,omitempty"`
	Probe   int       `json:"p,omitempty"`
	Err     string    `json:"e,omitempty"`
	Labels  [9]string `json:"l"`
}

func placeWidget(lang domain.Lang, p domain.Place, myScore domain.Score) *widgetSpec {
	where := p.CityName
	if p.Address != "" {
		where += ", " + p.Address
	}
	return &widgetSpec{
		kind:    "p",
		id:      p.ID,
		title:   p.DisplayName(lang),
		sub:     where,
		avg:     int(p.Rating.Score),
		count:   p.Rating.Count,
		myScore: int(myScore),
		lang:    lang,
	}
}

func dishWidget(lang domain.Lang, d domain.Dish, myScore domain.Score) *widgetSpec {
	title := d.Name
	if d.Price != nil {
		title += " — " + d.Price.String()
	}
	return &widgetSpec{
		kind:    "d",
		id:      d.ID,
		title:   title,
		sub:     d.DisplayPlaceName(lang),
		avg:     int(d.Rating.Score),
		count:   d.Rating.Count,
		myScore: int(myScore),
		lang:    lang,
	}
}

func randomWidget(lang domain.Lang, p domain.Place) *widgetSpec {
	where := p.CityName
	if p.Address != "" {
		where += ", " + p.Address
	}
	return &widgetSpec{
		kind:  "r",
		id:    p.ID,
		title: p.DisplayName(lang),
		sub:   where,
		avg:   int(p.Rating.Score),
		count: p.Rating.Count,
		lang:  lang,
	}
}

func rateWidget(lang domain.Lang, name, kind string, id int64, myScore domain.Score) *widgetSpec {
	return &widgetSpec{
		kind:    kind,
		id:      id,
		title:   name,
		myScore: int(myScore),
		lang:    lang,
	}
}

func buildChatData(spec widgetSpec, probe bool) string {
	t := tr(spec.lang)
	p := 0
	if probe {
		p = 1
	}
	labels := [9]string{
		t.wPresetMeh,
		t.wPresetOkay,
		t.wPresetGreat,
		t.wBtnRate,
		t.wBtnChange,
		t.wSaving,
		t.wSavedPrefix,
		t.wDragHint,
		t.internalErrorText,
	}
	if spec.kind == "r" {
		labels = [9]string{t.wRandomHdr, t.wRandomNextLike, t.wRandomNextSkip, t.wRandomEmpty}
	}
	payload := widgetData{
		Kind:    spec.kind,
		ID:      spec.id,
		Title:   truncateUTF8Bytes(spec.title, maxTitleBytes),
		Sub:     truncateUTF8Bytes(spec.sub, maxSubBytes),
		Avg:     spec.avg,
		Count:   spec.count,
		MyScore: spec.myScore,
		Probe:   p,
		Err:     truncateUTF8Bytes(spec.errText, maxErrBytes),
		Labels:  labels,
	}
	for {
		raw, err := json.Marshal(payload)
		if err != nil {
			return "{}"
		}
		overflow := len(raw) - maxWidgetDataBytes
		if overflow <= 0 {
			return string(raw)
		}
		switch {
		case payload.Sub != "":
			payload.Sub = truncateUTF8Bytes(payload.Sub, len(payload.Sub)-overflow)
		case payload.Title != "":
			payload.Title = truncateUTF8Bytes(payload.Title, len(payload.Title)-overflow)
		case payload.Err != "":
			payload.Err = truncateUTF8Bytes(payload.Err, len(payload.Err)-overflow)
		default:
			return "{}"
		}
	}
}

func truncateUTF8Bytes(s string, maxBytes int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxBytes {
		return s
	}
	const ellipsis = "…"
	limit := maxBytes - len(ellipsis)
	if limit <= 0 {
		return ""
	}
	for len(s) > limit {
		_, size := utf8.DecodeLastRuneInString(s)
		if size <= 0 {
			break
		}
		s = s[:len(s)-size]
	}
	return strings.TrimSpace(s) + ellipsis
}

func parseWidgetQuery(data string) (string, int64, domain.Score, bool) {
	parts := strings.Split(strings.TrimSpace(data), ":")
	var kind, idStr, scoreStr string
	switch len(parts) {
	case 3:
		if parts[0] != "r" {
			return "", 0, 0, false
		}
		kind, idStr, scoreStr = "p", parts[1], parts[2]
	case 4:
		if parts[0] != "r" || (parts[1] != "p" && parts[1] != "d") {
			return "", 0, 0, false
		}
		kind, idStr, scoreStr = parts[1], parts[2], parts[3]
	default:
		return "", 0, 0, false
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return "", 0, 0, false
	}
	sc, err := strconv.Atoi(scoreStr)
	if err != nil {
		return "", 0, 0, false
	}
	score := domain.Score(sc)
	if score < domain.MinScore || score > domain.MaxScore {
		return "", 0, 0, false
	}
	return kind, id, score, true
}

func parseRandomWidgetQuery(data string) (int64, bool) {
	parts := strings.Split(strings.TrimSpace(data), ":")
	if len(parts) != 2 || parts[0] != "rnd" {
		return 0, false
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	return id, err == nil && id > 0
}

func (h *Handler) onWidgetQuery(ctx context.Context, b *bot.Bot, q *models.WidgetQuery) {
	userID := q.From.ID
	if userID <= 0 {
		if q.ID != "" {
			h.answerWidget(ctx, b, q.ID, "")
		}
		return
	}
	if q.Chat != nil && (q.Chat.Type != models.ChatTypePrivate || q.Chat.ID != userID) {
		h.answerWidget(ctx, b, q.ID, "")
		return
	}
	if q.Data == "seen" {
		h.answerWidget(ctx, b, q.ID, "")
		h.markWidgetSupported(ctx, userID)
		h.logger.InfoContext(ctx, "поддержка виджетов подтверждена", "event", "widget_seen", "user_id", userID)
		h.recordEvent(ctx, userID, domain.EventWidgetSeen, "", false)
		return
	}
	h.markWidgetSupported(ctx, userID)
	lang, _, ok := h.register(ctx, &q.From, "")
	if !ok {
		h.answerWidget(ctx, b, q.ID, "")
		return
	}
	if lq, ok := parseListWidgetQuery(q.Data); ok {
		h.onListWidgetPage(ctx, b, q, lang, lq)
		return
	}
	if openKind, openID, ok := parseOpenWidgetQuery(q.Data); ok {
		h.onListWidgetOpen(ctx, b, q, userID, lang, openKind, openID)
		return
	}
	if excludeID, ok := parseRandomWidgetQuery(q.Data); ok {
		h.onRandomWidgetQuery(ctx, b, q, userID, lang, excludeID)
		return
	}
	kind, id, score, ok := parseWidgetQuery(q.Data)
	if !ok {
		h.answerWidget(ctx, b, q.ID, "")
		return
	}
	isPlace := kind == "p"
	var name string
	if isPlace {
		p, _, err := h.catalog.Place(ctx, id)
		if err != nil {
			h.answerWidget(ctx, b, q.ID, buildChatData(widgetSpec{kind: kind, id: id, errText: h.widgetErrorText(lang, err), lang: lang}, false))
			return
		}
		id, name = p.ID, p.DisplayName(lang)
	} else {
		d, err := h.catalog.Dish(ctx, id)
		if err != nil {
			h.answerWidget(ctx, b, q.ID, buildChatData(widgetSpec{kind: kind, id: id, errText: h.widgetErrorText(lang, err), lang: lang}, false))
			return
		}
		name = d.Name
	}
	beforeBadges, badgesOK := h.userBadges(ctx, userID)
	rate := h.catalog.RateDish
	target := "dish"
	if isPlace {
		rate = h.catalog.RatePlace
		target = "place"
	}
	if err := rate(ctx, userID, id, score); err != nil {
		h.answerWidget(ctx, b, q.ID, buildChatData(widgetSpec{kind: kind, id: id, title: name, errText: h.widgetErrorText(lang, err), lang: lang}, false))
		return
	}
	var spec *widgetSpec
	if isPlace {
		if p, _, err := h.catalog.Place(ctx, id); err == nil {
			id = p.ID
			spec = placeWidget(lang, p, score)
		}
	} else {
		if d, err := h.catalog.Dish(ctx, id); err == nil {
			spec = dishWidget(lang, d, score)
		}
	}
	if spec == nil {
		spec = &widgetSpec{kind: kind, id: id, title: name, myScore: int(score), lang: lang}
	}
	updatedData := buildChatData(*spec, false)
	h.answerWidget(ctx, b, q.ID, updatedData)
	if q.Chat != nil && q.MessageID > 0 {
		if _, err := b.EditMessageWidgetData(ctx, &bot.EditMessageWidgetDataParams{
			ChatID:    q.Chat.ID,
			MessageID: q.MessageID,
			ChatData:  &updatedData,
		}); err != nil && !messageNotModified(err) {
			h.logger.WarnContext(ctx, "не удалось обновить состояние виджета", ErrorAttrs(err, "event", "widget_edit_failed", "user_id", userID)...)
		}
		updatedView := rateView(lang, name, kind, id, score)
		if _, err := b.EditMessageCaption(ctx, &bot.EditMessageCaptionParams{
			ChatID:    q.Chat.ID,
			MessageID: q.MessageID,
			Caption:   widgetCaption(updatedView.text),
			ParseMode: models.ParseModeHTML,
		}); err != nil && !messageNotModified(err) {
			h.logger.WarnContext(ctx, "не удалось обновить подпись виджета", ErrorAttrs(err, "event", "widget_caption_edit_failed", "user_id", userID)...)
		}
		if _, err := b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
			ChatID:      q.Chat.ID,
			MessageID:   q.MessageID,
			ReplyMarkup: updatedView.widgetMarkup,
		}); err != nil && !messageNotModified(err) {
			h.logger.WarnContext(ctx, "не удалось обновить кнопки виджета", ErrorAttrs(err, "event", "widget_markup_edit_failed", "user_id", userID)...)
		}
	}
	h.logger.InfoContext(ctx, "сохранена оценка", "event", "rating_saved", "user_id", userID, "target", target, "target_id", id, "source", "widget")
	h.recordEvent(ctx, userID, domain.EventRatingSaved, "widget", false)
	h.reset(ctx, userID)
	h.send(ctx, b, userID, rateSavedView(lang, isPlace, id, score))
	h.notifyNewBadges(ctx, b, userID, lang, beforeBadges, badgesOK)
}

func (h *Handler) onRandomWidgetQuery(ctx context.Context, b *bot.Bot, q *models.WidgetQuery, userID int64, lang domain.Lang, excludeID int64) {
	if h.random == nil {
		h.answerWidget(ctx, b, q.ID, "")
		return
	}
	places, err := h.random.RandomRatedPlaces(ctx, userID, []int64{excludeID}, 1)
	if err != nil {
		h.answerWidget(ctx, b, q.ID, buildChatData(widgetSpec{kind: "r", errText: h.widgetErrorText(lang, err), lang: lang}, false))
		return
	}
	if len(places) == 0 {
		h.answerWidget(ctx, b, q.ID, buildChatData(widgetSpec{kind: "r", errText: tr(lang).wRandomEmpty, lang: lang}, false))
		return
	}
	h.answerWidget(ctx, b, q.ID, buildChatData(*randomWidget(lang, places[0]), false))
}

func (h *Handler) widgetErrorText(lang domain.Lang, err error) string {
	t := tr(lang)
	switch {
	case errors.Is(err, domain.ErrRateLimit):
		return t.rateLimitText
	case errors.Is(err, domain.ErrNotFound):
		return t.notFoundText
	case errors.Is(err, domain.ErrValidation):
		return validationReason(lang, err)
	default:
		return t.internalErrorText
	}
}

func (h *Handler) answerWidget(ctx context.Context, b *bot.Bot, queryID, data string) {
	if _, err := b.AnswerWidgetQuery(ctx, &bot.AnswerWidgetQueryParams{
		WidgetQueryID: queryID,
		Data:          data,
	}); err != nil {
		h.logger.WarnContext(ctx, "не удалось ответить на запрос виджета", ErrorAttrs(err, "event", "widget_answer_failed")...)
	}
}

func (h *Handler) markWidgetSupported(ctx context.Context, userID int64) {
	if err := h.users.MarkWidgetSupported(ctx, userID); err != nil {
		h.logger.WarnContext(ctx, "не удалось сохранить статус виджета", "event", "widget_state_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) markWidgetUnsupported(ctx context.Context, userID int64) {
	if err := h.users.MarkWidgetUnsupported(ctx, userID); err != nil {
		h.logger.WarnContext(ctx, "не удалось сохранить статус виджета", "event", "widget_state_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}

func (h *Handler) resetWidgetProbe(ctx context.Context, userID int64) {
	if err := h.users.ResetWidgetProbe(ctx, userID); err != nil {
		h.logger.WarnContext(ctx, "не удалось сбросить проверку виджета", "event", "widget_state_failed", "user_id", userID, "error_kind", ErrorKind(err))
	}
}
