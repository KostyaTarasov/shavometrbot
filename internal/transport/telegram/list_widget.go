package telegram

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

//go:embed list_widget.html
var listWidgetHTML string

var errNearbyExpired = errors.New("поиск рядом устарел")

const (
	listWidgetWidth   = 360
	listWidgetHeight  = 0
	maxListTitleBytes = 90
	maxListPage       = 10000
)

type listWidgetSpec struct {
	mode       string
	ref        string
	title      string
	shortTitle string
	total      int
	items      []listWidgetRow
	lang       domain.Lang
}

type listWidgetRow struct {
	ID             int64  `json:"i"`
	Name           string `json:"n"`
	Sub            string `json:"s,omitempty"`
	Avg            int    `json:"a,omitempty"`
	Count          int    `json:"c,omitempty"`
	osmMenuUnknown bool
}

const (
	sortSecondary     = 1
	sortConfirmedOnly = 2
)

type listWidgetData struct {
	Mode       string          `json:"m"`
	Ref        string          `json:"r"`
	Title      string          `json:"t,omitempty"`
	ShortTitle string          `json:"s,omitempty"`
	Tab        string          `json:"b"`
	Sort       int             `json:"o"`
	Page       int             `json:"g"`
	Total      int             `json:"n"`
	Probe      int             `json:"p,omitempty"`
	Err        string          `json:"e,omitempty"`
	UI         *[11]string     `json:"u,omitempty"`
	Items      []listWidgetRow `json:"x"`
}

type listQuery struct {
	mode string
	ref  string
	city int64
	tab  string
	sort int
	page int
}

func nearbyListWidget(lang domain.Lang, ref string, places []domain.Place, total int, extended bool) *widgetSpec {
	if len(places) == 0 {
		return nil
	}
	pagePlaces := places
	if len(pagePlaces) > catalog.ListPageSize {
		pagePlaces = pagePlaces[:catalog.ListPageSize]
	}
	if total < len(places) {
		total = len(places)
	}
	t := tr(lang)
	mode, title, shortTitle := "n", t.wNearbyHdr, t.wNearbyShortHdr
	if extended {
		mode, title, shortTitle = "nx", t.wNearbyExtHdr, t.wNearbyExtShortHdr
	}
	return &widgetSpec{
		list: &listWidgetSpec{
			mode:       mode,
			ref:        ref,
			title:      title,
			shortTitle: shortTitle,
			total:      total,
			items:      placeListRows(lang, pagePlaces, true),
			lang:       lang,
		},
	}
}

func cityListWidget(lang domain.Lang, c domain.City, places []domain.Place, total int) *widgetSpec {
	if len(places) == 0 {
		return nil
	}
	pagePlaces := places
	if len(pagePlaces) > catalog.ListPageSize {
		pagePlaces = pagePlaces[:catalog.ListPageSize]
	}
	if total < len(places) {
		total = len(places)
	}
	return &widgetSpec{
		list: &listWidgetSpec{
			mode:  "c",
			ref:   strconv.FormatInt(c.ID, 10),
			title: fmt.Sprintf(wCityHdrFmt, c.Name),
			total: total,
			items: placeListRows(lang, pagePlaces, false),
			lang:  lang,
		},
	}
}

func citiesListWidget(lang domain.Lang, cities []domain.CityStat, total int) *widgetSpec {
	if len(cities) > catalog.ListPageSize {
		cities = cities[:catalog.ListPageSize]
	}
	return &widgetSpec{
		list: &listWidgetSpec{
			mode:  "k",
			ref:   "0",
			title: tr(lang).wCitiesHdr,
			total: total,
			items: cityListRows(lang, cities),
			lang:  lang,
		},
	}
}

func cityListRows(lang domain.Lang, cities []domain.CityStat) []listWidgetRow {
	out := make([]listWidgetRow, 0, len(cities))
	for _, c := range cities {
		out = append(out, listWidgetRow{ID: c.ID, Name: c.Name, Sub: cityPlacesLabel(lang, c.Places)})
	}
	return out
}

func placeListRows(lang domain.Lang, places []domain.Place, withDistance bool) []listWidgetRow {
	out := make([]listWidgetRow, 0, len(places))
	for _, p := range places {
		name := p.DisplayName(lang)
		menuUnknown := p.NeedsShawarmaConfirmation()
		var parts []string
		if withDistance {
			parts = append(parts, distance(lang, p.Distance))
		}
		if menuUnknown {
			name = osmUncertainIcon + name
		}
		if p.Address != "" {
			parts = append(parts, p.Address)
		}
		out = append(out, listWidgetRow{
			ID:             p.ID,
			Name:           name,
			Sub:            strings.Join(parts, listSubSep),
			Avg:            int(p.Rating.Score),
			Count:          p.Rating.Count,
			osmMenuUnknown: menuUnknown,
		})
	}
	return out
}

func (s *listWidgetSpec) caption(text string) string {
	if s.mode == "k" {
		return text
	}
	if s.total > len(s.items) || slices.ContainsFunc(s.items, func(row listWidgetRow) bool {
		return row.osmMenuUnknown
	}) {
		text = osmUncertainIcon + tr(s.lang).osmShawarmaUncertain + "\n\n" + text
	}
	return text
}

func dishListRows(lang domain.Lang, dishes []domain.Dish, withDistance bool) []listWidgetRow {
	out := make([]listWidgetRow, 0, len(dishes))
	for _, d := range dishes {
		var parts []string
		if d.Price != nil {
			parts = append(parts, d.Price.String())
		}
		if withDistance {
			parts = append(parts, distance(lang, d.Distance))
		}
		if d.PlaceName != "" {
			parts = append(parts, d.DisplayPlaceName(lang))
		}
		out = append(out, listWidgetRow{
			ID:    d.ID,
			Name:  d.Name,
			Sub:   strings.Join(parts, listSubSep),
			Avg:   int(d.Rating.Score),
			Count: d.Rating.Count,
		})
	}
	return out
}

func listSortLabels(t texts, mode string) [2]string {
	if mode == "c" {
		return [2]string{t.wSortRating, t.wSortReviews}
	}
	return [2]string{t.wSortNear, t.wSortRating}
}

func buildListChatData(spec listWidgetSpec, probe bool) string {
	t := tr(spec.lang)
	sorts := listSortLabels(t, spec.mode)
	ui := [11]string{
		t.wTabPlaces,
		t.wTabDishes,
		sorts[0],
		sorts[1],
		t.wListEmpty,
		t.wLoading,
		t.wOpening,
		t.fewRatings,
		t.wWaitHint,
		t.internalErrorText,
		t.wOnlyConfirmed,
	}
	p := 0
	if probe {
		p = 1
	}
	return marshalListWidgetData(listWidgetData{
		Mode:       spec.mode,
		Ref:        spec.ref,
		Title:      spec.title,
		ShortTitle: spec.shortTitle,
		Tab:        "p",
		Sort:       0,
		Page:       0,
		Total:      spec.total,
		Probe:      p,
		UI:         &ui,
		Items:      spec.items,
	})
}

func buildListErrorData(errText string) string {
	raw, err := json.Marshal(struct {
		Err string `json:"e"`
	}{Err: truncateUTF8Bytes(errText, maxErrBytes)})
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func marshalListWidgetData(d listWidgetData) string {
	d.Title = truncateUTF8Bytes(d.Title, maxListTitleBytes)
	d.ShortTitle = truncateUTF8Bytes(d.ShortTitle, maxListTitleBytes)
	d.Err = truncateUTF8Bytes(d.Err, maxErrBytes)
	nameLim, subLim := 96, 54
	if d.UI != nil {
		nameLim, subLim = 66, 39
	}
	for nameLim >= 12 {
		items := make([]listWidgetRow, len(d.Items))
		for i, it := range d.Items {
			it.Name = truncateUTF8Bytes(it.Name, nameLim)
			it.Sub = truncateUTF8Bytes(it.Sub, subLim)
			items[i] = it
		}
		cand := d
		cand.Items = items
		raw, err := json.Marshal(cand)
		if err != nil {
			return "{}"
		}
		if len(raw) <= maxWidgetDataBytes {
			return string(raw)
		}
		nameLim -= 9
		if subLim >= 9 {
			subLim -= 9
		} else {
			subLim = 0
		}
	}
	cand := d
	cand.Items = []listWidgetRow{}
	raw, err := json.Marshal(cand)
	if err != nil || len(raw) > maxWidgetDataBytes {
		return "{}"
	}
	return string(raw)
}

func parseListWidgetQuery(data string) (listQuery, bool) {
	data = strings.TrimSpace(data)
	if len(data) == 0 || len(data) > 64 {
		return listQuery{}, false
	}
	parts := strings.Split(data, ":")
	if len(parts) < 6 || parts[0] != "l" {
		return listQuery{}, false
	}
	switch parts[1] {
	case "k":
		if len(parts) != 6 || parts[2] != "0" || parts[3] != "p" || parts[4] != "0" {
			return listQuery{}, false
		}
		_, _, page, ok := parseListControls(parts[3], parts[4], parts[5])
		if !ok {
			return listQuery{}, false
		}
		return listQuery{mode: "k", ref: "0", tab: "p", page: page}, true
	case "c":
		if len(parts) != 6 {
			return listQuery{}, false
		}
		cityID, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil || cityID <= 0 {
			return listQuery{}, false
		}
		tab, sort, page, ok := parseListControls(parts[3], parts[4], parts[5])
		if !ok {
			return listQuery{}, false
		}
		return listQuery{
			mode: "c",
			ref:  strconv.FormatInt(cityID, 10),
			city: cityID,
			tab:  tab,
			sort: sort,
			page: page,
		}, true
	case "n", "nx":
		if len(parts) != 6 || len(parts[2]) != 26 || strings.IndexFunc(parts[2], func(r rune) bool {
			return (r < 'A' || r > 'Z') && (r < '2' || r > '7')
		}) >= 0 {
			return listQuery{}, false
		}
		tab, sort, page, ok := parseListControls(parts[3], parts[4], parts[5])
		if !ok {
			return listQuery{}, false
		}
		return listQuery{mode: parts[1], ref: parts[2], tab: tab, sort: sort, page: page}, true
	default:
		return listQuery{}, false
	}
}

func parseListControls(tabStr, sortStr, pageStr string) (string, int, int, bool) {
	if tabStr != "p" && tabStr != "d" {
		return "", 0, 0, false
	}
	sort, err := strconv.Atoi(sortStr)
	if err != nil || sort < 0 || sort > sortSecondary|sortConfirmedOnly {
		return "", 0, 0, false
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 0 || page > maxListPage {
		return "", 0, 0, false
	}
	return tabStr, sort, page, true
}

func parseOpenWidgetQuery(data string) (string, int64, bool) {
	data = strings.TrimSpace(data)
	if len(data) == 0 || len(data) > 64 {
		return "", 0, false
	}
	parts := strings.Split(data, ":")
	if len(parts) != 3 || parts[0] != "o" || (parts[1] != "p" && parts[1] != "d" && parts[1] != "c") {
		return "", 0, false
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || id <= 0 {
		return "", 0, false
	}
	return parts[1], id, true
}

func (h *Handler) onListWidgetPage(ctx context.Context, b *bot.Bot, q *models.WidgetQuery, lang domain.Lang, lq listQuery) {
	data, err := h.loadListPage(ctx, q.From.ID, lang, lq)
	if errors.Is(err, errNearbyExpired) {
		v := nearbyExpiredView(lang)
		h.answerWidget(ctx, b, q.ID, buildListErrorData(v.text))
		if q.Chat != nil && q.Chat.Type == models.ChatTypePrivate && q.Chat.ID == q.From.ID {
			if q.MessageID > 0 {
				_, editErr := b.EditMessageReplyMarkup(ctx, &bot.EditMessageReplyMarkupParams{
					ChatID: q.Chat.ID, MessageID: q.MessageID, ReplyMarkup: v.markup,
				})
				if editErr == nil || messageNotModified(editErr) {
					return
				}
				h.logger.WarnContext(ctx, "не удалось обновить кнопки поиска рядом", ErrorAttrs(editErr, "event", "nearby_retry_edit_failed")...)
			}
			h.sendText(ctx, b, q.From.ID, v)
		}
		return
	}
	if err != nil {
		h.answerWidget(ctx, b, q.ID, buildListErrorData(h.widgetErrorText(lang, err)))
		return
	}
	h.answerWidget(ctx, b, q.ID, marshalListWidgetData(data))
}

func (h *Handler) loadListPage(ctx context.Context, userID int64, lang domain.Lang, lq listQuery) (listWidgetData, error) {
	var rows []listWidgetRow
	var safePage, total int
	var err error
	secondary := lq.sort&sortSecondary != 0
	confirmedOnly := lq.sort&sortConfirmedOnly != 0
	extended := lq.mode == "nx"
	var point domain.Point
	if lq.mode == "n" || lq.mode == "nx" {
		var ok bool
		point, ok = h.users.NearbyPoint(userID, lq.ref)
		if !ok {
			return listWidgetData{}, errNearbyExpired
		}
	}
	switch {
	case lq.mode == "k":
		var cities []domain.CityStat
		cities, safePage, total, err = h.catalog.CitiesPage(ctx, lq.page, catalog.ListPageSize)
		rows = cityListRows(lang, cities)
	case lq.mode == "c" && lq.tab == "p":
		var places []domain.Place
		places, safePage, total, err = h.catalog.CityPlacesPage(ctx, lq.city, secondary, confirmedOnly, lq.page)
		rows = placeListRows(lang, places, false)
	case lq.mode == "c" && lq.tab == "d":
		var dishes []domain.Dish
		dishes, safePage, total, err = h.catalog.CityDishesPage(ctx, lq.city, secondary, lq.page)
		rows = dishListRows(lang, dishes, false)
	case (lq.mode == "n" || lq.mode == "nx") && lq.tab == "p":
		var places []domain.Place
		places, safePage, total, err = h.catalog.NearbyPlacesPage(ctx, point, extended, secondary, confirmedOnly, lq.page)
		rows = placeListRows(lang, places, true)
	default:
		var dishes []domain.Dish
		dishes, safePage, total, err = h.catalog.NearbyDishesPage(ctx, point, extended, secondary, lq.page)
		rows = dishListRows(lang, dishes, true)
	}
	return listWidgetData{
		Mode:  lq.mode,
		Ref:   lq.ref,
		Tab:   lq.tab,
		Sort:  lq.sort,
		Page:  safePage,
		Total: total,
		Items: rows,
	}, err
}

func (h *Handler) onListTextPage(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, lang domain.Lang, lq listQuery) {
	t := tr(lang)
	userID := q.From.ID
	data, err := h.loadListPage(ctx, userID, lang, lq)
	if errors.Is(err, errNearbyExpired) {
		h.updateListText(ctx, b, q, nearbyExpiredView(lang))
		return
	}
	if err != nil {
		h.fail(ctx, b, userID, lang, err)
		return
	}
	title := t.nearbyTitle
	footer := [][]models.InlineKeyboardButton{button(t.btnRefreshLocation, "nearby"), button(t.btnAdd, "ap")}
	mapKey := "nearby"
	switch lq.mode {
	case "c":
		city, err := h.catalog.City(ctx, lq.city)
		if err != nil {
			h.fail(ctx, b, userID, lang, err)
			return
		}
		title = fmt.Sprintf(t.cityTitle, html.EscapeString(city.Name))
		footer = nil
		mapKey = ""
		if city.HasMapPlaces {
			mapKey = "city"
		}
	case "nx":
		title = t.nearbyExtTitle
	}
	text, rows := listTextRows(lang, title, data)
	rows = append(rows, listControls(lang, data)...)
	v := view{text: text, markup: inline(append(rows, footer...)...)}
	if mapKey != "" {
		h.addMapButton(&v, lang, mapKey, lq.ref)
	}
	h.updateListText(ctx, b, q, v)
}

func (h *Handler) updateListText(ctx context.Context, b *bot.Bot, q *models.CallbackQuery, v view) {
	h.updateCallbackText(ctx, b, q, v, false, "не удалось обновить текстовую выдачу", "list_text_edit_failed")
}

func (h *Handler) onListWidgetOpen(ctx context.Context, b *bot.Bot, q *models.WidgetQuery, userID int64, lang domain.Lang, kind string, id int64) {
	h.answerWidget(ctx, b, q.ID, `{"ok":1}`)
	switch kind {
	case "p":
		h.showPlace(ctx, b, userID, lang, id)
	case "d":
		h.showDish(ctx, b, userID, lang, id)
	default:
		if err := h.showCityErr(ctx, b, userID, lang, id); err != nil {
			h.fail(ctx, b, userID, lang, err)
		}
	}
}

func widgetCaption(text string) string {
	if utf8.RuneCountInString(text) <= maxCaptionRunes {
		return text
	}
	lines := strings.Split(text, "\n")
	for n := len(lines) - 1; n >= 1; n-- {
		cand := strings.Join(lines[:n], "\n") + "\n…"
		if utf8.RuneCountInString(cand) <= maxCaptionRunes {
			return cand
		}
	}
	runes := []rune(text)
	return string(runes[:maxCaptionRunes-1]) + "…"
}
