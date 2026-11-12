package telegram

import (
	"strings"
	"testing"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
	"github.com/go-telegram/bot/models"
)

func TestPlural(t *testing.T) {
	tests := map[int]string{1: "оценка", 2: "оценки", 5: "оценок", 11: "оценок", 12: "оценок", 21: "оценка", 22: "оценки", 111: "оценок"}
	for n, want := range tests {
		if got := plural(n, ratingWords); got != want {
			t.Errorf("plural(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestDistance(t *testing.T) {
	tests := map[int]string{0: "0 м", 350: "350 м", 1000: "1.0 км", 1250: "1.2 км", 2999: "2.9 км"}
	for m, want := range tests {
		if got := distance(m); got != want {
			t.Errorf("distance(%d) = %q, want %q", m, got, want)
		}
	}
}

func TestPlaceViewEscapesUserText(t *testing.T) {
	v := placeView(domain.Place{ID: 1, CityName: "Москва", Name: "<b>Ашот</b> & Co", Rating: domain.Rating{Score: 44, Count: 2}}, nil, false)
	if strings.Contains(v.text, "<b>Ашот</b>") || !strings.Contains(v.text, "&lt;b&gt;Ашот&lt;/b&gt; &amp; Co") {
		t.Errorf("текст не экранирован: %s", v.text)
	}
	if !strings.Contains(v.text, "★ <b>4.4</b> · 2 оценки") {
		t.Errorf("нет рейтинга: %s", v.text)
	}
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 2 || rows[1][0].CallbackData != "fgp:1" {
		t.Fatalf("неожиданные кнопки для обычного пользователя: %+v", rows)
	}
	adminView := placeView(domain.Place{ID: 1, CityName: "Москва", Name: "Шаурма"}, nil, true)
	adminRows := adminView.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(adminRows) != 3 || adminRows[2][0].CallbackData != "hp:1" || adminRows[2][1].CallbackData != "mp:1" {
		t.Fatalf("нет кнопок модерации для администратора: %+v", adminRows)
	}
}

func TestMergeViewExcludesSourcePlace(t *testing.T) {
	source := domain.Place{ID: 2, Name: "Shaurma 3"}
	v := mergeView(source, []domain.Place{
		{ID: 1, Name: "Шаурма №1", Rating: domain.Rating{Score: 46, Count: 5}},
		source,
	})
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	if len(rows) != 2 || rows[0][0].CallbackData != "mto:2:1" || rows[1][0].CallbackData != "p:2" {
		t.Fatalf("неожиданная клавиатура объединения: %+v", rows)
	}
}

func TestCitiesViewShowsEmptyCities(t *testing.T) {
	v := citiesView([]domain.CityStat{
		{City: domain.City{ID: 1, Name: "Москва"}, Places: 12, Rating: domain.Rating{Score: 43, Count: 30}},
		{City: domain.City{ID: 2, Name: "Тбилиси"}, Places: 3},
		{City: domain.City{ID: 3, Name: "Ереван"}},
	})
	rows := v.markup.(*models.InlineKeyboardMarkup).InlineKeyboard
	want := []string{"Москва · 12 мест · ★4.3", "Тбилиси · 3 места · пока без оценок", "Ереван · пока нет заведений"}
	for i, w := range want {
		if rows[i][0].Text != w {
			t.Errorf("строка %d = %q, want %q", i, rows[i][0].Text, w)
		}
	}
}
