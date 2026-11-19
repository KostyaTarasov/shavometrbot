package telegram

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

func assertWidgetHTMLSafe(t *testing.T, name, html string) {
	t.Helper()
	rawLen := len(html)
	if rawLen == 0 || rawLen > 32768 {
		t.Fatalf("размер HTML %s %d байт выходит за пределы 1..32768", name, rawLen)
	}
	if strings.ContainsRune(html, 0) {
		t.Fatalf("HTML %s содержит NUL-байт", name)
	}
	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zw.Write([]byte(html)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > 3900 {
		t.Fatalf("сжатый zlib-9 размер HTML %s %d байт превышает порог 3900 байт", name, buf.Len())
	}
	if !strings.Contains(html, `typeof TelegramWidget !== "undefined"`) {
		t.Errorf("в HTML %s отсутствует проверка typeof TelegramWidget !== \"undefined\"", name)
	}
	lower := strings.ToLower(html)
	for _, external := range []string{"http://", "https://", "<script src", "fetch(", "xmlhttprequest", "websocket", "import("} {
		if strings.Contains(lower, external) {
			t.Errorf("в HTML %s найден внешний запрос или скрипт %q", name, external)
		}
	}
}

func TestWidgetHTMLSizeGuard(t *testing.T) {
	assertWidgetHTMLSafe(t, "виджета оценки", widgetHTML)
	for _, needle := range []string{
		"touch-action: pan-y",
		"setPointerCapture",
		"pointercancel",
		"chatDataChanged",
		"HapticFeedback",
		`request("seen")`,
		`id="thb">↔<`,
		`id="val">★ —<`,
		"score < 10",
		`data-v="25"`,
		`data-v="37"`,
		`data-v="47"`,
		"score <= 31",
		"score <= 42",
		"padding: 0 9px",
		"white-space: pre",
		"--brd:",
	} {
		if !strings.Contains(widgetHTML, needle) {
			t.Errorf("в HTML виджета отсутствует %q", needle)
		}
	}
	for _, forbidden := range []string{
		"opacity",
		"line-clamp",
		"clip-path",
		"position: sticky",
		"text-shadow",
		"box-shadow",
		"oklch",
		"color-mix",
		"innerHTML",
		`id="val">★ 4.5<`,
		`id="thb">4.5<`,
		`id="dec"`,
		`id="inc"`,
	} {
		if strings.Contains(widgetHTML, forbidden) {
			t.Errorf("в HTML виджета найдено запрещённое свойство или старое значение %q", forbidden)
		}
	}
}

func TestRandomWidgetHTMLSizeGuard(t *testing.T) {
	assertWidgetHTMLSafe(t, "виджета случайного места", randomWidgetHTML)
	for _, needle := range []string{
		`typeof TelegramWidget !== "undefined"`,
		"chatDataChanged",
		`request("rnd:" + state.i)`,
		`id="like"`,
		`id="skip"`,
	} {
		if !strings.Contains(randomWidgetHTML, needle) {
			t.Errorf("в HTML случайного места отсутствует %q", needle)
		}
	}
	for _, forbidden := range []string{
		"opacity",
		"line-clamp",
		"clip-path",
		"position: sticky",
		"text-shadow",
		"box-shadow",
		"oklch",
		"color-mix",
		"innerHTML",
	} {
		if strings.Contains(randomWidgetHTML, forbidden) {
			t.Errorf("в HTML случайного места найдено запрещённое свойство %q", forbidden)
		}
	}
}

func TestRandomWidgetChatDataAndQuery(t *testing.T) {
	place := domain.Place{ID: 42, Name: "შაურმა", CityName: "თბილისი", Rating: domain.Rating{Score: 47, Count: 12}}
	spec := randomWidget(domain.LangRU, place)
	_, _, _, raw := spec.params(false)
	var data widgetData
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		t.Fatal(err)
	}
	if data.Kind != "r" || data.ID != 42 || data.Avg != 47 || data.Count != 12 || len(raw) > maxWidgetDataBytes {
		t.Fatalf("неожиданные данные случайного места: %s", raw)
	}
	if data.Labels[0] != tr(domain.LangRU).wRandomHdr || data.Labels[1] != tr(domain.LangRU).wRandomNextLike || data.Labels[2] != tr(domain.LangRU).wRandomNextSkip {
		t.Fatalf("неожиданные подписи кнопок: %+v", data.Labels)
	}
	if id, ok := parseRandomWidgetQuery("rnd:42"); !ok || id != 42 {
		t.Fatalf("разбор запроса следующего места: %d, %v", id, ok)
	}
	for _, bad := range []string{"", "rnd", "rnd:0", "rnd:x:42", "r:42:50"} {
		if _, ok := parseRandomWidgetQuery(bad); ok {
			t.Errorf("ожидался отказ для %q", bad)
		}
	}
}

func TestChatDataGeorgianByteLimitGuard(t *testing.T) {
	longGeorgianName := strings.Repeat("შაურმა ", 20)
	longGeorgianAddr := strings.Repeat("თბილისი, რუსთაველის გამზირი ", 15)
	p := domain.Place{
		ID:       987654,
		Name:     longGeorgianName,
		CityName: "თბილისი",
		Address:  longGeorgianAddr,
		Rating:   domain.Rating{Score: 48, Count: 1234},
	}
	spec := placeWidget(domain.LangKA, p, 47)
	spec.errText = tr(domain.LangKA).rateLimitText
	chatData := buildChatData(*spec, true)
	if len(chatData) > 1024 {
		t.Fatalf("chat_data %d байт превышает лимит 1024 байта", len(chatData))
	}
	if !utf8.ValidString(chatData) {
		t.Fatal("chat_data содержит некорректный UTF-8")
	}
	var parsed widgetData
	if err := json.Unmarshal([]byte(chatData), &parsed); err != nil {
		t.Fatalf("некорректный JSON chat_data: %v", err)
	}
	if parsed.Kind != "p" || parsed.ID != 987654 || parsed.Avg != 48 || parsed.MyScore != 47 || parsed.Probe != 1 ||
		parsed.Labels[0] != tr(domain.LangKA).wPresetMeh || parsed.Labels[1] != tr(domain.LangKA).wPresetOkay || parsed.Labels[2] != tr(domain.LangKA).wPresetGreat ||
		parsed.Labels[7] != tr(domain.LangKA).wDragHint {
		t.Fatalf("неожиданное содержимое chat_data: %+v", parsed)
	}
}

func TestChatDataEscapedByteLimitGuard(t *testing.T) {
	name := strings.TrimSpace(strings.Repeat("A&B ", 24))
	p := domain.Place{
		ID:       23,
		Name:     name,
		CityName: "თბილისი",
		Address:  strings.TrimSpace(strings.Repeat("A&B ", 50)),
		Rating:   domain.Rating{Score: 48, Count: 20},
	}
	for _, lang := range []domain.Lang{domain.LangRU, domain.LangEN, domain.LangKA} {
		t.Run(string(lang), func(t *testing.T) {
			spec := placeWidget(lang, p, 47)
			spec.errText = tr(lang).rateLimitText
			raw := buildChatData(*spec, true)
			if len(raw) > maxWidgetDataBytes || !utf8.ValidString(raw) {
				t.Fatalf("данные с экранированием: %d байт, требуется корректный UTF-8 до %d байт", len(raw), maxWidgetDataBytes)
			}
			var data widgetData
			if err := json.Unmarshal([]byte(raw), &data); err != nil {
				t.Fatal(err)
			}
			if data.ID != p.ID || data.Title != name || data.MyScore != 47 || data.Probe != 1 ||
				data.Err != truncateUTF8Bytes(spec.errText, maxErrBytes) || data.Labels[8] != tr(lang).internalErrorText {
				t.Fatalf("при сокращении потерялись данные карточки: %+v", data)
			}
		})
	}
}

func TestParseWidgetQuery(t *testing.T) {
	for _, tc := range []struct {
		raw   string
		kind  string
		id    int64
		score domain.Score
		ok    bool
	}{
		{raw: "r:15:44", kind: "p", id: 15, score: 44, ok: true},
		{raw: "r:p:15:50", kind: "p", id: 15, score: 50, ok: true},
		{raw: "r:d:8:37", kind: "d", id: 8, score: 37, ok: true},
		{raw: "seen", ok: false},
		{raw: "r:0:44", ok: false},
		{raw: "r:15:9", ok: false},
		{raw: "r:15:51", ok: false},
		{raw: "r:x:15:44", ok: false},
	} {
		kind, id, score, ok := parseWidgetQuery(tc.raw)
		if ok != tc.ok || kind != tc.kind || id != tc.id || score != tc.score {
			t.Errorf("parseWidgetQuery(%q) = (%q, %d, %d, %v), ожидалось (%q, %d, %d, %v)",
				tc.raw, kind, id, score, ok, tc.kind, tc.id, tc.score, tc.ok)
		}
	}
}

func TestListWidgetHTMLSizeGuard(t *testing.T) {
	assertWidgetHTMLSafe(t, "виджета списка", listWidgetHTML)
	for _, needle := range []string{
		"text-overflow: ellipsis",
		"chatDataChanged",
		"HapticFeedback",
		`request("seen")`,
		"--brd:",
		"fitTitle",
	} {
		if !strings.Contains(listWidgetHTML, needle) {
			t.Errorf("в HTML виджета списка отсутствует %q", needle)
		}
	}
	for _, forbidden := range []string{
		"opacity",
		"line-clamp",
		"clip-path",
		"position: sticky",
		"text-shadow",
		"box-shadow",
		"oklch",
		"color-mix",
		"innerHTML",
	} {
		if strings.Contains(listWidgetHTML, forbidden) {
			t.Errorf("в HTML виджета списка найдено запрещённое свойство %q", forbidden)
		}
	}
}

func TestListWidgetGeorgianByteLimitGuard(t *testing.T) {
	longGeoName := strings.Repeat("გლდანის საფირმო შაურმა & გრილი ", 6)
	longGeoAddr := strings.Repeat("თბილისი, რუსთაველის გამზირი ", 6)
	var places []domain.Place
	var dishes []domain.Dish
	price := domain.Money{Minor: 1650, Currency: "GEL", Digits: 2}
	for i := 1; i <= 5; i++ {
		cnt := 320
		if i == 1 {
			cnt = 1
		}
		places = append(places, domain.Place{
			ID:       int64(100 + i),
			Name:     longGeoName,
			Address:  longGeoAddr,
			Distance: 1250,
			Rating:   domain.Rating{Score: 48, Count: cnt},
		})
		dishes = append(dishes, domain.Dish{
			ID:        int64(200 + i),
			PlaceID:   int64(100 + i),
			PlaceName: longGeoName,
			Name:      longGeoName,
			Price:     &price,
			Distance:  1250,
			Rating:    domain.Rating{Score: 49, Count: cnt},
		})
	}
	places[1].OSMID, places[1].Rating = 777, domain.Rating{}

	var geoCities []domain.CityStat
	for i := 1; i <= 7; i++ {
		geoCities = append(geoCities, domain.CityStat{City: domain.City{ID: int64(i), Name: longGeoName}, Places: 1000})
	}
	if data := buildListChatData(*citiesListWidget(domain.LangKA, geoCities, 300).list, true); len(data) > maxWidgetDataBytes || !strings.Contains(data, `"m":"k"`) {
		t.Fatalf("chat_data списка городов: %d байт", len(data))
	}

	citySpec := cityListWidget(domain.LangKA, domain.City{ID: 77, Name: strings.Repeat("თბილისი ", 10)}, places, 42)
	_, _, _, cityData := citySpec.params(true)
	if len(cityData) > 1024 || !utf8.ValidString(cityData) {
		t.Fatalf("chat_data города %d байт или некорректный UTF-8", len(cityData))
	}
	var parsedCity listWidgetData
	if err := json.Unmarshal([]byte(cityData), &parsedCity); err != nil || len(parsedCity.Items) != 5 || parsedCity.Total != 42 || parsedCity.Probe != 1 {
		t.Fatalf("некорректный JSON chat_data города: %+v, err=%v", parsedCity, err)
	}
	if parsedCity.UI == nil || parsedCity.UI[7] != tr(domain.LangKA).fewRatings || parsedCity.UI[8] != tr(domain.LangKA).wWaitHint || parsedCity.Items[0].Count != 1 {
		t.Fatalf("неожиданная локализация мало оценок или подсказки ожидания в UI виджета: ui=%+v item0=%+v", parsedCity.UI, parsedCity.Items[0])
	}
	if !strings.HasPrefix(parsedCity.Items[1].Name, osmUncertainIcon) {
		t.Fatalf("пометка обрезалась в списке города: %+v", parsedCity.Items[1])
	}

	nearSpec := nearbyListWidget(domain.LangKA, "ABCDEFGHIJKLMNOPQRSTUVWXYZ", places, 18, true)
	_, _, _, nearData := nearSpec.params(false)
	if len(nearData) > 1024 || !utf8.ValidString(nearData) {
		t.Fatalf("chat_data рядом %d байт или некорректный UTF-8", len(nearData))
	}
	var parsedNear listWidgetData
	if err := json.Unmarshal([]byte(nearData), &parsedNear); err != nil || parsedNear.Ref != "ABCDEFGHIJKLMNOPQRSTUVWXYZ" ||
		parsedNear.ShortTitle != tr(domain.LangKA).wNearbyExtShortHdr || len(parsedNear.Items) != 5 {
		t.Fatalf("ожидалась идентификатор без координат ABCDEFGHIJKLMNOPQRSTUVWXYZ и короткий заголовок, получено: %+v err=%v", parsedNear, err)
	}
	nearShortSpec := nearbyListWidget(domain.LangRU, "ABCDEFGHIJKLMNOPQRSTUVWXYZ", places, 5, false)
	_, _, _, nearShortData := nearShortSpec.params(false)
	var parsedNearShort listWidgetData
	if err := json.Unmarshal([]byte(nearShortData), &parsedNearShort); err != nil || parsedNearShort.ShortTitle != tr(domain.LangRU).wNearbyShortHdr {
		t.Fatalf("ожидался короткий заголовок рядом %q, получено: %+v err=%v", tr(domain.LangRU).wNearbyShortHdr, parsedNearShort, err)
	}
	if item := parsedNear.Items[1]; !strings.HasPrefix(item.Name, osmUncertainIcon) || !strings.HasPrefix(item.Sub, "1.2 ") {
		t.Fatalf("пометка или число перед единицей расстояния обрезались в списке рядом: %+v", item)
	}

	dishPage := marshalListWidgetData(listWidgetData{
		Mode:  "n",
		Ref:   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		Tab:   "d",
		Sort:  1,
		Page:  2,
		Total: 19,
		Items: dishListRows(domain.LangKA, dishes, true),
	})
	if len(dishPage) > 1024 || !utf8.ValidString(dishPage) {
		t.Fatalf("ответ страницы блюд %d байт или некорректный UTF-8", len(dishPage))
	}
}

func TestParseListAndOpenWidgetQuery(t *testing.T) {
	if lq, ok := parseListWidgetQuery("l:c:7:d:1:2"); !ok || lq.mode != "c" || lq.city != 7 || lq.tab != "d" || lq.sort != 1 || lq.page != 2 {
		t.Fatalf("разбор запроса города: %+v, %v", lq, ok)
	}
	if lq, ok := parseListWidgetQuery("l:n:ABCDEFGHIJKLMNOPQRSTUVWXYZ:p:0:1"); !ok || lq.mode != "n" || lq.tab != "p" || lq.page != 1 {
		t.Fatalf("разбор запроса рядом: %+v, %v", lq, ok)
	}
	if lq, ok := parseListWidgetQuery("l:nx:ABCDEFGHIJKLMNOPQRSTUVWXYZ:d:1:0"); !ok || lq.mode != "nx" || lq.tab != "d" || lq.sort != 1 {
		t.Fatalf("разбор расширенного запроса рядом: %+v, %v", lq, ok)
	}
	if lq, ok := parseListWidgetQuery("l:c:7:p:3:0"); !ok || lq.sort != sortSecondary|sortConfirmedOnly {
		t.Fatalf("разбор фильтра вместе с сортировкой: %+v, %v", lq, ok)
	}
	if lq, ok := parseListWidgetQuery("l:k:0:p:0:3"); !ok || lq.mode != "k" || lq.page != 3 {
		t.Fatalf("разбор запроса списка городов: %+v, %v", lq, ok)
	}
	for _, bad := range []string{"", "l:c:0:p:0:0", "l:c:7:x:0:0", "l:c:7:p:4:0", "l:n:999999:0:p:0:0", "l:k:1:p:0:0", "l:k:0:d:0:0", "l:k:0:p:1:0", strings.Repeat("a", 65)} {
		if _, ok := parseListWidgetQuery(bad); ok {
			t.Errorf("ожидался отказ для %q", bad)
		}
	}
	if kind, id, ok := parseOpenWidgetQuery("o:d:42"); !ok || kind != "d" || id != 42 {
		t.Fatalf("разбор открытия карточки: %q %d %v", kind, id, ok)
	}
	if kind, id, ok := parseOpenWidgetQuery("o:c:7"); !ok || kind != "c" || id != 7 {
		t.Fatalf("разбор открытия города: %q %d %v", kind, id, ok)
	}
	if _, _, ok := parseOpenWidgetQuery("o:x:42"); ok {
		t.Fatal("ожидался отказ для неизвестного типа карточки")
	}

	longText := "🏆 <b>Тбилиси</b>\n\n" + strings.Repeat("1. Очень длинное название заведения с оценкой ★4.9 (120)\n", 30)
	trimmed := widgetCaption(longText)
	if utf8.RuneCountInString(trimmed) > maxCaptionRunes || !strings.HasPrefix(trimmed, "🏆 <b>Тбилиси</b>") {
		t.Fatalf("некорректная обрезка подписи виджета: len=%d text=%q", utf8.RuneCountInString(trimmed), trimmed)
	}
}

func TestListControlsOnlyConfirmedToggle(t *testing.T) {
	rows := listControls(domain.LangRU, listWidgetData{Mode: "c", Ref: "7", Tab: "p", Sort: sortSecondary, Total: 5})
	chip := rows[1][0]
	if chip.Text != tr(domain.LangRU).btnOnlyConfirmed || chip.CallbackData != "l:c:7:p:3:0" {
		t.Fatalf("фильтр выключен, ожидалось включение с сохранением сортировки: %+v", chip)
	}
	rows = listControls(domain.LangRU, listWidgetData{Mode: "c", Ref: "7", Tab: "p", Sort: sortConfirmedOnly, Total: 5})
	if !strings.HasPrefix(rows[1][0].Text, "✓ ") || rows[1][0].CallbackData != "l:c:7:p:0:0" {
		t.Fatalf("фильтр включён: повторное нажатие выключает: %+v", rows)
	}
	for _, row := range listControls(domain.LangRU, listWidgetData{Mode: "c", Ref: "7", Tab: "d", Total: 5}) {
		if row[0].Text == tr(domain.LangRU).btnOnlyConfirmed {
			t.Fatal("на вкладке блюд фильтр не нужен")
		}
	}
}

func TestGeorgianPlaceWidgets(t *testing.T) {
	place := domain.Place{
		ID:       9,
		Name:     "შაურმა ბასა",
		CityName: "Тбилиси",
	}
	if spec := placeWidget(domain.LangRU, place, 0); spec.title != "შაურმა ბასა (Shaurma Basa)" {
		t.Fatalf("заголовок виджета оценки на ru: %q", spec.title)
	}
	if spec := placeWidget(domain.LangKA, place, 0); spec.title != "შაურმა ბასა" {
		t.Fatalf("заголовок виджета оценки на ka: %q", spec.title)
	}
	if rows := placeListRows(domain.LangEN, []domain.Place{place}, false); rows[0].Name != "შაურმა ბასა (Shaurma Basa)" {
		t.Fatalf("элемент списка на en: %q", rows[0].Name)
	}
	if rows := placeListRows(domain.LangKA, []domain.Place{place}, false); rows[0].Name != "შაურმა ბასა" {
		t.Fatalf("элемент списка на ka: %q", rows[0].Name)
	}
}

func TestWidgetRequestPayloadByteLimit(t *testing.T) {
	maxRef := strings.Repeat("Z", 32)
	for _, payload := range []string{
		"seen",
		"r:p:9223372036854775807:50",
		"r:d:9223372036854775807:50",
		"l:nx:" + maxRef + ":p:3:999",
		"o:p:9223372036854775807",
		"o:d:9223372036854775807",
	} {
		if len(payload) == 0 || len(payload) > 64 {
			t.Errorf("длина запроса виджета %q = %d байт, допустимо 1..64", payload, len(payload))
		}
	}
}
