package domain

import (
	"errors"
	"testing"
)

func TestParseScore(t *testing.T) {
	tests := []struct {
		in   string
		want Score
		ok   bool
	}{
		{"4", 40, true},
		{"4.4", 44, true},
		{" 4,4 ", 44, true},
		{"1.0", 10, true},
		{"5", 50, true},
		{"5.1", 0, false},
		{"0.9", 0, false},
		{"4.45", 0, false},
		{"4.", 0, false},
		{"44", 0, false},
		{"-1", 0, false},
		{"четыре", 0, false},
	}
	for _, tt := range tests {
		got, err := ParseScore(tt.in)
		if tt.ok != (err == nil) || got != tt.want {
			t.Errorf("ParseScore(%q) = %v, %v", tt.in, got, err)
		}
		if err != nil && !errors.Is(err, ErrValidation) {
			t.Errorf("ParseScore(%q): ошибка не валидации: %v", tt.in, err)
		}
	}
	if s := Score(44).String(); s != "4.4" {
		t.Errorf("Score(44) = %q", s)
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
