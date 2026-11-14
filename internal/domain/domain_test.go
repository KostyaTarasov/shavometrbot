package domain

import (
	"errors"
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
