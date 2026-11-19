package telegram

import (
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot/models"
)

func TestPlural(t *testing.T) {
	tests := map[int]string{1: "оценка", 2: "оценки", 5: "оценок", 11: "оценок", 12: "оценок", 21: "оценка", 22: "оценки", 111: "оценок"}
	for n, want := range tests {
		if got := plural(domain.LangRU, n, tr(domain.LangRU).ratingWords); got != want {
			t.Errorf("plural(%d) = %q, want %q", n, got, want)
		}
	}
	if got := plural(domain.LangEN, 21, tr(domain.LangEN).placeWords); got != "places" {
		t.Errorf("plural EN(21) = %q, want places", got)
	}
}

func TestDistance(t *testing.T) {
	tests := map[int]string{0: "0 м", 350: "350 м", 1000: "1.0 км", 1250: "1.2 км", 2999: "2.9 км"}
	for m, want := range tests {
		if got := distance(domain.LangRU, m); got != want {
			t.Errorf("distance(%d) = %q, want %q", m, got, want)
		}
	}
}

func TestOSMPlaceStatusInListsAndCard(t *testing.T) {
	lang := domain.LangRU
	p := domain.Place{ID: 1, OSMID: 9, Name: "Kebab", CityName: "Тбилиси"}
	items := []domain.Place{p}
	warning := "Неизвестно, есть ли шаурма в меню"
	list, _ := placeList(lang, "", items, true)
	for _, got := range []string{
		list,
		savedPlacesView(lang, items).text,
		searchViews(lang, p.Name, items, nil)[0].text,
		inlinePlaceResult(lang, "shavometrbot", p).Description,
		placeView(lang, "shavometrbot", p, nil, 0, false, false, false).text,
		cityListWidget(lang, domain.City{ID: 1}, items, 1).list.caption(list),
	} {
		if !strings.Contains(got, warning) {
			t.Errorf("нет пометки в %q", got)
		}
	}

	ratedAt := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	p.FirstRatedAt = &ratedAt
	p.Rating = domain.Rating{Score: 40, Count: 1}
	card := placeView(lang, "shavometrbot", p, nil, 0, false, false, false).text
	if !strings.Contains(card, "Первая оценка: 14.11.2026") || strings.Contains(card, warning) {
		t.Errorf("карточка после первой оценки: %q", card)
	}
	wantLicense := `<a href="https://www.openstreetmap.org/copyright">OpenStreetMap contributors</a>, ODbL`
	inlineText := inlinePlaceResult(lang, "shavometrbot", p).InputMessageContent.(*models.InputTextMessageContent).MessageText
	if !strings.Contains(card, wantLicense) || !strings.Contains(inlineText, wantLicense) {
		t.Errorf("нет ссылки на лицензию ODbL в карточке или инлайн-выдаче: card=%q inline=%q", card, inlineText)
	}
	manualInline := inlinePlaceResult(lang, "shavometrbot", domain.Place{ID: 2, Name: "Ручная", CityName: "Тбилиси"}).InputMessageContent.(*models.InputTextMessageContent).MessageText
	if strings.Contains(manualInline, "OpenStreetMap") {
		t.Errorf("в ручной карточке не должно быть атрибуции OSM: %q", manualInline)
	}
}

func TestPlaceViewEscapesUserText(t *testing.T) {
	ratedAt := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	v := placeView(domain.LangRU, "shavometrbot", domain.Place{
		ID:          1,
		CityName:    "Москва",
		Name:        "<b>Ашот</b> & Co",
		Rating:      domain.Rating{Score: 44, Count: 2},
		LastRatedAt: &ratedAt,
		PioneerName: "<b>Костя</b>",
	}, nil, 0, false, false, false)
	if strings.Contains(v.text, "<b>Ашот</b>") || !strings.Contains(v.text, "&lt;b&gt;Ашот&lt;/b&gt; &amp; Co") || !strings.Contains(v.text, "Первооткрыватель: <b>&lt;b&gt;Костя&lt;/b&gt;</b>") {
		t.Errorf("текст или имя первооткрывателя не экранированы: %s", v.text)
	}
	wantFreshness := `последняя <tg-time unix="1794571200" format="d">13.11.2026</tg-time>`
	if !strings.Contains(v.text, "★ <b>4.4</b> · 2 оценки · "+wantFreshness) {
		t.Errorf("нет рейтинга или свежести: %s", v.text)
	}
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 4 || len(rows[0]) != 1 || rows[0][0].Style != "primary" || rows[1][0].CallbackData != "sv:1" ||
		rows[1][1].CallbackData != "ad:1" || rows[2][0].Text != tr(domain.LangRU).btnGoogleReviews ||
		rows[3][1].CallbackData != "fgp:1" {
		t.Fatalf("неожиданные кнопки для обычного пользователя: %+v", rows)
	}
	adminView := placeView(domain.LangRU, "shavometrbot", domain.Place{
		ID:       1,
		CityName: "Москва",
		Name:     "Шаурма",
		Point:    &domain.Point{Lat: 55.75, Lon: 37.62},
		Reviews:  []domain.Review{{UserID: 7, Author: "Костя", Score: 48, Text: "Отлично", PhotoFileID: "ph1"}},
	}, nil, 48, true, true, false)
	if !strings.Contains(adminView.text, "Моя оценка: <b>4.8</b>") {
		t.Fatalf("ожидался показ своей оценки в карточке заведения: %s", adminView.text)
	}
	adminRows := adminView.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(adminRows[0]) != 1 || adminRows[0][0].Text != tr(domain.LangRU).btnChangeRating {
		t.Fatalf("ожидалась кнопка изменения оценки: %+v", adminRows[0])
	}
	if adminView.photo != "ph1" || len(adminRows) != 7 || len(adminRows[2]) != 1 || adminRows[2][0].CallbackData != "loc:1" ||
		adminRows[1][0].Text != tr(domain.LangRU).btnSavedPlace ||
		adminRows[3][0].CallbackData != "rvp:1" || adminRows[3][1].CallbackData != "xpask:1" ||
		len(adminRows[6]) != 1 || adminRows[6][0].CallbackData != "modp:1" {
		t.Fatalf("нет обложки фото, закладки, карты или модерации для администратора: photo=%q rows=%+v", adminView.photo, adminRows)
	}
}

func TestPlaceViewPhotoCaptionShrinksReviewsNotDishes(t *testing.T) {
	longReview := strings.Repeat("очень вкусная шаурма ", 15)
	v := placeView(domain.LangRU, "shavometrbot", domain.Place{
		ID:       1,
		CityName: "Тбилиси",
		Name:     "Шаурма №1",
		Reviews: []domain.Review{
			{UserID: 1, Author: "А", Score: 50, Text: longReview, PhotoFileID: "cover_id"},
			{UserID: 2, Author: "Б", Score: 48, Text: longReview},
			{UserID: 3, Author: "В", Score: 47, Text: longReview},
		},
	}, []domain.Dish{
		{ID: 10, PlaceID: 1, Name: "Фирменная с сыром"},
	}, 0, false, false, false)
	if v.photo != "cover_id" || utf8.RuneCountInString(v.text) > maxCaptionRunes {
		t.Fatalf("ожидалась обложка фото с подписью <= 1024 символов: photo=%q len=%d", v.photo, utf8.RuneCountInString(v.text))
	}
	if !strings.Contains(v.text, "Фирменная с сыром") {
		t.Fatalf("блюдо было удалено при сокращении подписи: %s", v.text)
	}
}

func TestMergeViewExcludesSourcePlace(t *testing.T) {
	source := domain.Place{ID: 2, Name: "Shaurma 3"}
	v := mergeView(domain.LangRU, source, []domain.Place{
		{ID: 1, Name: "Шаурма №1", Rating: domain.Rating{Score: 46, Count: 5}},
		source,
	})
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 2 || rows[0][0].CallbackData != "mto:2:1" || rows[1][0].CallbackData != "p:2" {
		t.Fatalf("неожиданная клавиатура объединения: %+v", rows)
	}
}

func TestCitiesViewShowsEmptyCities(t *testing.T) {
	v := citiesView(domain.LangRU, []domain.CityStat{
		{City: domain.City{ID: 1, Name: "Москва"}, Places: 12},
		{City: domain.City{ID: 2, Name: "Тбилиси"}, Places: 3},
		{City: domain.City{ID: 3, Name: "Ереван"}},
	}, 0, 3, false)
	if strings.Contains(v.text, "скобках") || !strings.Contains(v.text, "На кнопке — число заведений") {
		t.Fatalf("некорректная подпись списка городов: %s", v.text)
	}
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	want := []string{"Москва · 12 мест", "Тбилиси · 3 места", "Ереван · пока нет заведений"}
	for i, w := range want {
		if rows[i][0].Text != w {
			t.Errorf("строка %d = %q, want %q", i, rows[i][0].Text, w)
		}
	}
}

func TestCitiesViewPages(t *testing.T) {
	cities := []domain.CityStat{{City: domain.City{ID: 1, Name: "Москва"}}}
	for _, tt := range []struct {
		name  string
		page  int
		total int
		pick  bool
		want  []string
	}{
		{name: "все на одной странице", page: 0, total: 20},
		{name: "первая из двух", page: 0, total: 23, want: []string{"cp:1"}},
		{name: "последняя", page: 1, total: 23, want: []string{"cp:0"}},
		{name: "средняя", page: 1, total: 45, want: []string{"cp:0", "cp:2"}},
		{name: "выбор своего города", page: 1, total: 45, pick: true, want: []string{"cu:0", "cu:2"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rows := citiesView(domain.LangRU, cities, tt.page, tt.total, tt.pick).markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			var got []string
			if len(rows) > 1 {
				for _, btn := range rows[len(rows)-1] {
					got = append(got, btn.CallbackData)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("навигация %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLangViewAndMenu(t *testing.T) {
	v := langView(domain.LangKA, false)
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 1 || len(rows[0]) != 3 || rows[0][2].CallbackData != "lang:ka" {
		t.Fatalf("неожиданная клавиатура языка: %+v", rows)
	}
	pv := langView(domain.LangEN, true)
	pRows := pv.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(pRows) != 1 || pRows[0][0].CallbackData != "lang:ru:p" {
		t.Fatalf("ожидалась пометка профиля в выборе языка: %+v", pRows)
	}
	menu := mainMenu(domain.LangEN)
	pmenu := profileView(domain.LangEN, domain.AuthorProfile{}, false).markup.(*models.ReplyKeyboardMarkup)
	if len(menu.Keyboard) != 2 || len(menu.Keyboard[0]) != 1 || !isNearbyButton(menu.Keyboard[0][0].Text) || !menu.Keyboard[0][0].RequestLocation || !isProfileButton(menu.Keyboard[1][1].Text) || len(pmenu.Keyboard) != 2 || !isLangButton(pmenu.Keyboard[0][1].Text) || menu.InputFieldPlaceholder == "" {
		t.Fatalf("нет входа в профиль, выбора языка в профиле или подсказки поиска: %+v / %+v", menu, pmenu)
	}
}

func TestMainMenuFor(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		msg := tr(lang)
		withNearby := mainMenuFor(lang, true)
		if len(withNearby.Keyboard) != 2 || len(withNearby.Keyboard[0]) != 1 ||
			withNearby.Keyboard[0][0].Text != msg.btnNearby || !withNearby.Keyboard[0][0].RequestLocation ||
			len(withNearby.Keyboard[1]) != 2 || withNearby.Keyboard[1][0].Text != msg.btnAdd || withNearby.Keyboard[1][1].Text != msg.btnProfile ||
			!withNearby.ResizeKeyboard || !withNearby.IsPersistent || withNearby.InputFieldPlaceholder == "" {
			t.Fatalf("%s: неожиданное меню с кнопкой рядом: %+v", lang, withNearby)
		}

		withoutNearby := mainMenuFor(lang, false)
		if len(withoutNearby.Keyboard) != 1 || len(withoutNearby.Keyboard[0]) != 2 ||
			withoutNearby.Keyboard[0][0].Text != msg.btnAdd || withoutNearby.Keyboard[0][1].Text != msg.btnProfile ||
			!withoutNearby.ResizeKeyboard || !withoutNearby.IsPersistent || withoutNearby.InputFieldPlaceholder == "" {
			t.Fatalf("%s: неожиданное меню без кнопки рядом: %+v", lang, withoutNearby)
		}
	}
}

func TestSearchView(t *testing.T) {
	empty := searchViews(domain.LangRU, "<b>Мимино</b>", nil, nil)[0]
	if strings.Contains(empty.text, "<b>Мимино</b>") || !strings.Contains(empty.text, "&lt;b&gt;Мимино&lt;/b&gt;") {
		t.Fatalf("запрос не экранирован: %s", empty.text)
	}
	emptyRows := empty.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(emptyRows) != 1 || emptyRows[0][0].CallbackData != "ap" {
		t.Fatalf("неожиданные кнопки пустого поиска: %+v", emptyRows)
	}

	found := searchViews(domain.LangKA, "შაურმა", []domain.Place{
		{ID: 5, Name: "გლდანის შაურმა", CityName: "თბილისი", Rating: domain.Rating{Score: 48, Count: 12}},
	}, []domain.Dish{
		{ID: 9, PlaceID: 5, PlaceName: "გლდანის შაურმა", CityName: "თბილისი", Name: "საფირმო შაურმა"},
	})[0]
	rows := found.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 2 || rows[0][0].CallbackData != "p:5" || rows[1][0].CallbackData != "d:9" {
		t.Fatalf("неожиданные кнопки результатов поиска: %+v", rows)
	}
}

func TestNearbyViewExtendedAndUnratedHint(t *testing.T) {
	ref := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	v := nearbyView(domain.LangRU, ref, []domain.Place{
		{ID: 1, Name: "OSM Шаурма", Distance: 4200},
	}, 1, true, false)
	if !strings.Contains(v.text, "ближайшие в 10 км") || !strings.Contains(v.text, "Рядом 1 место без оценок") || !strings.Contains(v.text, "Поставь первую оценку") {
		t.Fatalf("нет заголовка 10 км, числа мест без оценок или призыва к первой оценке: %s", v.text)
	}
	if v.widget == nil || v.widget.list == nil || v.widget.list.mode != "nx" {
		t.Fatalf("ожидался виджет расширенного списка рядом: %+v", v.widget)
	}
	compact := nearbyView(domain.LangRU, ref, []domain.Place{
		{ID: 1, Name: "OSM Шаурма", Distance: 4200},
	}, 1, true, true)
	if strings.Contains(compact.text, "OSM Шаурма") || !strings.Contains(compact.text, "Найдено 1 место") || !strings.Contains(compact.text, "Рядом 1 место без оценок") {
		t.Fatalf("компактная выдача должна содержать сводку без развёрнутого списка: %s", compact.text)
	}
	mixed := nearbyView(domain.LangRU, ref, []domain.Place{
		{ID: 1, Name: "Оценённая", Distance: 300, Rating: domain.Rating{Score: 47, Count: 5}},
		{ID: 2, Name: "OSM 1", Distance: 400},
		{ID: 3, Name: "OSM 2", Distance: 500},
	}, 3, false, false)
	if !strings.Contains(mixed.text, "Рядом 2 места без оценок") {
		t.Fatalf("ожидался счётчик 2 мест без оценок рядом: %s", mixed.text)
	}
	rated := nearbyView(domain.LangRU, ref, []domain.Place{
		{ID: 1, Name: "Оценённая", Distance: 400, Rating: domain.Rating{Score: 47, Count: 3}},
	}, 1, false, false)
	if strings.Contains(rated.text, "Поставь первую оценку") || strings.Contains(rated.text, "мало оценок") {
		t.Fatalf("призыв к первой оценке или пометка мало оценок не должны показываться при 3 оценках: %s", rated.text)
	}
}

func TestCityNavigationRows(t *testing.T) {
	city := domain.City{ID: 1, Name: "Тбилиси"}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		for _, compact := range []bool{false, true} {
			v := cityView(lang, "shavometrbot", city, []domain.Place{{ID: 1, Name: "Шаурма"}}, 1, compact)
			for _, markup := range []models.ReplyMarkup{v.markup, v.widgetMarkup} {
				for _, row := range markup.(*models.InlineKeyboardMarkup).InlineKeyboard {
					for _, btn := range row {
						if btn.CallbackData == "cities" {
							t.Fatalf("%s: в «Лучших» не нужна кнопка другого города: %v", lang, row)
						}
					}
				}
			}
		}
	}
}

func TestFewRatingsLabelInLists(t *testing.T) {
	city := cityView(domain.LangRU, "shavometrbot", domain.City{ID: 1, Name: "Тбилиси"}, []domain.Place{
		{ID: 1, Name: "Проверенная", Rating: domain.Rating{Score: 46, Count: 5}},
		{ID: 2, Name: "Новичок", Rating: domain.Rating{Score: 50, Count: 1}},
		{ID: 3, Name: "Без оценок"},
	}, 3, false)
	if !strings.Contains(city.text, "1. Проверенная — ★4.6 (5)\n") {
		t.Fatalf("для >=3 оценок не должно быть пометки мало оценок: %s", city.text)
	}
	if !strings.Contains(city.text, "2. Новичок — ★5.0 (1 · мало оценок)\n") {
		t.Fatalf("для 1 оценки ожидалась пометка мало оценок: %s", city.text)
	}
	if !strings.Contains(city.text, "3. Без оценок — пока без оценок") {
		t.Fatalf("для 0 оценок ожидалась пометка пока без оценок: %s", city.text)
	}

	found := searchViews(domain.LangEN, "shawarma", []domain.Place{
		{ID: 2, Name: "New Spot", CityName: "Tbilisi", Rating: domain.Rating{Score: 50, Count: 2}},
	}, []domain.Dish{
		{ID: 7, PlaceID: 2, PlaceName: "New Spot", CityName: "Tbilisi", Name: "Cheese", Rating: domain.Rating{Score: 49, Count: 1}},
	})[0]
	if !strings.Contains(found.text, "★5.0 (2 · few ratings)") || !strings.Contains(found.text, "★4.9 (1 · few ratings)") {
		t.Fatalf("в поиске EN ожидалась пометка few ratings: %s", found.text)
	}
	searchRows := found.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if strings.Contains(searchRows[1][0].Text, "few ratings") {
		t.Fatalf("кнопка блюда должна оставаться компактной без пометки: %q", searchRows[1][0].Text)
	}

	inlinePlace := inlinePlaceResult(domain.LangKA, "shavometrbot", domain.Place{
		ID: 2, Name: "ახალი", CityName: "თბილისი", Rating: domain.Rating{Score: 50, Count: 1},
	})
	if !strings.Contains(inlinePlace.Description, "★5.0 (1 · ცოტა შეფასება)") {
		t.Fatalf("в описании инлайн-выдачи KA ожидалась пометка ცოტა შეფასება: %s", inlinePlace.Description)
	}
}

func TestRateSavedViewOffersReviewAndKeepsDishAccess(t *testing.T) {
	v := rateSavedView(domain.LangRU, true, 5, 47)
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 2 || len(rows[0]) != 1 || rows[0][0].CallbackData != "rvp:5" || rows[0][0].Style != "primary" ||
		rows[1][0].CallbackData != "p:5" || rows[1][1].CallbackData != "pd:5:0" {
		t.Fatalf("неожиданная клавиатура после оценки заведения: %+v", rows)
	}

	dv := rateSavedView(domain.LangEN, false, 11, 49)
	dRows := dv.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(dRows) != 2 || dRows[0][0].CallbackData != "rvd:11" || dRows[1][0].CallbackData != "d:11" {
		t.Fatalf("неожиданная клавиатура после оценки блюда: %+v", dRows)
	}
}

func TestModerationButtonsAndCoverPhotoThreshold(t *testing.T) {
	place := domain.Place{
		ID:       3,
		CityName: "Тбилиси",
		Name:     "Шаурма №3",
		Reviews: []domain.Review{
			{UserID: 11, Author: "Гость", Score: 10, Text: "Плохо", PhotoFileID: "bad_photo"},
			{UserID: 12, Author: "Костя", Score: 39, Text: "Средне", PhotoFileID: "meh_photo"},
		},
	}
	lowScoreCard := placeView(domain.LangRU, "shavometrbot", place, nil, 0, false, true, false)
	if lowScoreCard.photo != "" {
		t.Fatalf("фото с оценкой ниже 4.0 не должно становиться обложкой карточки: %q", lowScoreCard.photo)
	}
	rows := lowScoreCard.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 6 || rows[4][0].CallbackData != "php:3" || rows[5][0].CallbackData != "modp:3" {
		t.Fatalf("ожидались кнопки просмотра фото и открытия меню модерации: %+v", rows)
	}
	mod := placeModerationView(domain.LangRU, place)
	rows = mod.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 5 || rows[0][0].CallbackData != "hpask:3" || rows[0][1].CallbackData != "mp:3" ||
		rows[1][0].CallbackData != "yarev:3" ||
		rows[2][0].CallbackData != "hmp:3:11" || rows[3][0].CallbackData != "hmp:3:12" || rows[4][0].CallbackData != "p:3" ||
		!strings.Contains(mod.text, "Плохо") || !strings.Contains(mod.text, "Средне") {
		t.Fatalf("ожидались отзывы и кнопки модерации: text=%q rows=%+v", mod.text, rows)
	}
}

func TestStatsView(t *testing.T) {
	zero := statsView(domain.UserStats{})
	if !strings.Contains(zero.text, "<b>0/0</b>") {
		t.Fatalf("при нулевом знаменателе ожидался формат 0/0 без деления на ноль: %s", zero.text)
	}

	filled := statsView(domain.UserStats{
		Total:            20,
		New7:             5,
		PreviousNew7:     4,
		ActiveToday:      3,
		Active7:          9,
		PreviousActive7:  6,
		Retained7:        3,
		RatersTotal:      7,
		TrustedPlaces:    11,
		CardUsers7:       8,
		CardRaters7:      4,
		Searches7:        10,
		EmptySearches7:   3,
		Places7:          2,
		Dishes7:          6,
		Ratings7:         14,
		RatingsWidget7:   9,
		RatingsButton7:   3,
		WidgetsSent7:     12,
		WidgetsSeen7:     10,
		WidgetsFallback7: 2,
		DeepLinks7:       5,
		DeepLinksNew7:    2,
		InlineChosen7:    4,
		Sources:          []domain.SourceCount{{Name: "<b>tbilisi</b>", Users: 6}, {Name: "", Users: 14}},
	})
	for _, want := range []string{
		"3/4 (75%)",
		"7/20 (35%)",
		"4/8 (50%)",
		"3/10 (30%)",
		"Оценки: виджет 9 · кнопки 3",
		"Виджеты: отпр. 12 · seen 10 · текст 2",
		"Ссылки: 5 (новых: 2) · инлайн: 4",
		"&lt;b&gt;tbilisi&lt;/b&gt;: 6",
		"Без метки: 14",
	} {
		if !strings.Contains(filled.text, want) {
			t.Errorf("в /stats отсутствует %q:\n%s", want, filled.text)
		}
	}
}

func TestReportReasonsView(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		pv := reportReasonsView(lang, true, 9, "<b>Шаурма</b>")
		if strings.Contains(pv.text, "<b>Шаурма</b>") || !strings.Contains(pv.text, "&lt;b&gt;Шаурма&lt;/b&gt;") {
			t.Fatalf("lang=%s: название заведения не экранировано: %s", lang, pv.text)
		}
		pRows := pv.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
		if len(pRows) != 5 || pRows[0][0].CallbackData != "fgp:9:closed" || pRows[4][0].CallbackData != "p:9" {
			t.Fatalf("lang=%s: неожиданные кнопки жалобы на заведение: %+v", lang, pRows)
		}

		dv := reportReasonsView(lang, false, 12, "Классика")
		dRows := dv.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
		if len(dRows) != 4 || dRows[0][0].CallbackData != "fgd:12:duplicate" || dRows[3][0].CallbackData != "d:12" {
			t.Fatalf("lang=%s: неожиданные кнопки жалобы на блюдо: %+v", lang, dRows)
		}
	}
}

func TestProfileViewRank(t *testing.T) {
	tests := []struct {
		ratings int
		want    string
	}{
		{ratings: 3, want: "🎖 <b>Новичок</b> · «Дегустатор» с 5\n"},
		{ratings: 20, want: "🎖 <b>Знаток</b> · «Гуру шаурмы» с 50\n"},
		{ratings: 70, want: "🎖 <b>Гуру шаурмы</b>\n"},
	}
	for _, tt := range tests {
		if v := profileView(domain.LangRU, domain.AuthorProfile{RatingsCount: tt.ratings}, false); !strings.Contains(v.text, tt.want) {
			t.Errorf("%d оценок: нет строки %q в профиле: %s", tt.ratings, tt.want, v.text)
		}
	}
}

func hasCallbackButton(markup any, want string) bool {
	kb, ok := markup.(*models.InlineKeyboardMarkup)
	if !ok {
		return false
	}
	for _, row := range kb.InlineKeyboard {
		for _, btn := range row {
			if btn.CallbackData == want {
				return true
			}
		}
	}
	return false
}

func TestPlaceReminderViews(t *testing.T) {
	place := domain.Place{ID: 14, Name: "<Шаурма>", CityName: "Тбилиси"}
	unrated := placeView(domain.LangRU, "shavometrbot", place, nil, 0, false, false, false)
	if hasCallbackButton(unrated.markup, "rm:14") || hasCallbackButton(unrated.markup, "xpask:14") {
		t.Fatalf("в карточке без своей оценки нет напоминания и удаления: %+v", unrated.markup)
	}
	rows := unrated.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if rows[2][0].URL != googleMapsURLForPlace(place) ||
		!strings.Contains(rows[3][0].URL, "start%3Dp_14") || rows[3][1].CallbackData != "fgp:14" {
		t.Fatalf("карточка потеряла внешние отзывы, ссылку или жалобу: %+v", rows)
	}
	rated := placeView(domain.LangRU, "shavometrbot", place, nil, 45, false, false, false)
	if !hasCallbackButton(rated.markup, "xpask:14") || !hasCallbackButton(rated.markup, "rvp:14") {
		t.Fatalf("в карточке со своей оценкой нет удаления и отзыва: %+v", rated.markup)
	}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		dayView := reminderSetView(lang, place, false)
		morningView := reminderSetView(lang, place, true)
		if dayView.text == morningView.text || !strings.Contains(dayView.text, "&lt;Шаурма&gt;") || !hasCallbackButton(dayView.markup, "rmx:14") {
			t.Fatalf("%s: неожиданный вид установки напоминания: day=%+v morning=%+v", lang, dayView, morningView)
		}
		dueView := reminderView(domain.RatingReminder{UserID: 1, Lang: lang, PlaceID: 14, PlaceName: "<Шаурма>"})
		if !strings.Contains(dueView.text, "&lt;Шаурма&gt;") || !hasCallbackButton(dueView.markup, "rp:14") || !hasCallbackButton(dueView.markup, "p:14") {
			t.Fatalf("%s: неожиданный вид напоминания: %+v", lang, dueView)
		}
	}
}

func TestSearchViewsKeepsRowsAndButtons(t *testing.T) {
	var places []domain.Place
	var dishes []domain.Dish
	for i := int64(1); i <= 10; i++ {
		placeName := strings.Repeat("а", 100)
		dishName := strings.Repeat("б", 100)
		rating := domain.Rating{Score: 48, Count: 2}
		price := domain.Money{Minor: 29050, Currency: "RUB", Digits: 2}
		places = append(places, domain.Place{ID: i, Name: placeName, CityName: "Нижний Новгород", Rating: rating})
		dishes = append(dishes, domain.Dish{ID: i, Name: dishName, PlaceName: placeName, CityName: "Нижний Новгород", Rating: rating, Price: &price})
	}
	messages := searchViews(domain.LangRU, "Шаурма", places, dishes)
	var buttons int
	for _, message := range messages {
		if searchTextLength(message.text) > 4096 {
			t.Fatal("текст страницы превышает лимит")
		}
		rows := message.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
		if strings.Count(message.text, "\n• ") != len(rows) {
			t.Fatalf("строки не совпадают с кнопками: %s", message.text)
		}
		buttons += len(rows)
	}
	if len(messages) != 2 || buttons != 20 {
		t.Fatalf("ожидалось два сообщения со всеми двадцатью результатами: %d, %d", len(messages), buttons)
	}
}

func TestProfileWidgetsButtonOnlyForAdmin(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		for _, admin := range []bool{false, true} {
			kbd := profileMenu(lang, false, admin)
			found := false
			for _, row := range kbd.Keyboard {
				for _, btn := range row {
					if btn.Text == tr(lang).btnWidgets {
						found = true
					}
				}
			}
			if found != admin {
				t.Fatalf("%s admin=%v: кнопка виджетов = %v", lang, admin, found)
			}
			if admin && kbd.Keyboard[len(kbd.Keyboard)-1][0].Text != tr(lang).btnWidgets {
				t.Fatalf("%s: кнопка виджетов должна быть отдельным рядом в профиле: %+v", lang, kbd.Keyboard)
			}
		}
	}
}

func TestProfileAndPublicBadgesViews(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		empty := profileView(lang, domain.AuthorProfile{}, false)
		if !strings.Contains(empty.text, tr(lang).profileBadgesEmpty) {
			t.Fatalf("%s: ожидалась подсказка о первом бейдже в пустом профиле: %s", lang, empty.text)
		}
		kbd := empty.markup.(*models.ReplyKeyboardMarkup)
		if len(kbd.Keyboard) != 2 ||
			len(kbd.Keyboard[0]) != 3 || kbd.Keyboard[0][0].Text != tr(lang).btnPublicNameOff || kbd.Keyboard[0][1].Text != tr(lang).btnLang || kbd.Keyboard[0][2].Text != tr(lang).btnMyCity ||
			len(kbd.Keyboard[1]) != 3 || kbd.Keyboard[1][0].Text != tr(lang).btnBackMain || kbd.Keyboard[1][1].Text != tr(lang).btnMyRatings || kbd.Keyboard[1][2].Text != tr(lang).btnOpenSaved {
			t.Fatalf("%s: неожиданная нижняя клавиатура профиля: %+v", lang, kbd.Keyboard)
		}
		onKbd := profileView(lang, domain.AuthorProfile{PublicName: true}, false).markup.(*models.ReplyKeyboardMarkup)
		if onKbd.Keyboard[0][0].Text != tr(lang).btnPublicNameOn {
			t.Fatalf("%s: при включённом имени ожидалась подпись %q, получено %q", lang, tr(lang).btnPublicNameOn, onKbd.Keyboard[0][0].Text)
		}
	}

	if got := tr(domain.LangRU).btnOpenSaved; got != "📌 Метки" {
		t.Fatalf("ожидалась короткая подпись кнопки сохранённых мест, получено %q", got)
	}
	full := profileView(domain.LangRU, domain.AuthorProfile{
		RatingsCount:      7,
		PioneeredCount:    1,
		PhotoReviewsCount: 1,
		TextReviewsCount:  3,
		DishRatingsCount:  5,
		CitiesRatedCount:  2,
		PlacesAdded:       3,
	}, false)
	wantProfile := "🏅 Бейджи: 🧭 Первооткрыватель · 📸 Фотоохотник · ✍️ Автор отзывов · 🍽 Знаток меню · 🗺 Путешественник · 📍 Картограф\n⭐ Оценок: <b>7</b>\n"
	if !strings.Contains(full.text, wantProfile) || strings.Contains(full.text, "Первым") {
		t.Fatalf("неожиданная строка бейджей профиля: %s", full.text)
	}

	card := placeView(domain.LangRU, "shavometrbot", domain.Place{
		ID:            1,
		CityName:      "Тбилиси",
		Name:          "Шаурма №1",
		PioneerName:   "Костя",
		PioneerBadges: []domain.Badge{domain.BadgePioneer, domain.BadgeMapper},
		Reviews: []domain.Review{
			{UserID: 1, Author: "Костя", Badges: []domain.Badge{domain.BadgePioneer, domain.BadgePhoto}, Score: 48, Text: "Супер"},
			{UserID: 2, Author: "", Badges: []domain.Badge{domain.BadgePioneer, domain.BadgeReviewer}, Score: 45, Text: "Анонимно"},
		},
	}, nil, 0, false, false, false)
	if !strings.Contains(card.text, "🧭 Первооткрыватель: <b>Костя</b> 🧭📍") {
		t.Fatalf("ожидались иконки бейджей у первооткрывателя с открытым именем: %s", card.text)
	}
	if !strings.Contains(card.text, "💬 <b>Костя</b> 🧭📸 ★4.8 — Супер") {
		t.Fatalf("ожидались иконки бейджей у отзыва с открытым именем: %s", card.text)
	}
	if !strings.Contains(card.text, "💬 <b>Гость</b> ★4.5 — Анонимно") || strings.Contains(card.text, "<b>Гость</b> ") && !strings.Contains(card.text, "<b>Гость</b> ★4.5") {
		t.Fatalf("у анонимного автора Гость не должно быть иконок бейджей: %s", card.text)
	}

	one := badgeUnlockedView(domain.LangKA, []domain.Badge{domain.BadgePioneer})
	if one.text != "🎉 <b>ახალი ნიშანი:</b> 🧭 პირველაღმომჩენი" {
		t.Fatalf("неожиданное поздравление с одним бейджем: %s", one.text)
	}
	many := badgeUnlockedView(domain.LangEN, []domain.Badge{domain.BadgePhoto, domain.BadgeReviewer})
	if many.text != "🎉 <b>New badges:</b> 📸 Photo hunter · ✍️ Reviewer" {
		t.Fatalf("неожиданное поздравление с несколькими бейджами: %s", many.text)
	}
}

func assertCallbackDataLimit(t *testing.T, v view) {
	t.Helper()
	for _, rm := range []models.ReplyMarkup{v.markup, v.widgetMarkup} {
		m, ok := rm.(*models.InlineKeyboardMarkup)
		if !ok || m == nil {
			continue
		}
		for _, row := range m.InlineKeyboard {
			for _, btn := range row {
				if len(btn.CallbackData) > 64 {
					t.Fatalf("callback_data длиннее 64 байт (%d): %q", len(btn.CallbackData), btn.CallbackData)
				}
			}
		}
	}
}

func viewHasCallback(v view, want string) bool {
	return hasCallbackButton(v.markup, want)
}

func findCallbackButton(markup any, want string) *models.InlineKeyboardButton {
	m, ok := markup.(*models.InlineKeyboardMarkup)
	if !ok || m == nil {
		return nil
	}
	for _, row := range m.InlineKeyboard {
		for i := range row {
			if row[i].CallbackData == want {
				return &row[i]
			}
		}
	}
	return nil
}

func TestComparisonViewsAndCallbackDataLimit(t *testing.T) {
	maxID := int64(math.MaxInt64)
	prevID := maxID - 1

	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		one := userRatingsView(lang, []domain.UserRating{{Place: true, ID: 1, Name: "А", Context: "Тбилиси", Score: 45}})
		if viewHasCallback(one, "cmp") {
			t.Fatalf("%s: при одном оценённом заведении кнопка cmp не нужна", lang)
		}
		two := userRatingsView(lang, []domain.UserRating{
			{Place: true, ID: 1, Name: "А", Context: "Тбилиси", Score: 45},
			{Place: true, ID: 2, Name: "Б", Context: "Тбилиси", Score: 44},
		})
		assertCallbackDataLimit(t, two)
		cmpBtn := findCallbackButton(two.markup, "cmp")
		if cmpBtn == nil {
			t.Fatalf("%s: в списке оценок при ≥2 заведениях ожидалась кнопка cmp", lang)
		}
		if cmpBtn.Style != btnStylePrimary {
			t.Fatalf("%s: стиль кнопки cmp = %q, ожидалось %q", lang, cmpBtn.Style, btnStylePrimary)
		}

		empty := placeComparisonEmptyView(lang)
		assertCallbackDataLimit(t, empty)
		if empty.text != tr(lang).compareEmptyText || !viewHasCallback(empty, "me") {
			t.Fatalf("%s: неожиданный экран пустого сравнения: %+v", lang, empty)
		}
	}

	duel := placeComparisonView(domain.LangRU,
		domain.UserRating{Place: true, ID: maxID, Name: "Точка <А>", Context: "Тбилиси", Score: 44},
		domain.UserRating{Place: true, ID: prevID, Name: "Точка &Б", Context: "Батуми", Score: 44},
	)
	assertCallbackDataLimit(t, duel)
	if !strings.Contains(duel.text, "1. 🌯 <b>Точка &lt;А&gt;</b> (Тбилиси) — ★4.4") || !strings.Contains(duel.text, "2. 🌯 <b>Точка &amp;Б</b> (Батуми) — ★4.4") {
		t.Fatalf("неожиданный текст дуэли: %s", duel.text)
	}

	saved := placeComparisonSavedView(domain.LangEN,
		domain.UserRating{Place: true, ID: maxID, Name: "Alpha", Context: "Tbilisi", Score: 45},
		domain.UserRating{Place: true, ID: prevID, Name: "Beta", Context: "Batumi", Score: 43},
	)
	assertCallbackDataLimit(t, saved)
	if !strings.Contains(saved.text, "🏆 <b>Alpha</b> (Tbilisi) — ★<b>4.5</b>") || !strings.Contains(saved.text, "🌯 <b>Beta</b> (Batumi) — ★<b>4.3</b>") {
		t.Fatalf("неожиданный итог сравнения: %s", saved.text)
	}

	rateNoCmp := rateView(domain.LangRU, "Шаурма", "p", maxID, 0, false)
	assertCallbackDataLimit(t, rateNoCmp)
	if viewHasCallback(rateNoCmp, "rcm:9223372036854775807:10:50:0") {
		t.Fatalf("при canCompare=false не должно быть кнопки rcm")
	}
	rateDish := rateView(domain.LangRU, "Классика", "d", maxID, 0, true)
	if viewHasCallback(rateDish, "rcm:9223372036854775807:10:50:0") {
		t.Fatalf("для блюда не должно быть кнопки rcm")
	}
	rateCmp := rateView(domain.LangKA, "შაურმა", "p", maxID, 42, true)
	assertCallbackDataLimit(t, rateCmp)
	if !viewHasCallback(rateCmp, "rcm:9223372036854775807:10:50:0") {
		t.Fatalf("при canCompare=true для места ожидалась кнопка rcm")
	}

	stepMid := rateCompareStepView(domain.LangRU, maxID, "Новая", domain.UserRating{ID: prevID, Name: "Эталон", Context: "Тбилиси", Score: 44}, 10, 50, 0)
	assertCallbackDataLimit(t, stepMid)
	for _, want := range []string{
		"rcm:9223372036854775807:45:50:1",
		"rps:9223372036854775807:44",
		"rcm:9223372036854775807:10:43:1",
		"rp:9223372036854775807",
	} {
		if !viewHasCallback(stepMid, want) {
			t.Fatalf("в шаге сравнения нет кнопки %s", want)
		}
	}

	stepTop := rateCompareStepView(domain.LangRU, 7, "Новая", domain.UserRating{ID: 8, Name: "Макс", Context: "Тбилиси", Score: 50}, 10, 50, 0)
	assertCallbackDataLimit(t, stepTop)
	if !viewHasCallback(stepTop, "rcm:7:50:50:3") {
		t.Fatalf("верхняя граница ★5.0 должна завершать поиск на step=3")
	}

	stepLow := rateCompareStepView(domain.LangRU, 7, "Новая", domain.UserRating{ID: 8, Name: "Мин", Context: "Тбилиси", Score: 10}, 10, 50, 0)
	assertCallbackDataLimit(t, stepLow)
	if !viewHasCallback(stepLow, "rcm:7:10:10:3") {
		t.Fatalf("нижняя граница ★1.0 должна завершать поиск на step=3")
	}

	resMid := rateCompareResultView(domain.LangRU, maxID, "Новая", 45, 50)
	assertCallbackDataLimit(t, resMid)
	for _, want := range []string{
		"rps:9223372036854775807:47",
		"rps:9223372036854775807:46",
		"rps:9223372036854775807:48",
		"rp:9223372036854775807",
	} {
		if !viewHasCallback(resMid, want) {
			t.Fatalf("в результате сравнения нет кнопки %s", want)
		}
	}

	resMin := rateCompareResultView(domain.LangEN, 7, "New", 10, 10)
	assertCallbackDataLimit(t, resMin)
	if !viewHasCallback(resMin, "rps:7:10") || !viewHasCallback(resMin, "rps:7:11") || viewHasCallback(resMin, "rps:7:9") {
		t.Fatalf("неожиданные кнопки на нижней границе ★1.0: %+v", resMin.markup)
	}

	resMax := rateCompareResultView(domain.LangKA, 7, "ახალი", 50, 50)
	assertCallbackDataLimit(t, resMax)
	if !viewHasCallback(resMax, "rps:7:50") || !viewHasCallback(resMax, "rps:7:49") || viewHasCallback(resMax, "rps:7:51") {
		t.Fatalf("неожиданные кнопки на верхней границе ★5.0: %+v", resMax.markup)
	}
}

func TestCommandHelpUsesGELanguageLabel(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		help := tr(lang).commandHelpText
		if !strings.Contains(help, "(RU / EN / GE)") || strings.Contains(help, "KA") {
			t.Fatalf("в справке %s ожидалась подпись (RU / EN / GE): %s", lang, help)
		}
	}
}

func TestPlaceActionsYandexLinkFallsBackToSearch(t *testing.T) {
	place := domain.Place{ID: 1, Name: "Шаурма", Address: "ул. Абая, 1", CityName: "Тбилиси"}
	yandex := func() models.InlineKeyboardButton {
		rows := placeView(domain.LangRU, "shavometrbot", place, nil, 0, false, false, false).markup.(*models.InlineKeyboardMarkup).InlineKeyboard
		for _, row := range rows {
			for _, btn := range row {
				if btn.Text == tr(domain.LangRU).btnYandexReviews {
					return btn
				}
			}
		}
		t.Fatal("в карточке нет кнопки Яндекс Карт")
		return models.InlineKeyboardButton{}
	}
	btn := yandex()
	if !strings.HasPrefix(btn.URL, yandexMapsSearchURL) || !strings.Contains(btn.URL, url.QueryEscape("ул. Абая, 1")) {
		t.Fatalf("без точки ожидался поиск с адресом в Яндекс Картах: %v", btn)
	}
	place.Point = &domain.Point{Lat: 41.716, Lon: 44.796}
	btn = yandex()
	parsed, err := url.Parse(btn.URL)
	if err != nil {
		t.Fatalf("некорректный URL Яндекс Карт: %v", err)
	}
	q := parsed.Query()
	if q.Get("ll") != "44.796,41.716" || q.Get("z") != "17" || q.Get("whatshere[point]") != "44.796,41.716" || q.Get("whatshere[zoom]") != "17" || q.Get("text") != "" {
		t.Fatalf("с точкой ожидались lon,lat в ll и whatshere[point] с z=17 без text: url=%q query=%v", btn.URL, q)
	}
	place.YandexReviewsURL = "https://yandex.ru/maps/org/shawarma/123456789/reviews/"
	btn = yandex()
	if btn.URL != place.YandexReviewsURL || btn.Text != tr(domain.LangRU).btnYandexReviews {
		t.Fatalf("ожидалась сохранённая ссылка Яндекс Карт: %v", btn)
	}
}

func TestRateViewStarsPrimaryStyleBackAndWidgetMarkup(t *testing.T) {
	wantLabels := []string{"⭐1", "⭐2", "⭐3", "⭐4", "⭐5"}
	tests := []struct {
		name        string
		lang        domain.Lang
		kind        string
		id          int64
		myScore     domain.Score
		canCompare  bool
		wantPrimary int
		wantCompare bool
		wantBack    string
	}{
		{name: "место без оценки", lang: domain.LangRU, kind: "p", id: 5, myScore: 0, canCompare: false, wantPrimary: 0, wantCompare: false, wantBack: "p:5"},
		{name: "место целая оценка и сравнение", lang: domain.LangEN, kind: "p", id: 5, myScore: 40, canCompare: true, wantPrimary: 4, wantCompare: true, wantBack: "p:5"},
		{name: "место дробная оценка без подсветки", lang: domain.LangKA, kind: "p", id: 5, myScore: 43, canCompare: true, wantPrimary: 0, wantCompare: true, wantBack: "p:5"},
		{name: "блюдо целая оценка", lang: domain.LangRU, kind: "d", id: 17, myScore: 50, canCompare: true, wantPrimary: 5, wantCompare: false, wantBack: "d:17"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := rateView(tt.lang, "Шаурма", tt.kind, tt.id, tt.myScore, tt.canCompare)
			assertCallbackDataLimit(t, v)
			if viewHasCallback(v, "x") || hasCallbackButton(v.widgetMarkup, "x") {
				t.Fatalf("в экране оценки не должно остаться кнопки отмены x: markup=%+v widget=%+v", v.markup, v.widgetMarkup)
			}
			rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			if len(rows[0]) != 5 {
				t.Fatalf("ожидалось 5 кнопок звёзд в первом ряду: %+v", rows[0])
			}
			for i, btn := range rows[0] {
				if btn.Text != wantLabels[i] {
					t.Fatalf("кнопка %d = %q, ожидалось %q", i+1, btn.Text, wantLabels[i])
				}
				wantStyle := ""
				if i+1 == tt.wantPrimary {
					wantStyle = btnStylePrimary
				}
				if btn.Style != wantStyle {
					t.Fatalf("стиль кнопки %d = %q, ожидалось %q", i+1, btn.Style, wantStyle)
				}
			}
			backBtn := rows[len(rows)-1][0]
			wantBackLabel := tr(tt.lang).btnBackDishCard
			if tt.kind == "p" {
				wantBackLabel = tr(tt.lang).btnBackCard
			}
			if backBtn.CallbackData != tt.wantBack || backBtn.Text != wantBackLabel {
				t.Fatalf("неожиданная кнопка возврата: %+v, ожидалось %q (%q)", backBtn, wantBackLabel, tt.wantBack)
			}
			wRows := v.widgetMarkup.(*models.InlineKeyboardMarkup).InlineKeyboard
			wantExtraRows := 1
			if tt.wantCompare {
				wantExtraRows = 2
			}
			if len(rows) != 1+wantExtraRows || len(wRows) != wantExtraRows {
				t.Fatalf("неожиданное число строк клавиатуры: rows=%d widgetRows=%d wantExtra=%d", len(rows), len(wRows), wantExtraRows)
			}
			if wRows[len(wRows)-1][0].CallbackData != tt.wantBack {
				t.Fatalf("под виджетом нет возврата %s: %+v", tt.wantBack, wRows)
			}
			wantCmp := fmt.Sprintf("rcm:%d:%d:%d:0", tt.id, domain.MinScore, domain.MaxScore)
			if tt.wantCompare && wRows[0][0].CallbackData != wantCmp {
				t.Fatalf("под виджетом ожидалась кнопка сравнения %s: %+v", wantCmp, wRows)
			}
		})
	}
}

func TestPrivacyViewLinksFullPolicy(t *testing.T) {
	const policyURL = "https://map.example.test/privacy"
	tests := []struct {
		name, url string
		rows      int
	}{
		{"with link", policyURL, 2},
		{"without link", "", 1},
	}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		for _, test := range tests {
			rows := privacyView(lang, test.url).markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			if len(rows) != test.rows || rows[len(rows)-1][0].CallbackData != "delask" {
				t.Fatalf("%s %s: rows=%+v", lang, test.name, rows)
			}
			if test.url != "" && (rows[0][0].URL != policyURL || rows[0][0].Text != tr(lang).btnFullPolicy) {
				t.Fatalf("%s: первая кнопка не ведёт на политику: %+v", lang, rows[0])
			}
		}
	}
}

func TestPlaceAndDishViewInlineStars(t *testing.T) {
	place := domain.Place{
		ID:       5,
		CityName: "Тбилиси",
		Name:     "Шаурма №1",
		Point:    &domain.Point{Lat: 41.7, Lon: 44.8},
	}
	dish := domain.Dish{
		ID:        7,
		PlaceID:   5,
		PlaceName: "Шаурма №1",
		Name:      "Классика",
	}
	tRU := tr(domain.LangRU)
	wantLabels := []string{"⭐1", "⭐2", "⭐3", "⭐4", "⭐5"}

	placeTests := []struct {
		name         string
		myScore      domain.Score
		saved        bool
		inlineStars  bool
		wantPrimary  int
		wantSaveText string
	}{
		{name: "виджет без оценки", myScore: 0, saved: false, inlineStars: false, wantSaveText: tRU.btnSavePlace},
		{name: "виджет с оценкой без сохранения", myScore: 40, saved: false, inlineStars: false, wantSaveText: tRU.btnSaveFavPlace},
		{name: "без виджета без оценки", myScore: 0, saved: false, inlineStars: true, wantPrimary: 0, wantSaveText: tRU.btnSavePlace},
		{name: "без виджета с целой оценкой без сохранения", myScore: 40, saved: false, inlineStars: true, wantPrimary: 4, wantSaveText: tRU.btnSaveFavPlace},
		{name: "без виджета с оценкой и сохранением", myScore: 40, saved: true, inlineStars: true, wantPrimary: 4, wantSaveText: tRU.btnSavedPlace},
		{name: "без виджета с дробной оценкой", myScore: 45, saved: false, inlineStars: true, wantPrimary: 0, wantSaveText: tRU.btnSaveFavPlace},
	}
	for _, tc := range placeTests {
		t.Run("place/"+tc.name, func(t *testing.T) {
			v := placeView(domain.LangRU, "shavometrbot", place, nil, tc.myScore, tc.saved, false, tc.inlineStars)
			assertCallbackDataLimit(t, v)
			rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			if !tc.inlineStars {
				wantLabel := tRU.btnRate
				if tc.myScore > 0 {
					wantLabel = tRU.btnChangeRating
				}
				if len(rows[0]) != 1 || rows[0][0].CallbackData != "rp:5" || rows[0][0].Text != wantLabel || rows[0][0].Style != btnStylePrimary {
					t.Fatalf("для клиента с виджетом ожидалась кнопка rp:5 (%q): %+v", wantLabel, rows[0])
				}
			} else {
				if len(rows[0]) != 5 {
					t.Fatalf("ожидалось 5 звёзд в первом ряду: %+v", rows[0])
				}
				for i, btn := range rows[0] {
					wantCB := fmt.Sprintf("spc:5:%d", i+1)
					wantStyle := ""
					if i+1 == tc.wantPrimary {
						wantStyle = btnStylePrimary
					}
					if btn.Text != wantLabels[i] || btn.CallbackData != wantCB || btn.Style != wantStyle {
						t.Fatalf("кнопка %d = %+v, ожидалось text=%q cb=%q style=%q", i+1, btn, wantLabels[i], wantCB, wantStyle)
					}
				}
			}
			wantRow2CBs := []string{"sv:5", "ad:5"}
			if len(rows[1]) != len(wantRow2CBs) {
				t.Fatalf("ряд 2 = %+v, ожидалось %v", rows[1], wantRow2CBs)
			}
			for i, wantCB := range wantRow2CBs {
				if rows[1][i].CallbackData != wantCB {
					t.Fatalf("ряд 2[%d] = %+v, ожидалось %q", i, rows[1][i], wantCB)
				}
			}
			if rows[1][0].Text != tc.wantSaveText {
				t.Fatalf("подпись кнопки сохранения = %q, ожидалось %q", rows[1][0].Text, tc.wantSaveText)
			}
			if rows[2][0].CallbackData != "loc:5" {
				t.Fatalf("ряд карты изменился: %+v", rows[2])
			}
			linksRow := 3
			if tc.myScore > 0 {
				if len(rows[3]) != 2 || rows[3][0].CallbackData != "rvp:5" || rows[3][1].CallbackData != "xpask:5" {
					t.Fatalf("ожидались кнопки отзыва и удаления оценки: %+v", rows[3])
				}
				linksRow = 4
			}
			if len(rows[linksRow]) != 2 || rows[linksRow][0].Text != tRU.btnGoogleReviews || rows[linksRow][1].Text != tRU.btnYandexReviews {
				t.Fatalf("ожидались ссылки на внешние отзывы: %+v", rows[linksRow])
			}
			if len(rows[linksRow+1]) != 2 || rows[linksRow+1][0].URL == "" || rows[linksRow+1][1].CallbackData != "fgp:5" {
				t.Fatalf("ожидались поделиться и жалоба: %+v", rows[linksRow+1])
			}
			if len(rows) != linksRow+2 {
				t.Fatalf("лишние ряды кнопок: %+v", rows)
			}
		})
	}

	dishTests := []struct {
		name        string
		myScore     domain.Score
		inlineStars bool
		wantPrimary int
	}{
		{name: "виджет без оценки", myScore: 0, inlineStars: false},
		{name: "виджет с оценкой", myScore: 40, inlineStars: false},
		{name: "без виджета без оценки", myScore: 0, inlineStars: true, wantPrimary: 0},
		{name: "без виджета с целой оценкой", myScore: 50, inlineStars: true, wantPrimary: 5},
		{name: "без виджета с дробной оценкой", myScore: 43, inlineStars: true, wantPrimary: 0},
	}
	for _, tc := range dishTests {
		t.Run("dish/"+tc.name, func(t *testing.T) {
			v := dishView(domain.LangRU, "shavometrbot", dish, tc.myScore, false, tc.inlineStars)
			assertCallbackDataLimit(t, v)
			rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			if !tc.inlineStars {
				if len(rows[0]) != 1 || rows[0][0].CallbackData != "rd:7" || rows[0][0].Style != btnStylePrimary {
					t.Fatalf("неожиданная клавиатура блюда с виджетом: %+v", rows)
				}
			} else {
				if len(rows[0]) != 5 {
					t.Fatalf("ожидалось 5 звёзд: %+v", rows[0])
				}
				for i, btn := range rows[0] {
					wantCB := fmt.Sprintf("sdc:7:%d", i+1)
					wantStyle := ""
					if i+1 == tc.wantPrimary {
						wantStyle = btnStylePrimary
					}
					if btn.Text != wantLabels[i] || btn.CallbackData != wantCB || btn.Style != wantStyle {
						t.Fatalf("кнопка %d = %+v, ожидалось text=%q cb=%q style=%q", i+1, btn, wantLabels[i], wantCB, wantStyle)
					}
				}
			}
			priceRow := 1
			if tc.myScore > 0 {
				if len(rows[1]) != 2 || rows[1][0].CallbackData != "rvd:7" || rows[1][1].CallbackData != "xdask:7" {
					t.Fatalf("ожидались кнопки отзыва и удаления оценки блюда: %+v", rows[1])
				}
				priceRow = 2
			}
			if rows[priceRow][0].CallbackData != "up:7" {
				t.Fatalf("ожидалась кнопка цены: %+v", rows[priceRow])
			}
			if len(rows[priceRow+1]) != 2 || rows[priceRow+1][1].CallbackData != "fgd:7" {
				t.Fatalf("ожидались поделиться и жалоба: %+v", rows[priceRow+1])
			}
			if rows[priceRow+2][0].CallbackData != "p:5" || len(rows) != priceRow+3 {
				t.Fatalf("ожидалась кнопка возврата к заведению: %+v", rows)
			}
		})
	}
}

func TestSavedPlacesViewEmptyHasNoTopButton(t *testing.T) {
	v := savedPlacesView(domain.LangRU, nil)
	if v.text != tr(domain.LangRU).savedPlacesEmpty || v.markup != nil {
		t.Fatalf("пустой список сохранённых не должен содержать инлайн-кнопки: text=%q markup=%v", v.text, v.markup)
	}
}

func TestPersonalListButtonsHideDishAndCity(t *testing.T) {
	first := domain.Place{ID: 1, Name: "Шаурма №1", CityName: "Тбилиси", Rating: domain.Rating{Score: 45, Count: 2}}
	second := domain.Place{ID: 2, Name: "Шаурма №2", CityName: "Батуми"}
	same := domain.Place{ID: 3, Name: "Шаурма №3", CityName: "Тбилиси"}

	for _, tt := range []struct {
		name   string
		places []domain.Place
		want   []string
	}{
		{"разные города", []domain.Place{first, second}, []string{"🌯 Шаурма №1 · Тбилиси ★4.5", "🌯 Шаурма №2 · Батуми"}},
		{"один город", []domain.Place{first, same}, []string{"🌯 Шаурма №1 ★4.5", "🌯 Шаурма №3"}},
	} {
		t.Run("метки/"+tt.name, func(t *testing.T) {
			rows := savedPlacesView(domain.LangRU, tt.places).markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			for i, want := range tt.want {
				if rows[i][0].Text != want {
					t.Fatalf("кнопка %d = %q, ожидалось %q", i, rows[i][0].Text, want)
				}
			}
		})
	}

	ratedPlace := domain.UserRating{Place: true, ID: 1, Name: "Шаурма №1", Context: "Тбилиси", City: "Тбилиси", Score: 45}
	ratedDish := domain.UserRating{ID: 2, Name: "Классика", Context: "Шаурма №1", City: "Тбилиси", Score: 43}
	otherCity := domain.UserRating{ID: 3, Name: "Блюдо", Context: "Шаурма №3", City: "Батуми", Score: 44}
	for _, tt := range []struct {
		name      string
		items     []domain.UserRating
		want      []string
		callbacks []string
	}{
		{"разные города", []domain.UserRating{ratedPlace, otherCity}, []string{"🌯 Шаурма №1 · Тбилиси ★4.5", "🌯 Шаурма №3 · Батуми ★4.4"}, []string{"p:1", "d:3"}},
		{"один город", []domain.UserRating{ratedPlace, ratedDish}, []string{"🌯 Шаурма №1 ★4.5", "🌯 Шаурма №1 ★4.3"}, []string{"p:1", "d:2"}},
	} {
		t.Run("оценки/"+tt.name, func(t *testing.T) {
			v := userRatingsView(domain.LangRU, tt.items)
			rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
			for i, want := range tt.want {
				if rows[i][0].Text != want {
					t.Fatalf("кнопка %d = %q, ожидалось %q", i, rows[i][0].Text, want)
				}
				if rows[i][0].CallbackData != tt.callbacks[i] {
					t.Fatalf("кнопка %d ведёт в %q, ожидалось %q", i, rows[i][0].CallbackData, tt.callbacks[i])
				}
			}
			if strings.Contains(v.text, "Классика") || strings.Contains(v.text, "Блюдо") {
				t.Fatalf("в списке оценок осталось название блюда: %s", v.text)
			}
		})
	}
}

func TestGeorgianPlaceDisplayAndMapQuery(t *testing.T) {
	place := domain.Place{
		ID:       5,
		Name:     "ფუდმენი",
		Aliases:  []string{"Foodman", "Пудмени"},
		CityName: "Тбилиси",
		Point:    &domain.Point{Lat: 41.72, Lon: 44.78},
	}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN} {
		card := placeView(lang, "shavometrbot", place, nil, 0, false, false, false)
		if !strings.Contains(card.text, "ფუდმენი (Foodman)") {
			t.Fatalf("lang=%s: ожидалась пара в карточке: %s", lang, card.text)
		}
		inlineItem := inlinePlaceResult(lang, "shavometrbot", place)
		if inlineItem.Title != "ფუდმენი (Foodman)" {
			t.Fatalf("lang=%s: ожидалась пара в inline title: %q", lang, inlineItem.Title)
		}
	}
	kaCard := placeView(domain.LangKA, "shavometrbot", place, nil, 0, false, false, false)
	if strings.Contains(kaCard.text, "(Foodman)") || !strings.Contains(kaCard.text, "ფუდმენი") {
		t.Fatalf("lang=ka не должна добавлять латинскую пару: %s", kaCard.text)
	}
	unpinnedPlace := place
	unpinnedPlace.Point = nil
	yandexURL := yandexMapsURLForPlace(unpinnedPlace)
	if strings.Contains(yandexURL, "Foodman") || !strings.Contains(yandexURL, url.QueryEscape("ფუდმენი, Тбилиси")) {
		t.Fatalf("URL Яндекс Карт должен искать только по оригинальному названию: %s", yandexURL)
	}
	googleURL := googleMapsURLForPlace(place)
	if strings.Contains(googleURL, "Foodman") || !strings.Contains(googleURL, url.QueryEscape("ფუდმენი, Тбилиси")) {
		t.Fatalf("URL Google Карт должен искать только по оригинальному названию: %s", googleURL)
	}
}

func TestPlaceAddedView(t *testing.T) {
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		t.Run(string(lang), func(t *testing.T) {
			v := placeAddedView(lang, "Тбилиси", "Шаурма у Гиви", 7, "https://map.example.test/place?place=7&lang=ru")
			if !strings.Contains(v.text, "Тбилиси") || !strings.Contains(v.text, "Шаурма у Гиви") {
				t.Fatalf("lang=%s: нет города или названия: %q", lang, v.text)
			}
			if !strings.Contains(v.text, tr(lang).unratedLine) {
				t.Fatalf("lang=%s: нет фразы «пока без оценок»: %q", lang, v.text)
			}
			if !strings.Contains(v.text, tr(lang).placeAddedDishes) {
				t.Fatalf("lang=%s: нет фразы про блюда и оценку: %q", lang, v.text)
			}
			markup := v.markup.(*models.InlineKeyboardMarkup)
			flat := []string{}
			for _, row := range markup.InlineKeyboard {
				for _, btn := range row {
					flat = append(flat, btn.Text)
				}
			}
			if !slices.Contains(flat, tr(lang).btnOpenPanel) {
				t.Fatalf("lang=%s: нет кнопки «Открыть в панели»: %q", lang, v.text)
			}
			if !slices.Contains(flat, tr(lang).btnRateLater) {
				t.Fatalf("lang=%s: нет кнопки «Оценить позже»: %q", lang, v.text)
			}
		})
	}

	// без карты кнопка «Открыть в панели» не показывается
	v := placeAddedView(domain.LangRU, "Тбилиси", "Место", 1, "")
	markup := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	flat := []string{}
	for _, row := range markup {
		for _, btn := range row {
			flat = append(flat, btn.Text)
		}
	}
	if slices.Contains(flat, tr(domain.LangRU).btnOpenPanel) {
		t.Fatalf("без карты кнопка «Открыть в панели» не должна показываться: %q", v.text)
	}
	if !slices.Contains(flat, tr(domain.LangRU).btnRateLater) {
		t.Fatalf("кнопка «Оценить позже» должна остаться: %q", v.text)
	}
}
