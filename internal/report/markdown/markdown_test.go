package markdown

import (
	"html"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/parser"
	"github.com/MrKzya/statistiks/internal/report"
)

func TestMarkdownFormat(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{number(0), "0"},
		{number(999), "999"},
		{number(1200000), "1 200 000"},
		{number(-1024), "-1 024"},

		{decimal(12345.6), "12 345,60"},
		{decimal(math.NaN()), "—"},
		{decimal(math.Inf(1)), "—"},

		{percent(1, 3), "33,33%"},
		{percent(0, 0), "0,00%"},
		{placeLabel(4), "4"},
		{report.FormatGapDays(1001*24*time.Hour, number), "1 001 день 00:00:00"},

		{mdAwardValue(awards.Award{Value: 12001, Unit: "сообщений"}), "12 001 сообщение"},

		{mdAwardValue(awards.Award{Value: 1028.91, Unit: "символов в среднем"}), "1 028,91 символа в среднем"},

		{mdAwardValue(awards.Award{Value: 3601, Unit: "секунд голосовых"}), "01:00:01 голосовых"},
	} {
		if tc.got != tc.want {
			t.Errorf("Получено %q, ожидалось %q", tc.got, tc.want)
		}
	}
}

func TestMarkdownBars(t *testing.T) {
	for _, tc := range []struct {
		n, max int
		want   string
	}{
		{0, 0, ""}, {0, 10, ""}, {1, 1000, "▏"}, {1, 2, strings.Repeat("█", 10)}, {7, 7, strings.Repeat("█", 20)}, {8, 7, strings.Repeat("█", 20)},
	} {
		if got := bar(tc.n, tc.max); got != tc.want {
			t.Errorf("%d/%d: %q", tc.n, tc.max, got)
		}
	}
	var buf strings.Builder
	m := markdown{w: &buf, level: 3}
	m.chart("Часы", "Время", nil, nil, 0)
	m.chart("Часы", "Время", []string{"00:00"}, []int{0}, 0)
	if !strings.Contains(buf.String(), "| 00:00 | 0 |  |") || strings.Contains(buf.String(), "`") {
		t.Error(buf.String())
	}
}

func TestMarkdownEscape(t *testing.T) {
	value := "Ира👩‍💻 | ` *_ [фото](https://bad.example) ![x] <img src=x> &lt; \\"
	if got := mdEscape("Имя\nс\u202eпрефиксом"); got != "Имя спрефиксом" {
		t.Errorf("Остались управляющие символы: %q", got)
	}
	escaped := mdEscape(value)
	if strings.ContainsAny(escaped, "<>|[]*_!`\\") || html.UnescapeString(escaped) != value {
		t.Fatal(escaped)
	}
	if got := mdEscape("name@example.org"); got != "name&#64;<!-- -->example&#46;org" {
		t.Errorf("Почта может стать ссылкой: %s", got)
	}
}

func TestWrite(t *testing.T) {
	chat, err := parser.Load("../testdata/chat.json")
	if err != nil {
		t.Fatal(err)
	}
	render := func(chat model.Chat, options report.Options) string {
		t.Helper()
		data, err := report.Prepare(chat, options)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		Write(&out, data)
		return out.String()
	}
	full := render(chat, report.Options{Top: 10})
	for _, want := range []string{
		"Олег №1", "Олег №2", "Неизвестный участник", "Фирменные фразы",
		"| Ира ↔ Олег №1 | 2 | 1 | **3** |", "**Всего номинаций: 18**",
		"Распределение времени ответа", "Самая долгая пауза",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("Не найдено %q", want)
		}
	}
	if strings.Count(full, "<details>") != 3 {
		t.Error("Ожидались три карточки")
	}
	personal := render(chat, report.Options{Top: 1, User: "a"})
	if strings.Contains(personal, "<details>") || !strings.Contains(personal, "**Участник:** Ира") ||
		!strings.Contains(personal, "| Доля сообщений | 71,43% |") {
		t.Error("Ошибка личного отчёта")
	}
	partial := render(chat, report.Options{Top: 1, Activity: true, Behavior: true})
	if strings.Contains(partial, "(#awards)") || !strings.Contains(partial, "Личные стрики") ||
		strings.Count(partial, "<details>") != 3 {
		t.Error("Ошибка выбора разделов")
	}
	empty := render(model.Chat{}, report.Options{Top: 10})
	if !strings.Contains(empty, "Нет данных о диалогах.") || strings.Contains(empty, "(#users)") {
		t.Error("Ошибка пустого отчёта")
	}
	anonymous := render(model.Chat{Messages: []model.Message{{Type: "message"}}}, report.Options{Top: 10})
	if !strings.Contains(anonymous, "Без имени") || !strings.Contains(anonymous, "Нет данных об активности.") {
		t.Error("Ошибка отчёта без ID")
	}
}
