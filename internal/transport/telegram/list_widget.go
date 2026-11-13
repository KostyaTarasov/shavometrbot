package telegram

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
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

const (
	listWidgetWidth    = 360
	listWidgetHeight   = 370
	maxWidgetDataBytes = 1024
	maxListTitleBytes  = 90
	coordScale         = 1e3
)

type listWidgetSpec struct {
	mode  string
	ref   string
	title string
	total int
	items []listWidgetRow
	lang  domain.Lang
}

type listWidgetRow struct {
	ID    int64  `json:"i"`
	Name  string `json:"n"`
	Sub   string `json:"s,omitempty"`
	Avg   int    `json:"a,omitempty"`
	Count int    `json:"c,omitempty"`
}

type listWidgetData struct {
	Mode  string          `json:"m"`
	Ref   string          `json:"r"`
	Title string          `json:"t,omitempty"`
	Tab   string          `json:"b"`
	Sort  int             `json:"o"`
	Page  int             `json:"g"`
	Total int             `json:"n"`
	Probe int             `json:"p,omitempty"`
	Err   string          `json:"e,omitempty"`
	UI    *[9]string      `json:"u,omitempty"`
	Items []listWidgetRow `json:"x"`
}

type listQuery struct {
	mode  string
	ref   string
	city  int64
	point domain.Point
	tab   string
	sort  int
	page  int
}

func nearbyListWidget(lang domain.Lang, pt domain.Point, places []domain.Place, total int, extended bool) *widgetSpec {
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
	mode, title := "n", tr(lang).wNearbyHdr
	if extended {
		mode, title = "nx", tr(lang).wNearbyExtHdr
	}
	ref := fmt.Sprintf("%d:%d", int64(math.Round(pt.Lat*coordScale)), int64(math.Round(pt.Lon*coordScale)))
	return &widgetSpec{
		list: &listWidgetSpec{
			mode:  mode,
			ref:   ref,
			title: title,
			total: total,
			items: placeListRows(lang, pagePlaces, true),
			lang:  lang,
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

func placeListRows(lang domain.Lang, places []domain.Place, withDistance bool) []listWidgetRow {
	out := make([]listWidgetRow, 0, len(places))
	for _, p := range places {
		sub := p.Address
		if withDistance {
			sub = distance(lang, p.Distance)
			if p.Address != "" {
				sub += listSubSep + p.Address
			}
		}
		out = append(out, listWidgetRow{
			ID:    p.ID,
			Name:  p.Name,
			Sub:   sub,
			Avg:   int(p.Rating.Score),
			Count: p.Rating.Count,
		})
	}
	return out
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
			parts = append(parts, d.PlaceName)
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

func buildListChatData(spec listWidgetSpec, probe bool) string {
	t := tr(spec.lang)
	sort0, sort1 := t.wSortRating, t.wSortReviews
	if spec.mode == "n" || spec.mode == "nx" {
		sort0, sort1 = t.wSortNear, t.wSortRating
	}
	ui := [9]string{
		t.wTabPlaces,
		t.wTabDishes,
		sort0,
		sort1,
		t.wListEmpty,
		t.wLoading,
		t.wOpening,
		t.fewRatings,
		t.wWaitHint,
	}
	p := 0
	if probe {
		p = 1
	}
	return marshalListWidgetData(listWidgetData{
		Mode:  spec.mode,
		Ref:   spec.ref,
		Title: spec.title,
		Tab:   "p",
		Sort:  0,
		Page:  0,
		Total: spec.total,
		Probe: p,
		UI:    &ui,
		Items: spec.items,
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
		if len(parts) != 7 {
			return listQuery{}, false
		}
		latScaled, err1 := strconv.ParseInt(parts[2], 10, 64)
		lonScaled, err2 := strconv.ParseInt(parts[3], 10, 64)
		if err1 != nil || err2 != nil {
			return listQuery{}, false
		}
		pt := domain.Point{Lat: float64(latScaled) / coordScale, Lon: float64(lonScaled) / coordScale}
		if pt.Lat < -90 || pt.Lat > 90 || pt.Lon < -180 || pt.Lon > 180 {
			return listQuery{}, false
		}
		tab, sort, page, ok := parseListControls(parts[4], parts[5], parts[6])
		if !ok {
			return listQuery{}, false
		}
		return listQuery{
			mode:  parts[1],
			ref:   fmt.Sprintf("%d:%d", latScaled, lonScaled),
			point: pt,
			tab:   tab,
			sort:  sort,
			page:  page,
		}, true
	default:
		return listQuery{}, false
	}
}

func parseListControls(tabStr, sortStr, pageStr string) (string, int, int, bool) {
	if tabStr != "p" && tabStr != "d" {
		return "", 0, 0, false
	}
	sort, err := strconv.Atoi(sortStr)
	if err != nil || (sort != 0 && sort != 1) {
		return "", 0, 0, false
	}
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 0 || page > 10000 {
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
	if len(parts) != 3 || parts[0] != "o" || (parts[1] != "p" && parts[1] != "d") {
		return "", 0, false
	}
	id, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || id <= 0 {
		return "", 0, false
	}
	return parts[1], id, true
}

func (h *Handler) onListWidgetPage(ctx context.Context, b *bot.Bot, q *models.WidgetQuery, lang domain.Lang, lq listQuery) {
	var rows []listWidgetRow
	var safePage, total int
	var err error
	secondary := lq.sort == 1
	extended := lq.mode == "nx"
	switch {
	case lq.mode == "c" && lq.tab == "p":
		var places []domain.Place
		places, safePage, total, err = h.catalog.CityPlacesPage(ctx, lq.city, secondary, lq.page)
		rows = placeListRows(lang, places, false)
	case lq.mode == "c" && lq.tab == "d":
		var dishes []domain.Dish
		dishes, safePage, total, err = h.catalog.CityDishesPage(ctx, lq.city, secondary, lq.page)
		rows = dishListRows(lang, dishes, false)
	case (lq.mode == "n" || lq.mode == "nx") && lq.tab == "p":
		var places []domain.Place
		places, safePage, total, err = h.catalog.NearbyPlacesPage(ctx, lq.point, extended, secondary, lq.page)
		rows = placeListRows(lang, places, true)
	default:
		var dishes []domain.Dish
		dishes, safePage, total, err = h.catalog.NearbyDishesPage(ctx, lq.point, extended, secondary, lq.page)
		rows = dishListRows(lang, dishes, true)
	}
	if err != nil {
		h.answerWidget(ctx, b, q.ID, buildListErrorData(h.widgetErrorText(lang, err)))
		return
	}
	resp := marshalListWidgetData(listWidgetData{
		Mode:  lq.mode,
		Ref:   lq.ref,
		Tab:   lq.tab,
		Sort:  lq.sort,
		Page:  safePage,
		Total: total,
		Items: rows,
	})
	h.answerWidget(ctx, b, q.ID, resp)
}

func (h *Handler) onListWidgetOpen(ctx context.Context, b *bot.Bot, q *models.WidgetQuery, userID int64, lang domain.Lang, kind string, id int64) {
	h.answerWidget(ctx, b, q.ID, `{"ok":1}`)
	if kind == "p" {
		h.showPlace(ctx, b, userID, lang, id)
	} else {
		h.showDish(ctx, b, userID, lang, id)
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
