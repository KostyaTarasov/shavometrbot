package domain

import (
	"fmt"
	"strconv"
	"strings"
)

const maxPriceMinor = 1_000_000_000

type Money struct {
	Minor    int64
	Currency string
	Digits   int
}

var currencySigns = map[string]string{
	"RUB": "₽", "EUR": "€", "USD": "$", "GBP": "£", "GEL": "₾", "KZT": "₸",
	"TRY": "₺", "UAH": "₴", "AMD": "֏", "BYN": "Br", "ILS": "₪", "THB": "฿",
}

func ParseMoney(s string, c Country) (Money, error) {
	whole, frac, hasFrac := strings.Cut(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), " ", ""), ",", "."), ".")
	bad := fmt.Errorf("%w: цена должна быть числом, например 290 или 12.50", ErrValidation)
	if whole == "" || !digitsOnly(whole) || hasFrac && (len(frac) == 0 || len(frac) > c.Digits || !digitsOnly(frac)) {
		return Money{}, bad
	}
	frac += strings.Repeat("0", c.Digits-len(frac))
	minor, err := strconv.ParseInt(whole+frac, 10, 64)
	if err != nil || minor <= 0 || minor > maxPriceMinor {
		return Money{}, bad
	}
	return Money{Minor: minor, Currency: c.Currency, Digits: c.Digits}, nil
}

func (m Money) String() string {
	sign, ok := currencySigns[m.Currency]
	if !ok {
		sign = m.Currency
	}
	if m.Digits == 0 {
		return fmt.Sprintf("%d %s", m.Minor, sign)
	}
	div := int64(1)
	for range m.Digits {
		div *= 10
	}
	if m.Minor%div == 0 {
		return fmt.Sprintf("%d %s", m.Minor/div, sign)
	}
	return fmt.Sprintf("%d.%0*d %s", m.Minor/div, m.Digits, m.Minor%div, sign)
}

func digitsOnly(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
