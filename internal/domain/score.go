package domain

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	MinScore Score = 10
	MaxScore Score = 50
)

type Score int16

func ParseScore(s string) (Score, error) {
	whole, frac, hasFrac := strings.Cut(strings.ReplaceAll(strings.TrimSpace(s), ",", "."), ".")
	w, err := strconv.Atoi(whole)
	if err != nil || len(whole) != 1 {
		return 0, fmt.Errorf("%w: оценка должна быть числом от 1 до 5", ErrValidation)
	}
	f := 0
	if hasFrac {
		if len(frac) != 1 || frac[0] < '0' || frac[0] > '9' {
			return 0, fmt.Errorf("%w: после запятой нужна одна цифра", ErrValidation)
		}
		f = int(frac[0] - '0')
	}
	score := Score(w*10 + f)
	if score < MinScore || score > MaxScore {
		return 0, fmt.Errorf("%w: оценка должна быть от 1 до 5", ErrValidation)
	}
	return score, nil
}

func (s Score) String() string { return fmt.Sprintf("%d.%d", s/10, s%10) }
