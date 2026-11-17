package domain

import (
	"errors"
	"slices"
	"testing"
)

func TestScoreString(t *testing.T) {
	if got := Score(44).String(); got != "4.4" {
		t.Errorf("Score(44) = %q", got)
	}
}

func TestParseMoney(t *testing.T) {
	rub := Country{Currency: "RUB", Digits: 2}
	jpy := Country{Currency: "JPY", Digits: 0}
	kwd := Country{Currency: "KWD", Digits: 3}
	tests := []struct {
		in   string
		c    Country
		want int64
		text string
	}{
		{"290", rub, 29000, "290 ₽"},
		{"290,5", rub, 29050, "290.50 ₽"},
		{"1 290.05", rub, 129005, "1290.05 ₽"},
		{"800", jpy, 800, "800 JPY"},
		{"1.25", kwd, 1250, "1.250 KWD"},
		{"0", rub, 0, ""},
		{"12.345", rub, 0, ""},
		{"800.5", jpy, 0, ""},
		{"-5", rub, 0, ""},
		{"abc", rub, 0, ""},
		{"", rub, 0, ""},
	}
	for _, tt := range tests {
		got, err := ParseMoney(tt.in, tt.c)
		if tt.want == 0 {
			if !errors.Is(err, ErrValidation) {
				t.Errorf("ParseMoney(%q) должна быть ошибкой, получено %v", tt.in, got)
			}
			continue
		}
		if err != nil || got.Minor != tt.want || got.String() != tt.text {
			t.Errorf("ParseMoney(%q) = %+v %q, %v", tt.in, got, got.String(), err)
		}
	}
}

func TestAuthorProfileRank(t *testing.T) {
	tests := []struct {
		ratings, level, next int
	}{
		{ratings: 0, level: 0, next: 5},
		{ratings: 4, level: 0, next: 5},
		{ratings: 5, level: 1, next: 20},
		{ratings: 19, level: 1, next: 20},
		{ratings: 20, level: 2, next: 50},
		{ratings: 50, level: 3, next: 0},
		{ratings: 500, level: 3, next: 0},
	}
	for _, tt := range tests {
		level, next := AuthorProfile{RatingsCount: tt.ratings}.Rank()
		if level != tt.level || next != tt.next {
			t.Errorf("%d оценок: звание %d, следующее с %d; ожидалось %d и %d", tt.ratings, level, next, tt.level, tt.next)
		}
	}
}

func TestAuthorProfileBadges(t *testing.T) {
	tests := []struct {
		name string
		prof AuthorProfile
		want []Badge
	}{
		{
			name: "ниже порогов",
			prof: AuthorProfile{
				PioneeredCount:    0,
				PhotoReviewsCount: 0,
				TextReviewsCount:  2,
				DishRatingsCount:  4,
				CitiesRatedCount:  1,
				PlacesAdded:       2,
			},
			want: nil,
		},
		{
			name: "по одному бейджу на границе порога",
			prof: AuthorProfile{PioneeredCount: 1, CitiesRatedCount: 2},
			want: []Badge{BadgePioneer, BadgeTraveler},
		},
		{
			name: "все шесть бейджей",
			prof: AuthorProfile{
				PioneeredCount:    1,
				PhotoReviewsCount: 1,
				TextReviewsCount:  3,
				DishRatingsCount:  5,
				CitiesRatedCount:  2,
				PlacesAdded:       3,
			},
			want: []Badge{BadgePioneer, BadgePhoto, BadgeReviewer, BadgeDishCritic, BadgeTraveler, BadgeMapper},
		},
	}
	for _, tt := range tests {
		if got := tt.prof.Badges(); !slices.Equal(got, tt.want) {
			t.Errorf("%s: получено %v, ожидалось %v", tt.name, got, tt.want)
		}
	}
}

func TestNewBadges(t *testing.T) {
	tests := []struct {
		name          string
		before, after []Badge
		want          []Badge
	}{
		{
			name:   "без изменений",
			before: []Badge{BadgePioneer, BadgePhoto},
			after:  []Badge{BadgePioneer, BadgePhoto},
			want:   nil,
		},
		{
			name:   "открылись новые",
			before: []Badge{BadgePioneer},
			after:  []Badge{BadgePioneer, BadgePhoto, BadgeTraveler},
			want:   []Badge{BadgePhoto, BadgeTraveler},
		},
		{
			name:   "первый бейдж с нуля",
			before: nil,
			after:  []Badge{BadgeMapper},
			want:   []Badge{BadgeMapper},
		},
	}
	for _, tt := range tests {
		if got := NewBadges(tt.before, tt.after); !slices.Equal(got, tt.want) {
			t.Errorf("%s: получено %v, ожидалось %v", tt.name, got, tt.want)
		}
	}
}

func TestPlaceDisplayName(t *testing.T) {
	tests := []struct {
		name  string
		place Place
		lang  Lang
		want  string
	}{
		{
			name:  "грузинское название без алиасов на русском",
			place: Place{Name: "შაურმა ბასა"},
			lang:  LangRU,
			want:  "შაურმა ბასა (Shaurma Basa)",
		},
		{
			name:  "грузинское название без алиасов на английском",
			place: Place{Name: "შაურმა ბასა"},
			lang:  LangEN,
			want:  "შაურმა ბასა (Shaurma Basa)",
		},
		{
			name:  "грузинское название на грузинском без скобок",
			place: Place{Name: "შაურმა ბასა", Aliases: []string{"Shaurma Basa"}},
			lang:  LangKA,
			want:  "შაურმა ბასა",
		},
		{
			name:  "официальный OSM алиас важнее транслита",
			place: Place{Name: "ფუდმენი", Aliases: []string{"Пудмени", "Foodman", "Pudmeni"}},
			lang:  LangRU,
			want:  "ფუდმენი (Foodman)",
		},
		{
			name:  "латиница не получает пару",
			place: Place{Name: "Marge", Aliases: []string{"მარგე"}},
			lang:  LangRU,
			want:  "Marge",
		},
		{
			name:  "кириллица не получает пару",
			place: Place{Name: "Марге", Aliases: []string{"Marge", "მარგე"}},
			lang:  LangEN,
			want:  "Марге",
		},
		{
			name:  "смешанное название не дублируется",
			place: Place{Name: "მაგდა (Magda)", Aliases: []string{"Magda"}},
			lang:  LangRU,
			want:  "მაგდა (Magda)",
		},
	}
	for _, tt := range tests {
		if got := tt.place.DisplayName(tt.lang); got != tt.want {
			t.Errorf("%s: получено %q, ожидалось %q", tt.name, got, tt.want)
		}
	}
}

func TestTransliterateAliases(t *testing.T) {
	tests := []struct {
		name    string
		inName  string
		aliases []string
		want    []string
	}{
		{
			name:    "грузинское название добавляет латиницу и кириллицу",
			inName:  "მარგე",
			aliases: []string{"Marge"},
			want:    []string{"Marge", "Марге"},
		},
		{
			name:    "официальный английский остаётся первым перед транслитом",
			inName:  "ფუდმენი",
			aliases: []string{"Foodman"},
			want:    []string{"Foodman", "Pudmeni", "Пудмени"},
		},
		{
			name:    "грузинский алиас у кириллического названия тоже транслитерируется",
			inName:  "Марге",
			aliases: []string{"მარგე", "Marge"},
			want:    []string{"მარგე", "Marge"},
		},
		{
			name:    "негрузинское название без грузинских алиасов не меняется",
			inName:  "Shawarma House",
			aliases: []string{"Шаурма Хаус"},
			want:    []string{"Шаурма Хаус"},
		},
	}
	for _, tt := range tests {
		if got := TransliterateAliases(tt.inName, tt.aliases, 100); !slices.Equal(got, tt.want) {
			t.Errorf("%s: получено %v, ожидалось %v", tt.name, got, tt.want)
		}
	}
}
