package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

var georgianLatin = map[rune]string{
	'ა': "a",
	'ბ': "b",
	'გ': "g",
	'დ': "d",
	'ე': "e",
	'ვ': "v",
	'ზ': "z",
	'თ': "t",
	'ი': "i",
	'კ': "k",
	'ლ': "l",
	'მ': "m",
	'ნ': "n",
	'ო': "o",
	'პ': "p",
	'ჟ': "zh",
	'რ': "r",
	'ს': "s",
	'ტ': "t",
	'უ': "u",
	'ფ': "p",
	'ქ': "k",
	'ღ': "gh",
	'ყ': "q",
	'შ': "sh",
	'ჩ': "ch",
	'ც': "ts",
	'ძ': "dz",
	'წ': "ts",
	'ჭ': "ch",
	'ხ': "kh",
	'ჯ': "j",
	'ჰ': "h",
}

var georgianCyrillic = map[rune]string{
	'ა': "а",
	'ბ': "б",
	'გ': "г",
	'დ': "д",
	'ე': "е",
	'ვ': "в",
	'ზ': "з",
	'თ': "т",
	'ი': "и",
	'კ': "к",
	'ლ': "л",
	'მ': "м",
	'ნ': "н",
	'ო': "о",
	'პ': "п",
	'ჟ': "ж",
	'რ': "р",
	'ს': "с",
	'ტ': "т",
	'უ': "у",
	'ფ': "п",
	'ქ': "к",
	'ღ': "г",
	'ყ': "к",
	'შ': "ш",
	'ჩ': "ч",
	'ც': "ц",
	'ძ': "дз",
	'წ': "ц",
	'ჭ': "ч",
	'ხ': "х",
	'ჯ': "дж",
	'ჰ': "х",
}

func hasScript(s string, table *unicode.RangeTable) bool {
	for _, r := range s {
		if unicode.Is(table, r) {
			return true
		}
	}
	return false
}

func GeorgianToLatin(s string) string {
	return transliterateGeorgian(s, georgianLatin)
}

func GeorgianToCyrillic(s string) string {
	return transliterateGeorgian(s, georgianCyrillic)
}

func transliterateGeorgian(s string, table map[rune]string) string {
	var b strings.Builder
	b.Grow(len(s))
	wordStart := true
	for _, r := range s {
		mapped, ok := table[r]
		if !ok {
			b.WriteRune(r)
			wordStart = !unicode.IsLetter(r) && !unicode.IsDigit(r)
			continue
		}
		if wordStart {
			first, size := utf8.DecodeRuneInString(mapped)
			b.WriteRune(unicode.ToUpper(first))
			b.WriteString(mapped[size:])
			wordStart = false
			continue
		}
		b.WriteString(mapped)
	}
	return strings.TrimSpace(b.String())
}

func TransliterateAliases(name string, aliases []string, maxLen int) []string {
	out := make([]string, 0, len(aliases)+2)
	seen := make(map[string]bool, len(aliases)+4)
	if norm := strings.Join(strings.Fields(name), " "); norm != "" {
		seen[strings.ToLower(norm)] = true
	}
	var georgianSources []string
	if hasScript(name, unicode.Georgian) {
		georgianSources = append(georgianSources, name)
	}
	for _, alias := range aliases {
		norm := strings.Join(strings.Fields(alias), " ")
		if norm == "" {
			continue
		}
		key := strings.ToLower(norm)
		if !seen[key] {
			out = append(out, norm)
			seen[key] = true
		}
		if hasScript(norm, unicode.Georgian) {
			georgianSources = append(georgianSources, norm)
		}
	}
	for _, src := range georgianSources {
		for _, candidate := range []string{GeorgianToLatin(src), GeorgianToCyrillic(src)} {
			norm := strings.Join(strings.Fields(candidate), " ")
			if norm == "" || (maxLen > 0 && utf8.RuneCountInString(norm) > maxLen) {
				continue
			}
			key := strings.ToLower(norm)
			if !seen[key] {
				out = append(out, norm)
				seen[key] = true
			}
		}
	}
	return out
}

func (p Place) LatinName() string {
	if !hasScript(p.Name, unicode.Georgian) || hasScript(p.Name, unicode.Latin) || hasScript(p.Name, unicode.Cyrillic) {
		return ""
	}
	for _, alias := range p.Aliases {
		a := strings.TrimSpace(alias)
		if a != "" && hasScript(a, unicode.Latin) && !hasScript(a, unicode.Georgian) {
			return a
		}
	}
	return GeorgianToLatin(p.Name)
}

func (p Place) DisplayName(lang Lang) string {
	if lang == LangKA {
		return p.Name
	}
	en := p.LatinName()
	if en == "" {
		return p.Name
	}
	return p.Name + " (" + en + ")"
}

func (d Dish) DisplayPlaceName(lang Lang) string {
	return Place{Name: d.PlaceName, Aliases: d.PlaceAliases}.DisplayName(lang)
}

func (u UserRating) DisplayName(lang Lang) string {
	if !u.Place {
		return u.Name
	}
	return Place{Name: u.Name, Aliases: u.Aliases}.DisplayName(lang)
}

func (u UserRating) DisplayContext(lang Lang) string {
	if u.Place {
		return u.Context
	}
	return Place{Name: u.Context, Aliases: u.Aliases}.DisplayName(lang)
}
