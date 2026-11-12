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

func TestWidgetHTMLSizeGuard(t *testing.T) {
	rawLen := len(widgetHTML)
	if rawLen == 0 || rawLen > 32768 {
		t.Fatalf("размер HTML виджета %d байт выходит за пределы 1..32768", rawLen)
	}
	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zw.Write([]byte(widgetHTML)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if buf.Len() > 3900 {
		t.Fatalf("сжатый zlib-9 размер HTML виджета %d байт превышает порог 3900 байт", buf.Len())
	}
	for _, needle := range []string{
		"touch-action: pan-y",
		"setPointerCapture",
		"pointercancel",
		"chatDataChanged",
		"HapticFeedback",
		`request("seen")`,
	} {
		if !strings.Contains(widgetHTML, needle) {
			t.Errorf("в HTML виджета отсутствует %q", needle)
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
		Google:   &domain.GoogleInfo{Rating: domain.Rating{Score: 46, Count: 500}},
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
	if parsed.Kind != "p" || parsed.ID != 987654 || parsed.Avg != 48 || parsed.GoogleAvg != 46 || parsed.MyScore != 47 || parsed.Probe != 1 {
		t.Fatalf("неожиданное содержимое chat_data: %+v", parsed)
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
