package telegram

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot/models"
)

type view struct {
	text   string
	markup models.ReplyMarkup
}

func statsView(stats domain.UserStats) view {
	var text strings.Builder
	fmt.Fprintf(&text, statsText, stats.Total, stats.New7, stats.PreviousNew7,
		stats.ActiveToday, stats.Active7, stats.PreviousActive7, stats.Places7, stats.Dishes7, stats.Ratings7)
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

func mainMenu() *models.ReplyKeyboardMarkup {
	return &models.ReplyKeyboardMarkup{
		Keyboard: [][]models.KeyboardButton{
			{{Text: btnNearby, RequestLocation: true}},
			{{Text: btnCities}, {Text: btnAdd}},
		},
		ResizeKeyboard: true,
		IsPersistent:   true,
	}
}

func inline(rows ...[]models.InlineKeyboardButton) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func button(text, data string) []models.InlineKeyboardButton {
	return []models.InlineKeyboardButton{{Text: text, CallbackData: data}}
}

func cancelKeyboard() *models.InlineKeyboardMarkup { return inline(button(btnCancel, "x")) }

func placeList(title string, places []domain.Place, withDistance bool) (string, [][]models.InlineKeyboardButton) {
	lines := []string{title, ""}
	var rows [][]models.InlineKeyboardButton
	for i, p := range places {
		line := fmt.Sprintf(placeLineUnrated, i+1, html.EscapeString(p.Name))
		label := p.Name
		if p.Rating.Count > 0 {
			line = fmt.Sprintf(placeLineRated, i+1, html.EscapeString(p.Name), p.Rating.Score, p.Rating.Count)
			label = fmt.Sprintf("%s ★%s", p.Name, p.Rating.Score)
		}
		if withDistance {
			line += fmt.Sprintf(distanceSuffix, distance(p.Distance))
		}
		lines = append(lines, line)
		rows = append(rows, button(label, "p:"+strconv.FormatInt(p.ID, 10)))
	}
	return strings.Join(lines, "\n"), rows
}

func nearbyView(places []domain.Place, city string) view {
	if len(places) == 0 {
		text := nearbyEmpty
		if city != "" {
			text = fmt.Sprintf(nearbyEmptyCity, html.EscapeString(city))
		}
		return view{text, inline(button(btnAddHere, "ah"))}
	}
	text, rows := placeList(nearbyTitle, places, true)
	return view{text, inline(append(rows, button(btnAddHere, "ah"))...)}
}

func citiesView(cities []domain.CityStat) view {
	if len(cities) == 0 {
		return view{citiesEmpty, nil}
	}
	var rows [][]models.InlineKeyboardButton
	for _, c := range cities {
		label := c.Name + " · " + cityNoPlaces
		switch {
		case c.Rating.Count > 0:
			label = fmt.Sprintf("%s · %d %s · ★%s", c.Name, c.Places, plural(c.Places, placeWords), c.Rating.Score)
		case c.Places > 0:
			label = fmt.Sprintf("%s · %d %s · %s", c.Name, c.Places, plural(c.Places, placeWords), noRatings)
		}
		rows = append(rows, button(label, "c:"+strconv.FormatInt(c.ID, 10)))
	}
	return view{citiesTitle, inline(rows...)}
}

func cityView(c domain.City, places []domain.Place) view {
	if len(places) == 0 {
		return view{fmt.Sprintf(cityEmpty, html.EscapeString(c.Name)), inline(button(btnAdd, "ap"), button(btnAllCities, "cities"))}
	}
	text, rows := placeList(fmt.Sprintf(cityTitle, html.EscapeString(c.Name)), places, false)
	return view{text, inline(append(rows, button(btnAllCities, "cities"))...)}
}

func placeView(p domain.Place, dishes []domain.Dish, admin bool) view {
	where := p.CityName
	if p.Address != "" {
		where += ", " + p.Address
	}
	lines := []string{
		fmt.Sprintf(placeCardTitle, html.EscapeString(p.Name)),
		fmt.Sprintf(placeCardWhere, html.EscapeString(where)),
		ratingText(p.Rating),
	}
	id := strconv.FormatInt(p.ID, 10)
	rows := [][]models.InlineKeyboardButton{{
		{Text: btnRate, CallbackData: "rp:" + id},
		{Text: btnAddDish, CallbackData: "ad:" + id},
	}}
	if len(dishes) == 0 {
		lines = append(lines, dishesEmpty)
	} else {
		lines = append(lines, dishesTitle)
	}
	for _, d := range dishes {
		lines = append(lines, fmt.Sprintf(dishLine, html.EscapeString(dishSummary(d))))
		rows = append(rows, button("🍽 "+dishSummary(d), "d:"+strconv.FormatInt(d.ID, 10)))
	}
	if p.Point != nil {
		url := fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", p.Point.Lat, p.Point.Lon)
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: btnMap, URL: url},
			{Text: btnReport, CallbackData: "fgp:" + id},
		})
	} else {
		rows = append(rows, button(btnReport, "fgp:"+id))
	}
	if admin {
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: btnHide, CallbackData: "hp:" + id},
			{Text: btnMerge, CallbackData: "mp:" + id},
		})
	}
	return view{strings.Join(lines, "\n"), inline(rows...)}
}

func dishView(d domain.Dish, admin bool) view {
	title := d.Name
	if d.Price != nil {
		title += " — " + d.Price.String()
	}
	text := strings.Join([]string{
		fmt.Sprintf(dishCardTitle, html.EscapeString(title)),
		fmt.Sprintf(dishCardPlace, html.EscapeString(d.PlaceName)),
		ratingText(d.Rating),
	}, "\n")
	id := strconv.FormatInt(d.ID, 10)
	rows := [][]models.InlineKeyboardButton{
		{
			{Text: btnRate, CallbackData: "rd:" + id},
			{Text: btnReport, CallbackData: "fgd:" + id},
		},
		button(btnBack, "p:"+strconv.FormatInt(d.PlaceID, 10)),
	}
	if admin {
		rows = append(rows, button(btnHide, "hd:"+id))
	}
	return view{text, inline(rows...)}
}

func mergeView(source domain.Place, places []domain.Place) view {
	sourceID := strconv.FormatInt(source.ID, 10)
	var rows [][]models.InlineKeyboardButton
	for _, p := range places {
		if p.ID == source.ID {
			continue
		}
		label := p.Name
		if p.Rating.Count > 0 {
			label = fmt.Sprintf("%s ★%s", p.Name, p.Rating.Score)
		}
		rows = append(rows, button(label, "mto:"+sourceID+":"+strconv.FormatInt(p.ID, 10)))
	}
	if len(rows) == 0 {
		return view{mergeNoTargetsText, inline(button(btnBack, "p:"+sourceID))}
	}
	rows = append(rows, button(btnCancel, "p:"+sourceID))
	return view{fmt.Sprintf(askMergeTargetText, html.EscapeString(source.Name)), inline(rows...)}
}

func rateView(name, kind string, id int64) view {
	data := "s" + kind + ":" + strconv.FormatInt(id, 10) + ":"
	stars := make([]models.InlineKeyboardButton, 0, 5)
	for n := 1; n <= 5; n++ {
		stars = append(stars, models.InlineKeyboardButton{Text: "★" + strconv.Itoa(n), CallbackData: data + strconv.Itoa(n)})
	}
	return view{fmt.Sprintf(askRateText, html.EscapeString(name)), inline(stars, button(btnCancel, "x"))}
}

func dishSummary(d domain.Dish) string {
	s := d.Name
	if d.Price != nil {
		s += " — " + d.Price.String()
	}
	if d.Rating.Count > 0 {
		s += fmt.Sprintf(" · ★%s (%d)", d.Rating.Score, d.Rating.Count)
	}
	return s
}

func ratingText(r domain.Rating) string {
	if r.Count == 0 {
		return unratedLine
	}
	return fmt.Sprintf(ratingLine, r.Score, r.Count, plural(r.Count, ratingWords))
}

func distance(m int) string {
	if m < 1000 {
		return fmt.Sprintf(metersText, m)
	}
	return fmt.Sprintf(kilometersText, m/1000, m%1000/100)
}

func plural(n int, words [3]string) string {
	switch {
	case n%10 == 1 && n%100 != 11:
		return words[0]
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return words[1]
	default:
		return words[2]
	}
}
