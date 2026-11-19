package telegram

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/app/catalog"
	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot/models"
)

type view struct {
	text         string
	photo        string
	photoBytes   []byte
	markup       models.ReplyMarkup
	widgetMarkup models.ReplyMarkup
	widget       *widgetSpec
}

func statsView(stats domain.UserStats) view {
	var text strings.Builder
	fmt.Fprintf(&text, statsText,
		stats.Total,
		stats.New7, stats.PreviousNew7,
		stats.ActiveToday,
		stats.Active7, stats.PreviousActive7,
		formatRatioPercent(stats.Retained7, stats.PreviousNew7),
		formatRatioPercent(stats.RatersTotal, stats.Total),
		stats.TrustedPlaces,
		formatRatioPercent(stats.CardRaters7, stats.CardUsers7),
		formatRatioPercent(stats.EmptySearches7, stats.Searches7),
		stats.Places7, stats.Dishes7, stats.Ratings7,
		stats.RatingsWidget7, stats.RatingsButton7,
		stats.WidgetsSent7, stats.WidgetsSeen7, stats.WidgetsFallback7,
		stats.DeepLinks7, stats.DeepLinksNew7, stats.InlineChosen7,
	)
	if len(stats.Sources) > 0 {
		text.WriteString(statsSourcesText)
	}
	for _, source := range stats.Sources {
		name := source.Name
		if name == "" {
			name = statsUntagged
		}
		fmt.Fprintf(&text, statsSourceLine, html.EscapeString(name), source.Users)
	}
	return view{text: text.String()}
}

type widgetModeOption struct {
	mode domain.WidgetMode
	text string
}

func widgetModeRow(prefix string, active domain.WidgetMode, options []widgetModeOption) []models.InlineKeyboardButton {
	row := make([]models.InlineKeyboardButton, 0, len(options))
	for _, opt := range options {
		btn := models.InlineKeyboardButton{Text: opt.text, CallbackData: prefix + strconv.Itoa(int(opt.mode))}
		if opt.mode == active {
			btn.Style = btnStylePrimary
		}
		row = append(row, btn)
	}
	return row
}

func widgetModeView(state domain.WidgetAdminState, breaker widgetBreakerStatus) view {
	names := map[domain.WidgetMode]string{
		domain.WidgetModeAuto: widgetModeAutoName,
		domain.WidgetModeOn:   widgetModeOnName,
		domain.WidgetModeOff:  widgetModeOffName,
	}
	version := state.WebAppVersion
	if version == "" {
		version = widgetVersionUnknown
	}
	unseen := widgetNo
	if state.UnseenFallback {
		unseen = widgetYes
	}
	var text strings.Builder
	fmt.Fprintf(&text, widgetModeText, names[state.Mode], names[state.GlobalMode], html.EscapeString(version), unseen)
	if breaker.Disabled {
		text.WriteString(widgetEnvDisabledLine)
	}
	if breaker.Paused {
		fmt.Fprintf(&text, widgetBreakerPausedLine, formatBreakerRemaining(breaker.Remaining))
	}
	personal := []widgetModeOption{
		{domain.WidgetModeAuto, widgetModeAutoBtn},
		{domain.WidgetModeOn, widgetModeOnBtn},
		{domain.WidgetModeOff, widgetModeOffBtn},
	}
	global := []widgetModeOption{
		{domain.WidgetModeAuto, widgetGlobalAutoBtn},
		{domain.WidgetModeOn, widgetGlobalOnBtn},
		{domain.WidgetModeOff, widgetGlobalOffBtn},
	}
	rows := [][]models.InlineKeyboardButton{
		widgetModeRow("wg:me:", state.Mode, personal),
		widgetModeRow("wg:all:", state.GlobalMode, global),
	}
	if breaker.Paused {
		rows = append(rows, button(widgetRecheckBtn, "wg:recheck"))
	}
	return view{text: text.String(), markup: inline(rows...)}
}

func formatBreakerRemaining(d time.Duration) string {
	if d <= 0 {
		return "0 мин"
	}
	mins := max(1, int((d+time.Minute-1)/time.Minute))
	hours := mins / 60
	remMins := mins % 60
	if hours > 0 && remMins > 0 {
		return fmt.Sprintf("%d ч %d мин", hours, remMins)
	}
	if hours > 0 {
		return fmt.Sprintf("%d ч", hours)
	}
	return fmt.Sprintf("%d мин", mins)
}

func formatRatioPercent(part, whole int64) string {
	if whole <= 0 {
		return fmt.Sprintf(statsRatioZeroFmt, part, whole)
	}
	pct := (part*100 + whole/2) / whole
	return fmt.Sprintf(statsRatioPctFmt, part, whole, pct)
}

func mainMenu(lang domain.Lang) *models.ReplyKeyboardMarkup {
	return mainMenuFor(lang, true)
}

func mainMenuFor(lang domain.Lang, showNearby bool) *models.ReplyKeyboardMarkup {
	t := tr(lang)
	rows := make([][]models.KeyboardButton, 0, 2)
	if showNearby {
		rows = append(rows, []models.KeyboardButton{{Text: t.btnNearby, RequestLocation: true}})
	}
	rows = append(rows, []models.KeyboardButton{{Text: t.btnAdd}, {Text: t.btnProfile}})
	return &models.ReplyKeyboardMarkup{
		Keyboard:              rows,
		ResizeKeyboard:        true,
		IsPersistent:          true,
		InputFieldPlaceholder: t.searchPlaceholder,
	}
}

func profileMenu(lang domain.Lang, publicName, admin bool) *models.ReplyKeyboardMarkup {
	t := tr(lang)
	pubBtn := t.btnPublicNameOff
	if publicName {
		pubBtn = t.btnPublicNameOn
	}
	keyboard := [][]models.KeyboardButton{
		{{Text: pubBtn}, {Text: t.btnLang}, {Text: t.btnMyCity}},
		{{Text: t.btnBackMain}, {Text: t.btnMyRatings}, {Text: t.btnOpenSaved}},
	}
	if admin {
		keyboard = append(keyboard, []models.KeyboardButton{{Text: t.btnWidgets}})
	}
	return &models.ReplyKeyboardMarkup{
		Keyboard:              keyboard,
		ResizeKeyboard:        true,
		IsPersistent:          true,
		InputFieldPlaceholder: t.searchPlaceholder,
	}
}

func langView(lang domain.Lang, inProfile bool) view {
	suffix := ""
	if inProfile {
		suffix = ":p"
	}
	return view{
		text: tr(lang).askLangText,
		markup: inline([]models.InlineKeyboardButton{
			{Text: btnLangRU, CallbackData: "lang:ru" + suffix},
			{Text: btnLangEN, CallbackData: "lang:en" + suffix},
			{Text: btnLangKA, CallbackData: "lang:ka" + suffix},
		}),
	}
}

func privacyView(lang domain.Lang, policyURL string) view {
	t := tr(lang)
	rows := [][]models.InlineKeyboardButton{{{Text: t.btnDeleteMe, CallbackData: "delask", Style: btnStyleDanger}}}
	if policyURL != "" {
		rows = append([][]models.InlineKeyboardButton{{{Text: t.btnFullPolicy, URL: policyURL}}}, rows...)
	}
	return view{text: t.privacyText, markup: inline(rows...)}
}

func deleteConfirmView(lang domain.Lang) view {
	t := tr(lang)
	return view{
		text: t.askDeleteMeText,
		markup: inline(
			[]models.InlineKeyboardButton{{Text: t.btnConfirmDeleteMe, CallbackData: "delok", Style: btnStyleDanger}},
			button(t.btnCancel, "x"),
		),
	}
}

func inline(rows ...[]models.InlineKeyboardButton) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func button(text, data string) []models.InlineKeyboardButton {
	return []models.InlineKeyboardButton{{Text: text, CallbackData: data}}
}

func stepKeyboard(lang domain.Lang, placeholder string) *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard:              [][]models.KeyboardButton{{{Text: tr(lang).btnCancel}}},
		ResizeKeyboard:        true,
		InputFieldPlaceholder: placeholder,
	}
}

func locationKeyboard(lang domain.Lang) *models.ReplyKeyboardMarkup {
	t := tr(lang)
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{{Text: t.btnShareLocation, RequestLocation: true}},
			{{Text: t.btnChooseCity}, {Text: t.btnCancel}},
		},
		ResizeKeyboard: true, OneTimeKeyboard: true,
	}
}

func placeLocationKeyboard(lang domain.Lang) *models.ReplyKeyboardMarkup {
	t := tr(lang)
	k := stepKeyboard(lang, t.phPlaceWhere)
	k.Keyboard = append([][]models.KeyboardButton{{{Text: t.btnSkipAddress}}}, k.Keyboard...)
	return k
}

func placeList(lang domain.Lang, title string, places []domain.Place, withDistance bool) (string, [][]models.InlineKeyboardButton) {
	return listTextRows(lang, title, listWidgetData{Tab: "p", Items: placeListRows(lang, places, withDistance)})
}

func listTextRows(lang domain.Lang, title string, data listWidgetData) (string, [][]models.InlineKeyboardButton) {
	t := tr(lang)
	lines := []string{title, ""}
	var rows [][]models.InlineKeyboardButton
	for i, item := range data.Items {
		name := item.Name
		if item.osmMenuUnknown {
			name = strings.TrimPrefix(name, osmUncertainIcon)
		}
		index := data.Page*catalog.ListPageSize + i + 1
		line := fmt.Sprintf(t.placeLineUnrated, index, html.EscapeString(name))
		label := name
		if item.Count > 0 {
			score := domain.Score(item.Avg)
			line = fmt.Sprintf(placeLineRated, index, html.EscapeString(name), ratingBadge(lang, domain.Rating{Score: score, Count: item.Count}))
			label = fmt.Sprintf("%s ★%s", name, score)
		}
		if item.Sub != "" {
			line += listSubSep + html.EscapeString(item.Sub)
		}
		if item.osmMenuUnknown {
			line += listSubSep + t.osmShawarmaUncertain
		}
		lines = append(lines, line)
		rows = append(rows, button(label, data.Tab+":"+strconv.FormatInt(item.ID, 10)))
	}
	if len(data.Items) == 0 {
		lines = append(lines, t.wListEmpty)
	}
	return strings.Join(lines, "\n"), rows
}

func listControls(lang domain.Lang, data listWidgetData) [][]models.InlineKeyboardButton {
	t := tr(lang)
	callback := func(tab string, sort, page int) string {
		return fmt.Sprintf("l:%s:%s:%s:%d:%d", data.Mode, data.Ref, tab, sort, page)
	}
	places, dishes := t.wTabPlaces, t.wTabDishes
	if data.Tab == "p" {
		places = "✓ " + places
	} else {
		dishes = "✓ " + dishes
	}
	rows := [][]models.InlineKeyboardButton{{
		{Text: places, CallbackData: callback("p", data.Sort, 0)},
		{Text: dishes, CallbackData: callback("d", data.Sort, 0)},
	}}
	if data.Tab == "p" {
		onlyConfirmed := t.btnOnlyConfirmed
		if data.Sort&sortConfirmedOnly != 0 {
			onlyConfirmed = "✓ " + onlyConfirmed
		}
		rows = append(rows, button(onlyConfirmed, callback("p", data.Sort^sortConfirmedOnly, 0)))
	}
	var nav []models.InlineKeyboardButton
	if data.Page > 0 {
		nav = append(nav, models.InlineKeyboardButton{Text: "‹", CallbackData: callback(data.Tab, data.Sort, data.Page-1)})
	}
	if (data.Page+1)*catalog.ListPageSize < data.Total && data.Page < maxListPage {
		nav = append(nav, models.InlineKeyboardButton{Text: "›", CallbackData: callback(data.Tab, data.Sort, data.Page+1)})
	}
	if len(nav) > 0 {
		rows = append(rows, nav)
	}
	return rows
}

func nearbyView(lang domain.Lang, ref string, places []domain.Place, total int, extended, compact bool) view {
	t := tr(lang)
	if len(places) == 0 {
		return view{text: t.nearbyEmpty, markup: inline(button(t.btnChooseCity, "cities"), button(t.btnAdd, "ap"))}
	}
	if total < len(places) {
		total = len(places)
	}
	title := t.nearbyTitle
	if extended {
		title = t.nearbyExtTitle
	}
	widget := nearbyListWidget(lang, ref, places, total, extended)
	if compact {
		text := fmt.Sprintf(t.nearbyMapSummaryFmt, title, total, plural(lang, total, t.placeWords))
		if unrated := countUnrated(places); unrated > 0 {
			text += fmt.Sprintf(t.nearbyUnratedHint, unrated, plural(lang, unrated, t.placeWords))
		}
		rows := [][]models.InlineKeyboardButton{button(t.btnShowList, "nt:"+ref)}
		return view{text: text, markup: inline(rows...), widgetMarkup: inline(rows...), widget: widget}
	}
	page := places
	if ref != "" {
		page = places[:min(len(places), catalog.ListPageSize)]
	}
	text, rows := placeList(lang, title, page, true)
	if unrated := countUnrated(places); unrated > 0 {
		text += fmt.Sprintf(t.nearbyUnratedHint, unrated, plural(lang, unrated, t.placeWords))
	}
	v := view{text: text}
	if ref != "" {
		rows = append(rows, listControls(lang, listWidgetData{Mode: widget.list.mode, Ref: ref, Tab: "p", Total: total})...)
		v.widgetMarkup = inline(button(t.btnShowList, "nt:"+ref))
		v.widget = widget
	}
	v.markup = inline(rows...)
	return v
}

func countUnrated(places []domain.Place) int {
	n := 0
	for _, p := range places {
		if p.Rating.Count == 0 {
			n++
		}
	}
	return n
}

func citiesView(lang domain.Lang, cities []domain.CityStat, page, total int, pick bool) view {
	t := tr(lang)
	if len(cities) == 0 {
		return view{text: t.citiesEmpty}
	}
	action, navAction, text := "c", "cp", t.citiesTitle
	if pick {
		action, navAction, text = "usec", "cu", t.pickMyCityText
	}
	rows := cityRows(lang, cities, action)
	var nav []models.InlineKeyboardButton
	if page > 0 {
		nav = append(nav, models.InlineKeyboardButton{Text: "‹", CallbackData: navAction + ":" + strconv.Itoa(page-1)})
	}
	if (page+1)*catalog.ListLimit < total {
		nav = append(nav, models.InlineKeyboardButton{Text: "›", CallbackData: navAction + ":" + strconv.Itoa(page+1)})
	}
	if len(nav) > 0 {
		rows = append(rows, nav)
	}
	return view{text: text, markup: inline(rows...)}
}

func cityRows(lang domain.Lang, cities []domain.CityStat, action string) [][]models.InlineKeyboardButton {
	rows := make([][]models.InlineKeyboardButton, 0, len(cities))
	for _, c := range cities {
		rows = append(rows, button(c.Name+" · "+cityPlacesLabel(lang, c.Places), action+":"+strconv.FormatInt(c.ID, 10)))
	}
	return rows
}

func cityPlacesLabel(lang domain.Lang, places int) string {
	t := tr(lang)
	if places == 0 {
		return t.cityNoPlaces
	}
	return fmt.Sprintf("%d %s", places, plural(lang, places, t.placeWords))
}

func placeCitiesView(lang domain.Lang, cities []domain.CityStat, searched bool) view {
	t := tr(lang)
	rows := make([][]models.InlineKeyboardButton, 0, len(cities)+1)
	for _, c := range cities {
		label := fmt.Sprintf("%s · %s", c.Name, c.CountryCode)
		rows = append(rows, button(label, "addc:"+strconv.FormatInt(c.ID, 10)))
	}
	rows = append(rows, button(t.btnCancel, "x"))
	text := t.pickPlaceCityText
	if len(cities) == 0 {
		text = t.noPlaceCitiesText
		if searched {
			text = t.noPlaceCityMatchesText
		}
	}
	return view{text: text, markup: inline(rows...)}
}

func cityView(lang domain.Lang, botUsername string, c domain.City, places []domain.Place, total int, compact bool) view {
	t := tr(lang)
	if len(places) == 0 {
		return view{text: fmt.Sprintf(t.cityEmpty, html.EscapeString(c.Name)), markup: inline(button(t.btnAdd, "ap"))}
	}
	if total < len(places) {
		total = len(places)
	}
	ref := strconv.FormatInt(c.ID, 10)
	widget := cityListWidget(lang, c, places, total)
	if compact {
		rows := [][]models.InlineKeyboardButton{button(t.btnShowList, "ct:"+ref)}
		return view{
			text:         fmt.Sprintf(t.cityMapSummaryFmt, html.EscapeString(c.Name), total, plural(lang, total, t.placeWords)),
			markup:       inline(rows...),
			widgetMarkup: inline(rows...),
			widget:       widget,
		}
	}
	text, rows := placeList(lang, fmt.Sprintf(t.cityTitle, html.EscapeString(c.Name)), places[:min(len(places), catalog.ListPageSize)], false)
	rows = append(rows, listControls(lang, listWidgetData{Mode: "c", Ref: ref, Tab: "p", Total: total})...)
	return view{
		text:         text,
		markup:       inline(rows...),
		widgetMarkup: inline(button(t.btnShowList, "ct:"+ref)),
		widget:       widget,
	}
}

func searchViews(lang domain.Lang, query string, places []domain.Place, dishes []domain.Dish) []view {
	t := tr(lang)
	escapedQuery := html.EscapeString(query)
	if len(places) == 0 && len(dishes) == 0 {
		return []view{{
			text:   fmt.Sprintf(t.searchEmptyText, escapedQuery),
			markup: inline(button(t.btnAdd, "ap")),
		}}
	}
	title := fmt.Sprintf(t.searchTitle, escapedQuery)
	lines := []string{title}
	size := searchTextLength(title)
	var messages []view
	var rows [][]models.InlineKeyboardButton
	lastHeading := ""
	add := func(heading, line, label, data string) {
		n := searchTextLength(line) + 1
		if lastHeading != heading {
			n += searchTextLength(heading) + 1
		}
		if size+n > 4096 && len(rows) > 0 {
			messages = append(messages, view{text: strings.Join(lines, "\n"), markup: inline(rows...)})
			lines, rows, size, lastHeading = []string{title}, nil, searchTextLength(title), ""
		}
		if lastHeading != heading {
			lines = append(lines, heading)
			size += searchTextLength(heading) + 1
			lastHeading = heading
		}
		lines = append(lines, line)
		size += searchTextLength(line) + 1
		rows = append(rows, button(label, data))
	}
	if len(places) > 0 {
		for _, p := range places {
			displayName := p.DisplayName(lang)
			city := html.EscapeString(truncateUTF8Bytes(p.CityName, 600))
			line := fmt.Sprintf(t.searchPlaceUnrated, html.EscapeString(displayName), city)
			label := btnPlacePrefix + displayName + " · " + p.CityName
			if p.Rating.Count > 0 {
				line = fmt.Sprintf(searchPlaceRated, html.EscapeString(displayName), city, ratingBadge(lang, p.Rating))
				label = fmt.Sprintf("%s%s · %s ★%s", btnPlacePrefix, displayName, p.CityName, p.Rating.Score)
			}
			if p.NeedsShawarmaConfirmation() {
				line += listSubSep + t.osmShawarmaUncertain
			}
			add(t.searchPlacesTitle, line, label, "p:"+strconv.FormatInt(p.ID, 10))
		}
	}
	if len(dishes) > 0 {
		for _, d := range dishes {
			placeName := d.DisplayPlaceName(lang)
			line := fmt.Sprintf(searchDishLine, html.EscapeString(dishLineSummary(lang, d)), html.EscapeString(placeName), html.EscapeString(truncateUTF8Bytes(d.CityName, 600)))
			add(t.dishesTitle, line, btnDishPrefix+dishSummary(d)+" · "+placeName, "d:"+strconv.FormatInt(d.ID, 10))
		}
	}
	return append(messages, view{text: strings.Join(lines, "\n"), markup: inline(rows...)})
}

var searchTitleTags = strings.NewReplacer("<b>", "", "</b>", "")

func searchTextLength(s string) int {
	n := 0
	for _, r := range html.UnescapeString(searchTitleTags.Replace(s)) {
		n += utf16.RuneLen(r)
	}
	return n
}

func sameCity(cities []string) bool {
	first := ""
	for i, city := range cities {
		if city == "" {
			return false
		}
		if i == 0 {
			first = city
		} else if city != first {
			return false
		}
	}
	return true
}

func ratingCity(r domain.UserRating) string {
	if r.City != "" {
		return r.City
	}
	if r.Place {
		return r.Context
	}
	return ""
}

func savedPlacesView(lang domain.Lang, places []domain.Place) view {
	t := tr(lang)
	if len(places) == 0 {
		return view{text: t.savedPlacesEmpty}
	}
	cities := make([]string, 0, len(places))
	for _, p := range places {
		cities = append(cities, p.CityName)
	}
	hideCity := sameCity(cities)
	lines := []string{t.savedPlacesTitle, ""}
	var rows [][]models.InlineKeyboardButton
	for _, p := range places {
		displayName := p.DisplayName(lang)
		line := fmt.Sprintf(t.searchPlaceUnrated, html.EscapeString(displayName), html.EscapeString(p.CityName))
		label := btnPlacePrefix + displayName
		if !hideCity {
			label += " · " + p.CityName
		}
		if p.Rating.Count > 0 {
			line = fmt.Sprintf(searchPlaceRated, html.EscapeString(displayName), html.EscapeString(p.CityName), ratingBadge(lang, p.Rating))
			label += fmt.Sprintf(" ★%s", p.Rating.Score)
		}
		if p.NeedsShawarmaConfirmation() {
			line += listSubSep + t.osmShawarmaUncertain
		}
		lines = append(lines, line)
		rows = append(rows, button(label, "p:"+strconv.FormatInt(p.ID, 10)))
	}
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func profileView(lang domain.Lang, prof domain.AuthorProfile, admin bool) view {
	t := tr(lang)
	pubState := t.pubNameOff
	if prof.PublicName {
		pubState = t.pubNameOn
	}
	level, nextMin := prof.Rank()
	nextRank := ""
	if nextMin > 0 {
		nextRank = fmt.Sprintf(t.nextRankFmt, t.rankNames[level+1], nextMin)
	}
	text := fmt.Sprintf(t.profileText, t.rankNames[level], nextRank, formatProfileBadges(lang, prof.Badges()), prof.RatingsCount, pubState)
	return view{
		text:   text,
		markup: profileMenu(lang, prof.PublicName, admin),
	}
}

func formatProfileBadges(lang domain.Lang, badges []domain.Badge) string {
	t := tr(lang)
	var parts []string
	for _, b := range badges {
		if int(b) < len(badgeIcons) {
			parts = append(parts, fmt.Sprintf(badgeLabelFmt, badgeIcons[b], t.badgeNames[b]))
		}
	}
	if len(parts) == 0 {
		return t.profileBadgesEmpty
	}
	return strings.Join(parts, listSubSep)
}

func formatBadgeIconsSuffix(badges []domain.Badge) string {
	var b strings.Builder
	for _, badge := range badges {
		if int(badge) < len(badgeIcons) {
			b.WriteString(badgeIcons[badge])
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return fmt.Sprintf(badgeIconsSuffixFmt, b.String())
}

func badgeUnlockedView(lang domain.Lang, badges []domain.Badge) view {
	t := tr(lang)
	format := t.badgeUnlockedOneFmt
	if len(badges) > 1 {
		format = t.badgeUnlockedManyFmt
	}
	return view{text: fmt.Sprintf(format, formatProfileBadges(lang, badges))}
}

func placeComparisonEmptyView(lang domain.Lang) view {
	t := tr(lang)
	return view{
		text:   t.compareEmptyText,
		markup: inline(button(t.btnBackProfile, "me")),
	}
}

func placeComparisonView(lang domain.Lang, a, b domain.UserRating) view {
	t := tr(lang)
	idA := strconv.FormatInt(a.ID, 10)
	idB := strconv.FormatInt(b.ID, 10)
	version := domain.ComparisonVersion(a, b)
	nameA := a.DisplayName(lang)
	nameB := b.DisplayName(lang)
	lines := []string{
		t.compareTitle,
		"",
		fmt.Sprintf(comparePlaceLine, 1, html.EscapeString(nameA), html.EscapeString(a.Context), a.Score),
		fmt.Sprintf(comparePlaceLine, 2, html.EscapeString(nameB), html.EscapeString(b.Context), b.Score),
	}
	return view{
		text: strings.Join(lines, "\n"),
		markup: inline(
			button(fmt.Sprintf(compareChoiceBtnFmt, nameA, a.Score), "cmw:"+idA+":"+idB+":"+version),
			button(fmt.Sprintf(compareChoiceBtnFmt, nameB, b.Score), "cmw:"+idB+":"+idA+":"+version),
			button(t.btnCompareTieNext, "cmn:"+idA+":"+idB),
			button(t.btnBackProfile, "me"),
		),
	}
}

func placeComparisonSavedView(lang domain.Lang, winner, loser domain.UserRating) view {
	t := tr(lang)
	idW := strconv.FormatInt(winner.ID, 10)
	idL := strconv.FormatInt(loser.ID, 10)
	lines := []string{
		t.compareSavedTitle,
		"",
		fmt.Sprintf(compareWinnerLine, html.EscapeString(winner.DisplayName(lang)), html.EscapeString(winner.Context), winner.Score),
		fmt.Sprintf(compareLoserLine, html.EscapeString(loser.DisplayName(lang)), html.EscapeString(loser.Context), loser.Score),
	}
	return view{
		text: strings.Join(lines, "\n"),
		markup: inline(
			[]models.InlineKeyboardButton{{Text: t.btnCompareNext, CallbackData: "cmn:" + idW + ":" + idL, Style: btnStylePrimary}},
			button(t.btnBackProfile, "me"),
		),
	}
}

func userRatingsView(lang domain.Lang, items []domain.UserRating) view {
	t := tr(lang)
	if len(items) == 0 {
		return view{
			text:   t.myRatingsEmpty,
			markup: inline(button(t.btnBackProfile, "me")),
		}
	}
	cities := make([]string, 0, len(items))
	for _, r := range items {
		cities = append(cities, ratingCity(r))
	}
	hideCity := sameCity(cities)
	lines := []string{t.myRatingsTitle, ""}
	var rows [][]models.InlineKeyboardButton
	ratedPlaces := 0
	for _, r := range items {
		cbPrefix := "d:"
		if r.Place {
			cbPrefix = "p:"
			ratedPlaces++
		}
		name := r.DisplayContext(lang)
		if r.Place {
			name = r.DisplayName(lang)
		}
		where := ratingCity(r)
		lines = append(lines, fmt.Sprintf(userRatingLine, btnPlacePrefix, html.EscapeString(name), html.EscapeString(where), r.Score))
		label := btnPlacePrefix + name
		if !hideCity && where != "" {
			label += " · " + where
		}
		label += fmt.Sprintf(" ★%s", r.Score)
		rows = append(rows, button(label, cbPrefix+strconv.FormatInt(r.ID, 10)))
	}
	if ratedPlaces >= 2 {
		compareRow := []models.InlineKeyboardButton{{Text: t.btnComparePlaces, CallbackData: "cmp", Style: btnStylePrimary}}
		rows = append([][]models.InlineKeyboardButton{compareRow}, rows...)
	}
	rows = append(rows, button(t.btnBackProfile, "me"))
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func placeView(lang domain.Lang, p domain.Place, dishes []domain.Dish, myScore domain.Score, saved, admin, inlineStars bool) view {
	t := tr(lang)
	where := p.CityName
	if p.Address != "" {
		where += ", " + p.Address
	}
	lines := []string{
		fmt.Sprintf(placeCardTitle, html.EscapeString(p.DisplayName(lang))),
		fmt.Sprintf(placeCardWhere, html.EscapeString(where)),
		ratingText(lang, p.Rating, p.LastRatedAt),
	}
	if status := osmPlaceStatus(lang, p); status != "" {
		lines = append(lines, status)
	}
	if myScore > 0 {
		lines = append(lines, fmt.Sprintf(t.myScoreLine, myScore))
	}
	if p.PioneerName != "" {
		lines = append(lines, fmt.Sprintf(t.pioneerLine, html.EscapeString(p.PioneerName), formatBadgeIconsSuffix(p.PioneerBadges)))
	}
	id := strconv.FormatInt(p.ID, 10)
	rateLabel := t.btnRate
	if myScore > 0 {
		rateLabel = t.btnChangeRating
	}
	saveLabel := t.btnSavePlace
	if myScore > 0 {
		saveLabel = t.btnSaveFavPlace
	}
	if saved {
		saveLabel = t.btnSavedPlace
	}
	firstRow := []models.InlineKeyboardButton{{Text: rateLabel, CallbackData: "rp:" + id, Style: btnStylePrimary}}
	if inlineStars {
		firstRow = starRatingRow("spc", p.ID, myScore)
	}
	rows := [][]models.InlineKeyboardButton{
		firstRow,
		{{Text: saveLabel, CallbackData: "sv:" + id}},
	}
	if p.Point != nil {
		rows = append(rows, button(t.btnMap, "loc:"+id))
	}
	rows = append(rows, button(t.btnMore, "morep:"+id))
	if inlineStars && myScore > 0 {
		rows = append(rows, button(t.btnAddReview, "rvp:"+id))
	}
	dishesButton := models.InlineKeyboardButton{Text: t.btnAddDish, CallbackData: "ad:" + id}
	if len(dishes) == 0 {
		lines = append(lines, t.dishesEmpty)
	} else {
		dishesButton = models.InlineKeyboardButton{Text: fmt.Sprintf(t.btnAllDishesFmt, len(dishes)), CallbackData: "pd:" + id + ":0"}
		lines = append(lines, t.dishesTitle)
		for _, d := range dishes[:min(len(dishes), 2)] {
			lines = append(lines, fmt.Sprintf(dishLine, html.EscapeString(dishLineSummary(lang, d))))
		}
	}
	rows[1] = append(rows[1], dishesButton)
	footer := ""
	if p.OSMID > 0 {
		footer = osmAttribution
	}
	cardText, photoID, showPhotoBtn := cardTextAndPhoto(lang, lines, p.Reviews, footer)
	if showPhotoBtn {
		rows = append(rows, button(t.btnPhoto, "php:"+id))
	}
	if admin {
		rows = append(rows, button(t.btnModeration, "modp:"+id))
	}
	return view{text: cardText, photo: photoID, markup: inline(rows...)}
}

func placeAddedView(lang domain.Lang, city, name string, placeID int64, panelURL string) view {
	t := tr(lang)
	lines := []string{
		fmt.Sprintf(placeCardWhere, html.EscapeString(city)),
		fmt.Sprintf(placeCardTitle, html.EscapeString(name)),
		t.unratedLine,
		t.placeAddedDishes,
	}
	rows := [][]models.InlineKeyboardButton{}
	if panelURL != "" {
		rows = append(rows, []models.InlineKeyboardButton{{Text: t.btnOpenPanel, WebApp: &models.WebAppInfo{URL: panelURL}, Style: btnStylePrimary}})
	}
	rows = append(rows, []models.InlineKeyboardButton{{Text: t.btnRateLater, CallbackData: "rm:" + strconv.FormatInt(placeID, 10)}})
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func usePanelCard(v *view, lang domain.Lang, panelURL, moreCB, backCB string) {
	if panelURL == "" {
		return
	}
	t := tr(lang)
	rows := [][]models.InlineKeyboardButton{
		{{Text: t.btnOpenPanel, WebApp: &models.WebAppInfo{URL: panelURL}, Style: btnStylePrimary}},
	}
	secondRow := []models.InlineKeyboardButton{{Text: t.btnMore, CallbackData: moreCB}}
	if backCB != "" {
		secondRow = []models.InlineKeyboardButton{
			{Text: t.btnBack, CallbackData: backCB},
			{Text: t.btnMore, CallbackData: moreCB},
		}
	}
	rows = append(rows, secondRow)
	if existing, ok := v.markup.(*models.InlineKeyboardMarkup); ok {
		for _, row := range existing.InlineKeyboard {
			if keepPanelCardRow(row) {
				rows = append(rows, row)
			}
		}
	}
	v.markup = inline(rows...)
}

func keepPanelCardRow(row []models.InlineKeyboardButton) bool {
	if len(row) == 0 {
		return false
	}
	cb := row[0].CallbackData
	for _, prefix := range []string{"php:", "phd:", "modp:", "hdask:", "hmd:"} {
		if strings.HasPrefix(cb, prefix) {
			return true
		}
	}
	return false
}

func placeModerationView(lang domain.Lang, p domain.Place) view {
	t := tr(lang)
	id := strconv.FormatInt(p.ID, 10)
	lines, _ := appendReviews(lang, []string{fmt.Sprintf(placeCardTitle, html.EscapeString(p.DisplayName(lang))), t.btnModeration}, p.Reviews)
	rows := [][]models.InlineKeyboardButton{
		{
			{Text: t.btnHide, CallbackData: "hpask:" + id, Style: btnStyleDanger},
			{Text: t.btnMerge, CallbackData: "mp:" + id},
		},
		button(t.btnYandexReviewsEdit, "yarev:"+id),
	}
	rows = append(rows, reviewHideButtons(lang, "hmp", id, p.Reviews)...)
	rows = append(rows, button(t.btnBackCard, "p:"+id))
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func placeActionsView(lang domain.Lang, botUsername string, p domain.Place, myScore domain.Score) view {
	t := tr(lang)
	id := strconv.FormatInt(p.ID, 10)
	displayName := p.DisplayName(lang)
	rows := [][]models.InlineKeyboardButton{button(t.btnRateLater, "rm:"+id)}
	if myScore > 0 {
		rows[0] = myRatingButtons(lang, "rvp:"+id, "xpask:"+id)
	}
	shareText := fmt.Sprintf(sharePlaceText, displayName, p.CityName)
	if p.Rating.Count > 0 {
		shareText = fmt.Sprintf(sharePlaceRated, displayName, p.CityName, p.Rating.Score)
	}
	mapLinks := []models.InlineKeyboardButton{
		{Text: t.btnGoogleReviews, URL: googleMapsURLForPlace(p)},
		{Text: t.btnYandexReviews, URL: yandexMapsURLForPlace(p)},
	}
	return view{
		text: fmt.Sprintf(placeCardTitle, html.EscapeString(displayName)),
		markup: inline(append(rows,
			mapLinks,
			[]models.InlineKeyboardButton{
				shareButton(lang, botUsername, string(domain.DeepLinkPlace), p.ID, shareText),
				{Text: t.btnReport, CallbackData: "fgp:" + id},
			},
			button(t.btnBackCard, "p:"+id),
		)...),
	}
}

func yandexReviewsEditView(lang domain.Lang, p domain.Place) view {
	t := tr(lang)
	where := p.CityName
	if p.Address != "" {
		where += ", " + p.Address
	}
	return view{
		text: strings.Join([]string{
			fmt.Sprintf(placeCardTitle, html.EscapeString(p.DisplayName(lang))),
			fmt.Sprintf(placeCardWhere, html.EscapeString(where)),
			t.askYandexReviewsText,
		}, "\n"),
		markup: stepKeyboard(lang, t.phYandexReviews),
	}
}

func dishView(lang domain.Lang, d domain.Dish, myScore domain.Score, admin, inlineStars bool) view {
	t := tr(lang)
	title := d.Name
	if d.Price != nil {
		title += " — " + d.Price.String()
	}
	lines := []string{
		fmt.Sprintf(dishCardTitle, html.EscapeString(title)),
		fmt.Sprintf(dishCardPlace, html.EscapeString(d.DisplayPlaceName(lang))),
		ratingText(lang, d.Rating, d.LastRatedAt),
	}
	if d.Price != nil && d.PriceUpdatedAt != nil && !d.PriceUpdatedAt.IsZero() {
		lines = append(lines, fmt.Sprintf(t.priceUpdatedLine, d.PriceUpdatedAt.Unix(), d.PriceUpdatedAt.UTC().Format(fallbackDateLayout)))
	}
	if myScore > 0 {
		lines = append(lines, fmt.Sprintf(t.myScoreLine, myScore))
	}
	cardText, photoID, showPhotoBtn := cardTextAndPhoto(lang, lines, d.Reviews, "")
	id := strconv.FormatInt(d.ID, 10)
	rateLabel := t.btnRate
	if myScore > 0 {
		rateLabel = t.wBtnChange
	}
	backBtn := models.InlineKeyboardButton{Text: t.btnBack, CallbackData: "p:" + strconv.FormatInt(d.PlaceID, 10)}
	var rows [][]models.InlineKeyboardButton
	if inlineStars {
		secondRow := []models.InlineKeyboardButton{backBtn}
		if myScore > 0 {
			secondRow = []models.InlineKeyboardButton{
				{Text: t.btnAddReview, CallbackData: "rvd:" + id},
				backBtn,
			}
		}
		rows = [][]models.InlineKeyboardButton{
			starRatingRow("sdc", d.ID, myScore),
			secondRow,
			button(t.btnMore, "mored:"+id),
		}
	} else {
		rows = [][]models.InlineKeyboardButton{
			{
				{Text: rateLabel, CallbackData: "rd:" + id, Style: btnStylePrimary},
				backBtn,
			},
			button(t.btnMore, "mored:"+id),
		}
	}
	if showPhotoBtn {
		rows = append(rows, button(t.btnPhoto, "phd:"+id))
	}
	if admin {
		rows = append(rows, []models.InlineKeyboardButton{{Text: t.btnHide, CallbackData: "hdask:" + id, Style: btnStyleDanger}})
		rows = append(rows, reviewHideButtons(lang, "hmd", id, d.Reviews)...)
	}
	return view{text: cardText, photo: photoID, markup: inline(rows...)}
}

func dishActionsView(lang domain.Lang, botUsername string, d domain.Dish, myScore domain.Score) view {
	t := tr(lang)
	id := strconv.FormatInt(d.ID, 10)
	priceLabel := t.btnSetPrice
	if d.Price != nil {
		priceLabel = t.btnUpdatePrice
	}
	var rows [][]models.InlineKeyboardButton
	if myScore > 0 {
		rows = append(rows, myRatingButtons(lang, "rvd:"+id, "xdask:"+id))
	}
	return view{
		text: fmt.Sprintf(dishCardTitle, html.EscapeString(d.Name)),
		markup: inline(append(rows,
			button(priceLabel, "up:"+id),
			[]models.InlineKeyboardButton{
				shareButton(lang, botUsername, string(domain.DeepLinkDish), d.ID, fmt.Sprintf(shareDishText, dishSummary(d), d.DisplayPlaceName(lang))),
				{Text: t.btnReport, CallbackData: "fgd:" + id},
			},
			button(t.btnBackDishCard, "d:"+id),
		)...),
	}
}

const (
	maxCardDishes                   = 10
	minCoverPhotoScore domain.Score = 40
)

func placeDishesView(lang domain.Lang, p domain.Place, dishes []domain.Dish, page int) view {
	t := tr(lang)
	id := strconv.FormatInt(p.ID, 10)
	displayName := p.DisplayName(lang)
	if len(dishes) == 0 {
		return view{
			text:   fmt.Sprintf(t.placeDishesTitle, html.EscapeString(displayName)) + t.dishesEmpty,
			markup: inline(button(t.btnAddDish, "ad:"+id), button(t.btnBack, "p:"+id)),
		}
	}
	pages := (len(dishes) + maxCardDishes - 1) / maxCardDishes
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	start := page * maxCardDishes
	end := start + maxCardDishes
	if end > len(dishes) {
		end = len(dishes)
	}
	header := fmt.Sprintf(t.placeDishesTitle, html.EscapeString(displayName))
	if pages > 1 {
		header += fmt.Sprintf(pageHeaderSuffix, page+1, pages)
	}
	lines := []string{header, ""}
	var rows [][]models.InlineKeyboardButton
	for i, d := range dishes[start:end] {
		lines = append(lines, fmt.Sprintf(numberedDishLine, start+i+1, html.EscapeString(dishLineSummary(lang, d))))
		rows = append(rows, button(btnDishPrefix+dishSummary(d), "d:"+strconv.FormatInt(d.ID, 10)))
	}
	if pages > 1 {
		var nav []models.InlineKeyboardButton
		if page > 0 {
			nav = append(nav, models.InlineKeyboardButton{Text: btnPagePrev, CallbackData: "pd:" + id + ":" + strconv.Itoa(page-1)})
		}
		if page+1 < pages {
			nav = append(nav, models.InlineKeyboardButton{Text: btnPageNext, CallbackData: "pd:" + id + ":" + strconv.Itoa(page+1)})
		}
		if len(nav) > 0 {
			rows = append(rows, nav)
		}
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: t.btnAddDish, CallbackData: "ad:" + id},
		{Text: t.btnBack, CallbackData: "p:" + id},
	})
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func reviewHideButtons(lang domain.Lang, prefix, id string, reviews []domain.Review) [][]models.InlineKeyboardButton {
	if len(reviews) == 0 {
		return nil
	}
	t := tr(lang)
	rows := make([][]models.InlineKeyboardButton, 0, len(reviews))
	for i, r := range reviews {
		label := t.btnHideReview
		if len(reviews) > 1 {
			label = fmt.Sprintf("%s #%d (★%s)", t.btnHideReview, i+1, r.Score)
		}
		rows = append(rows, []models.InlineKeyboardButton{{
			Text:         label,
			CallbackData: prefix + ":" + id + ":" + strconv.FormatInt(r.UserID, 10),
			Style:        btnStyleDanger,
		}})
	}
	return rows
}

func hideConfirmView(lang domain.Lang, place bool, id int64, name string) view {
	t := tr(lang)
	idStr := strconv.FormatInt(id, 10)
	prompt, confirmPrefix, backPrefix := t.askHideDishText, "hd:", "d:"
	if place {
		prompt, confirmPrefix, backPrefix = t.askHidePlaceText, "hp:", "p:"
	}
	return view{
		text: fmt.Sprintf(prompt, html.EscapeString(name)),
		markup: inline(
			[]models.InlineKeyboardButton{{Text: t.btnConfirmHide, CallbackData: confirmPrefix + idStr, Style: btnStyleDanger}},
			button(t.btnCancel, backPrefix+idStr),
		),
	}
}

func reminderSetView(lang domain.Lang, p domain.Place, morning bool) view {
	t := tr(lang)
	text := t.reminderSetText
	if morning {
		text = t.reminderSetMorningText
	}
	return view{
		text:   fmt.Sprintf(text, html.EscapeString(p.DisplayName(lang))),
		markup: inline(button(t.btnCancelReminder, "rmx:"+strconv.FormatInt(p.ID, 10))),
	}
}

func reminderView(r domain.RatingReminder) view {
	t := tr(r.Lang)
	id := strconv.FormatInt(r.PlaceID, 10)
	return view{
		text: fmt.Sprintf(t.reminderText, html.EscapeString(r.PlaceName)),
		markup: inline([]models.InlineKeyboardButton{
			{Text: t.btnRate, CallbackData: "rp:" + id, Style: btnStylePrimary},
			{Text: t.btnBackCard, CallbackData: "p:" + id},
		}),
	}
}

func myRatingButtons(lang domain.Lang, reviewData, deleteData string) []models.InlineKeyboardButton {
	t := tr(lang)
	return []models.InlineKeyboardButton{
		{Text: t.btnReview, CallbackData: reviewData},
		{Text: t.btnDeleteRating, CallbackData: deleteData},
	}
}

func deleteRatingConfirmView(lang domain.Lang, place bool, id int64, name string) view {
	t := tr(lang)
	idStr := strconv.FormatInt(id, 10)
	confirmPrefix, backPrefix := "xd:", "d:"
	if place {
		confirmPrefix, backPrefix = "xp:", "p:"
	}
	return view{
		text: fmt.Sprintf(t.askDeleteRatingText, html.EscapeString(name)),
		markup: inline(
			[]models.InlineKeyboardButton{{Text: t.btnConfirmDeleteRating, CallbackData: confirmPrefix + idStr, Style: btnStyleDanger}},
			button(t.btnCancel, backPrefix+idStr),
		),
	}
}

func reportReasonsView(lang domain.Lang, place bool, id int64, name string) view {
	t := tr(lang)
	idStr := strconv.FormatInt(id, 10)
	if place {
		prefix := "fgp:" + idStr + ":"
		return view{
			text: fmt.Sprintf(t.askReportPlaceText, html.EscapeString(name)),
			markup: inline(
				button(t.btnReportClosed, prefix+string(domain.ReportClosed)),
				button(t.btnReportDuplicate, prefix+string(domain.ReportDuplicate)),
				button(t.btnReportWrongInfo, prefix+string(domain.ReportWrongInfo)),
				button(t.btnReportInappropriate, prefix+string(domain.ReportInappropriate)),
				button(t.btnBackCard, "p:"+idStr),
			),
		}
	}
	prefix := "fgd:" + idStr + ":"
	return view{
		text: fmt.Sprintf(t.askReportDishText, html.EscapeString(name)),
		markup: inline(
			button(t.btnReportDuplicate, prefix+string(domain.ReportDuplicate)),
			button(t.btnReportWrongInfo, prefix+string(domain.ReportWrongInfo)),
			button(t.btnReportInappropriate, prefix+string(domain.ReportInappropriate)),
			button(t.btnBackDishCard, "d:"+idStr),
		),
	}
}

func reportReasonLabel(t texts, reason domain.ReportReason) string {
	switch reason {
	case domain.ReportClosed:
		return t.btnReportClosed
	case domain.ReportDuplicate:
		return t.btnReportDuplicate
	case domain.ReportWrongInfo:
		return t.btnReportWrongInfo
	case domain.ReportInappropriate:
		return t.btnReportInappropriate
	default:
		return string(reason)
	}
}

func cardTextAndPhoto(lang domain.Lang, baseLines []string, reviews []domain.Review, footer string) (string, string, bool) {
	photoID := ""
	for _, r := range reviews {
		if r.PhotoFileID != "" && r.Score >= minCoverPhotoScore {
			photoID = r.PhotoFileID
			break
		}
	}
	fullLines, hasPhoto := appendReviews(lang, append([]string(nil), baseLines...), reviews)
	if footer != "" {
		fullLines = append(fullLines, footer)
	}
	fullText := strings.Join(fullLines, "\n")
	if photoID == "" {
		return fullText, "", hasPhoto
	}
	if utf8.RuneCountInString(fullText) <= maxCaptionRunes {
		return fullText, photoID, false
	}
	for keep := len(reviews) - 1; keep >= 0; keep-- {
		candLines, _ := appendReviews(lang, append([]string(nil), baseLines...), reviews[:keep])
		if footer != "" {
			candLines = append(candLines, footer)
		}
		candText := strings.Join(candLines, "\n")
		if utf8.RuneCountInString(candText) <= maxCaptionRunes {
			return candText, photoID, false
		}
	}
	return fullText, "", hasPhoto
}

func googleMapsURLForPlace(p domain.Place) string {
	return googleMapsSearchURL + placeSearchQuery(p)
}

func yandexMapsURLForPlace(p domain.Place) string {
	if p.YandexReviewsURL != "" {
		return p.YandexReviewsURL
	}
	if p.Point != nil {
		coords := strconv.FormatFloat(p.Point.Lon, 'f', -1, 64) + "," + strconv.FormatFloat(p.Point.Lat, 'f', -1, 64)
		params := url.Values{
			"ll":               {coords},
			"z":                {"17"},
			"whatshere[point]": {coords},
			"whatshere[zoom]":  {"17"},
		}
		return yandexMapsBaseURL + "?" + params.Encode()
	}
	return yandexMapsSearchURL + placeSearchQuery(p)
}

func placeSearchQuery(p domain.Place) string {
	return url.QueryEscape(placeQueryText(p.Name, p.Address, p.CityName))
}

func placeQueryText(items ...string) string {
	var parts []string
	for _, s := range items {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ", ")
}

func shareButton(lang domain.Lang, botUsername, kind string, id int64, shareText string) models.InlineKeyboardButton {
	if botUsername == "" {
		botUsername = defaultBotUsername
	}
	deep := fmt.Sprintf(deepLinkFormat, botUsername, kind, id)
	fullURL := shareLinkPrefix + url.QueryEscape(deep) + shareLinkTextParam + url.QueryEscape(shareText)
	return models.InlineKeyboardButton{Text: tr(lang).btnShare, URL: fullURL}
}

func appendReviews(lang domain.Lang, lines []string, reviews []domain.Review) ([]string, bool) {
	if len(reviews) == 0 {
		return lines, false
	}
	t := tr(lang)
	lines = append(lines, t.reviewsTitle)
	hasPhoto := false
	for _, r := range reviews {
		author := r.Author
		badgeSuffix := ""
		if author == "" {
			author = t.anonymousAuthor
		} else {
			badgeSuffix = formatBadgeIconsSuffix(r.Badges)
		}
		suffix := ""
		if r.PhotoFileID != "" {
			hasPhoto = true
			suffix += reviewPhotoTag
		}
		if r.Text != "" {
			suffix += fmt.Sprintf(reviewTextPart, html.EscapeString(r.Text))
		}
		lines = append(lines, fmt.Sprintf(reviewLine, html.EscapeString(author), badgeSuffix, r.Score, suffix))
	}
	return lines, hasPhoto
}

func rateSavedView(lang domain.Lang, place bool, id int64, score domain.Score) view {
	t := tr(lang)
	idStr := strconv.FormatInt(id, 10)
	text := fmt.Sprintf(t.rateSavedText, score)
	reviewPrefix, backPrefix, backLabel := "rvd:", "d:", t.btnBackDishCard
	if place {
		reviewPrefix, backPrefix, backLabel = "rvp:", "p:", t.btnBackCard
	}
	secondary := button(backLabel, backPrefix+idStr)
	if place {
		secondary = append(secondary, models.InlineKeyboardButton{Text: t.wTabDishes, CallbackData: "pd:" + idStr + ":0"})
	}
	return view{
		text:   text,
		markup: inline([]models.InlineKeyboardButton{{Text: t.btnAddReview, CallbackData: reviewPrefix + idStr, Style: btnStylePrimary}}, secondary),
	}
}

func mergeView(lang domain.Lang, source domain.Place, places []domain.Place) view {
	t := tr(lang)
	sourceID := strconv.FormatInt(source.ID, 10)
	var rows [][]models.InlineKeyboardButton
	for _, p := range places {
		if p.ID == source.ID {
			continue
		}
		displayName := p.DisplayName(lang)
		label := displayName
		if p.Rating.Count > 0 {
			label = fmt.Sprintf("%s ★%s", displayName, p.Rating.Score)
		}
		rows = append(rows, button(label, "mto:"+sourceID+":"+strconv.FormatInt(p.ID, 10)))
	}
	if len(rows) == 0 {
		return view{text: t.mergeNoTargetsText, markup: inline(button(t.btnBack, "p:"+sourceID))}
	}
	rows = append(rows, button(t.btnCancel, "p:"+sourceID))
	return view{text: fmt.Sprintf(t.askMergeTargetText, html.EscapeString(source.DisplayName(lang))), markup: inline(rows...)}
}

func duplicatePlacesView(lang domain.Lang, name string, city domain.City, address string, candidates []domain.Place, draftID string) view {
	t := tr(lang)
	displayInput := domain.Place{Name: name}.DisplayName(lang)
	lines := []string{fmt.Sprintf(t.publishPlaceText, html.EscapeString(displayInput), html.EscapeString(city.Name))}
	if address != "" {
		lines = append(lines, html.EscapeString(address))
	}
	if len(candidates) > 0 {
		lines = append(lines, "", fmt.Sprintf(t.duplicatePlacesText, html.EscapeString(displayInput)), "")
	}
	var rows [][]models.InlineKeyboardButton
	for i, p := range candidates {
		displayCandidate := p.DisplayName(lang)
		line := fmt.Sprintf(t.placeLineUnrated, i+1, html.EscapeString(displayCandidate))
		if p.Rating.Count > 0 {
			line = fmt.Sprintf(placeLineRated, i+1, html.EscapeString(displayCandidate), ratingBadge(lang, p.Rating))
		}
		if p.Distance > 0 {
			line += fmt.Sprintf(distanceSuffix, distance(lang, p.Distance))
		}
		if p.NeedsShawarmaConfirmation() {
			line += listSubSep + t.osmShawarmaUncertain
		}
		lines = append(lines, line)
		btn := models.InlineKeyboardButton{
			Text:         fmt.Sprintf(t.btnDupMatchPrefix, displayCandidate),
			CallbackData: "dupopen:" + strconv.FormatInt(p.ID, 10),
		}
		if len(candidates) == 1 {
			btn.Style = btnStylePrimary
		}
		rows = append(rows, []models.InlineKeyboardButton{btn})
	}
	rows = append(rows, button(t.btnPublishPlace, "apf:"+draftID))
	rows = append(rows, button(t.btnCancel, "x"))
	return view{text: strings.Join(lines, "\n"), markup: inline(rows...)}
}

func duplicateDishView(lang domain.Lang, d domain.Dish) view {
	t := tr(lang)
	openBtn := models.InlineKeyboardButton{
		Text:         btnDishPrefix + dishSummary(d),
		CallbackData: "dupd:" + strconv.FormatInt(d.ID, 10),
		Style:        btnStylePrimary,
	}
	return view{
		text:   fmt.Sprintf(t.duplicateDishText, html.EscapeString(d.Name)),
		markup: inline([]models.InlineKeyboardButton{openBtn}, button(t.btnCancel, "x")),
	}
}

func validationReason(lang domain.Lang, err error) string {
	t := tr(lang)
	switch {
	case errors.Is(err, domain.ErrScoreRange):
		return t.errScoreRange
	case errors.Is(err, domain.ErrPriceFormat):
		return t.errPriceFormat
	case errors.Is(err, domain.ErrNameEmpty):
		return t.errNameEmpty
	case errors.Is(err, domain.ErrNameTooLong):
		return t.errNameTooLong
	case errors.Is(err, domain.ErrAddressTooLong):
		return t.errAddressTooLong
	case errors.Is(err, domain.ErrQueryTooLong):
		return t.errQueryTooLong
	case errors.Is(err, domain.ErrDuplicateDish):
		return t.errDuplicateDish
	case errors.Is(err, domain.ErrReviewEmpty):
		return t.errReviewEmpty
	case errors.Is(err, domain.ErrReviewTooLong):
		return t.errReviewTooLong
	case errors.Is(err, domain.ErrInvalidPhoto):
		return t.errInvalidPhoto
	case errors.Is(err, domain.ErrMergeSamePlace):
		return t.errMergeSamePlace
	case errors.Is(err, domain.ErrInvalidReport):
		return t.errInvalidReport
	case errors.Is(err, domain.ErrYandexReviewsURL):
		return t.errYandexReviewsURL
	default:
		return t.invalidInputText
	}
}

const maxCompareSteps = 3

func starRatingRow(prefix string, id int64, myScore domain.Score) []models.InlineKeyboardButton {
	data := prefix + ":" + strconv.FormatInt(id, 10) + ":"
	stars := make([]models.InlineKeyboardButton, 0, 5)
	for n := 1; n <= 5; n++ {
		btn := models.InlineKeyboardButton{
			Text:         fmt.Sprintf(btnRateStarFmt, n),
			CallbackData: data + strconv.Itoa(n),
		}
		if myScore == domain.Score(n*10) {
			btn.Style = btnStylePrimary
		}
		stars = append(stars, btn)
	}
	return stars
}

func rateView(lang domain.Lang, name, kind string, id int64, myScore domain.Score, canCompare bool) view {
	t := tr(lang)
	idStr := strconv.FormatInt(id, 10)
	stars := starRatingRow("s"+kind, id, myScore)
	var extraRows [][]models.InlineKeyboardButton
	if canCompare && kind == "p" {
		cmpData := fmt.Sprintf("rcm:%s:%d:%d:0", idStr, domain.MinScore, domain.MaxScore)
		extraRows = append(extraRows, button(t.btnCompareWithMine, cmpData))
	}
	backPrefix, backLabel := "d:", t.btnBackDishCard
	if kind == "p" {
		backPrefix, backLabel = "p:", t.btnBackCard
	}
	extraRows = append(extraRows, button(backLabel, backPrefix+idStr))
	rows := make([][]models.InlineKeyboardButton, 0, 1+len(extraRows))
	rows = append(rows, stars)
	rows = append(rows, extraRows...)
	text := fmt.Sprintf(t.askRateText, html.EscapeString(name))
	if myScore > 0 {
		text += "\n\n" + fmt.Sprintf(t.myScoreLine, myScore)
	}
	return view{
		text:         text,
		markup:       inline(rows...),
		widgetMarkup: inline(extraRows...),
		widget:       rateWidget(lang, name, kind, id, myScore),
	}
}

func rateCompareStepView(lang domain.Lang, placeID int64, placeName string, pivot domain.UserRating, low, high domain.Score, step int) view {
	t := tr(lang)
	idStr := strconv.FormatInt(placeID, 10)
	betterLow := min(high, pivot.Score+1)
	betterStep := step + 1
	if pivot.Score >= high || betterLow >= high {
		betterStep = maxCompareSteps
	}
	worseHigh := max(low, pivot.Score-1)
	worseStep := step + 1
	if pivot.Score <= low || low >= worseHigh {
		worseStep = maxCompareSteps
	}
	betterData := fmt.Sprintf("rcm:%s:%d:%d:%d", idStr, betterLow, high, betterStep)
	sameData := fmt.Sprintf("rps:%s:%d", idStr, pivot.Score)
	worseData := fmt.Sprintf("rcm:%s:%d:%d:%d", idStr, low, worseHigh, worseStep)
	return view{
		text: fmt.Sprintf(t.rateCompareAskText, html.EscapeString(placeName), html.EscapeString(pivot.DisplayName(lang)), html.EscapeString(pivot.Context), pivot.Score),
		markup: inline(
			button(t.btnCompareBetter, betterData),
			button(fmt.Sprintf(t.btnCompareSameFmt, pivot.Score), sameData),
			button(t.btnCompareWorse, worseData),
			button(t.btnBackNormalRate, "rp:"+idStr),
		),
	}
}

func rateCompareResultView(lang domain.Lang, placeID int64, placeName string, low, high domain.Score) view {
	t := tr(lang)
	idStr := strconv.FormatInt(placeID, 10)
	mid := (low + high) / 2
	rows := [][]models.InlineKeyboardButton{{
		{Text: fmt.Sprintf(t.btnSaveComparedScoreFmt, mid), CallbackData: fmt.Sprintf("rps:%s:%d", idStr, mid), Style: btnStylePrimary},
	}}
	var neighbors []models.InlineKeyboardButton
	if mid > domain.MinScore {
		neighbors = append(neighbors, models.InlineKeyboardButton{
			Text:         fmt.Sprintf(btnScoreMinusFmt, mid-1),
			CallbackData: fmt.Sprintf("rps:%s:%d", idStr, mid-1),
		})
	}
	if mid < domain.MaxScore {
		neighbors = append(neighbors, models.InlineKeyboardButton{
			Text:         fmt.Sprintf(btnScorePlusFmt, mid+1),
			CallbackData: fmt.Sprintf("rps:%s:%d", idStr, mid+1),
		})
	}
	if len(neighbors) > 0 {
		rows = append(rows, neighbors)
	}
	rows = append(rows, button(t.btnBackNormalRate, "rp:"+idStr))
	return view{
		text:   fmt.Sprintf(t.rateCompareResultText, html.EscapeString(placeName), mid),
		markup: inline(rows...),
	}
}

func ratingBadge(lang domain.Lang, r domain.Rating) string {
	if r.Count < catalog.MinTrustedRatings {
		return fmt.Sprintf(ratingBadgeFewFmt, r.Score, r.Count, tr(lang).fewRatings)
	}
	return fmt.Sprintf(ratingBadgeFmt, r.Score, r.Count)
}

func dishSummary(d domain.Dish) string {
	s := d.Name
	if d.Price != nil {
		s += dishPriceSep + d.Price.String()
	}
	if d.Rating.Count > 0 {
		s += listSubSep + fmt.Sprintf(ratingBadgeFmt, d.Rating.Score, d.Rating.Count)
	}
	return s
}

func dishLineSummary(lang domain.Lang, d domain.Dish) string {
	s := d.Name
	if d.Price != nil {
		s += dishPriceSep + d.Price.String()
	}
	if d.Rating.Count > 0 {
		s += listSubSep + ratingBadge(lang, d.Rating)
	}
	return s
}

func osmPlaceStatus(lang domain.Lang, p domain.Place) string {
	t := tr(lang)
	if p.NeedsShawarmaConfirmation() {
		return t.osmShawarmaUncertain
	}
	if p.OSMID > 0 && p.FirstRatedAt != nil {
		return fmt.Sprintf(t.osmFirstRatingFmt, p.FirstRatedAt.UTC().Format(fallbackDateLayout))
	}
	return ""
}

func ratingText(lang domain.Lang, r domain.Rating, lastAt *time.Time) string {
	t := tr(lang)
	if r.Count == 0 {
		return t.unratedLine
	}
	s := fmt.Sprintf(ratingLine, r.Score, r.Count, plural(lang, r.Count, t.ratingWords))
	if lastAt != nil && !lastAt.IsZero() {
		s += fmt.Sprintf(t.lastRatedSuffix, lastAt.Unix(), lastAt.UTC().Format(fallbackDateLayout))
	}
	return s
}

func distance(lang domain.Lang, m int) string {
	t := tr(lang)
	if m < 1000 {
		return fmt.Sprintf(t.metersText, m)
	}
	return fmt.Sprintf(t.kilometersText, m/1000, m%1000/100)
}

func plural(lang domain.Lang, n int, words [3]string) string {
	if lang != "" && lang != domain.LangRU {
		if n == 1 {
			return words[0]
		}
		return words[1]
	}
	switch {
	case n%10 == 1 && n%100 != 11:
		return words[0]
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return words[1]
	default:
		return words[2]
	}
}
