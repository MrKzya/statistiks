package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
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
		{formatGapDays(1001*24*time.Hour, number), "1 001 день 00:00:00"},

		{mdAwardValue(Award{Value: 12001, Unit: "сообщений"}), "12 001 сообщение"},

		{mdAwardValue(Award{Value: 1028.91, Unit: "символов в среднем"}), "1 028,91 символа в среднем"},

		{mdAwardValue(Award{Value: 3601, Unit: "секунд голосовых"}), "01:00:01 голосовых"},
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
	escaped := mdEscape(value)
	if strings.ContainsAny(escaped, "<>|[]*_!`\\") || html.UnescapeString(escaped) != value {
		t.Fatal(escaped)
	}
	if got := mdEscape("name@example.org"); got != "name&#64;<!-- -->example&#46;org" {
		t.Errorf("Почта может стать ссылкой: %s", got)
	}
	value += "\r\n</summary>\u202e\u2066\u0001\u2028# Подмена"
	data, err := json.Marshal(Chat{Name: value, Type: value, Messages: []Message{
		{Type: "message", From: value, FromID: "privateID", ForwardedFrom: value, ViaBot: value,
			Reactions: []Reaction{{Emoji: value, Count: 1, Recent: []RecentReaction{{FromID: "privateOther"}}}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	out := runCLI(t, string(data), 0, "-format", "md")
	checkMarkdown(t, out)
	for _, s := range []string{"<img", "https://bad", "privateID", "privateOther", "\u202e", "\u2066", "\u0001", "\u2028", "\n# Подмена"} {
		if strings.Contains(out, s) {
			t.Errorf("Небезопасный фрагмент %q", s)
		}
	}
	if strings.Count(out, "</summary>") != 1 || !strings.Contains(out, "Ира👩‍💻") {
		t.Error("Повреждена карточка участника")
	}
}

// Проверяем структуру таблиц, ссылки и раскрывающиеся блоки
func checkMarkdown(t *testing.T, out string) {
	t.Helper()
	checkTestOutput(t, out)
	if !utf8.ValidString(out) || !strings.HasPrefix(out, "# 📊 ") || !strings.HasSuffix(out, " v"+version+"*\n") {
		t.Fatal("Повреждены заголовок, кодировка или подпись")
	}
	anchors := regexp.MustCompile(`<a id="([a-z]+)"></a>\n\n## ([^\n]+)`).FindAllStringSubmatch(out, -1)
	if len(anchors) < 2 || anchors[0][1] != "contents" || len(anchors) != strings.Count(out, "\n## ") {
		t.Fatal("Неверные заголовки")
	}
	for _, a := range anchors[1:] {
		if strings.Count(out, "- ["+a[2]+"](#"+a[1]+")") != 1 {
			t.Errorf("Нет ссылки на %s", a[1])
		}
	}
	if strings.Count(out, "](#contents)") != len(anchors)-1 || strings.Count(out, "](#") != 2*(len(anchors)-1) {
		t.Error("Лишние ссылки или нет возврата")
	}
	if strings.Count(out, "<details>") != strings.Count(out, "</details>") {
		t.Error("Не закрыта карточка")
	}
	separator := regexp.MustCompile(`^\|(?:---:?\|)+$`)
	width, rows := 0, 0
	for i, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "|") {
			if rows > 0 && rows < 3 {
				t.Errorf("Неполная таблица перед строкой %d", i+1)
			}
			rows = 0
			continue
		}
		if rows == 0 {
			width = strings.Count(line, "|")
		}
		if strings.Count(line, "|") != width || !strings.HasSuffix(line, "|") || (rows == 1 && !separator.MatchString(line)) {
			t.Errorf("Повреждена строка %d: %s", i+1, line)
		}
		rows++
	}
}

func TestMarkdownFull(t *testing.T) {
	out := runCLI(t, groupChat, 0, "-format", "md")
	checkMarkdown(t, out)
	if out != runCLI(t, groupChat, 0, "-format", "md") {
		t.Fatal("Повторная генерация изменила отчёт")
	}
	if strings.Count(out, "<details>") != 2 {
		t.Error("Нет карточек обоих участников")
	}
	for _, s := range []string{
		"Сравнение участников",
		"Рекорды активности",
		"Общий стрик",
		"Совместный стрик",
		"Самая долгая пауза",
		"Пиковая активность",
		"Активность по часам",
		"Активность по дням недели",
		"Активность по месяцам",
		"Активность по годам",
		"Распределение времени ответа",
		"Инициативность",
		"Серии сообщений",
		"Ссылки",
		"Стиль общения",
		"Кому чаще отвечает",
		"Кому чаще всего ставит реакции",
		"| Влад ↔ Миша | 2 | 1 | **3** |",
		"🤝 Неразлучные",
		"Рейтинг по количеству наград",
	} {
		if !strings.Contains(out, s) {
			t.Errorf("Нет %s", s)
		}
	}
	text := runCLI(t, groupChat, 0)
	for _, label := range []string{
		"Текстовых сообщений",
		"Слов",
		"Символов",
		"Фотографий",
		"Получено реакций",
		"Активных дней",
		"Всего диалогов",
		"Всего взаимодействий",
		"Уникальных пар",
	} {
		_, tail, ok := strings.Cut(text, label+": ")
		n, _, _ := strings.Cut(tail, "\n")
		if !ok || !strings.Contains(out, label+" | "+n+" |") {
			t.Errorf("Не совпадает %s (%s)", label, n)
		}
	}
}

func TestMarkdownSections(t *testing.T) {
	for _, personal := range []bool{false, true} {
		for mask := range 8 {
			args := []string{"-format", "md", "-input", "chat.json", "-from", "01.01.2026", "-to", "01.01.2026", "-top", "1"}
			if personal {
				args = append(args, "-user", "мИша")
			}
			for i, flag := range []string{"-activity", "-behavior", "-awards"} {
				if mask&(1<<i) != 0 {
					args = append(args, flag)
				}
			}
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				out := runCLI(t, groupChat, 0, args...)
				checkMarkdown(t, out)
				full := mask == 0
				activity, behavior, awards := full || mask&1 != 0, full || mask&2 != 0, full || mask&4 != 0
				for token, want := range map[string]bool{
					"(#activity)": activity, "(#behavior)": behavior, "(#interactions)": behavior, "(#awards)": awards,
					"(#text)": full, "(#overview)": full, "(#users)": full && !personal, "(#compare)": full && !personal,
					"<details>": !personal && behavior, "02.01.2026": false, "Инициатор": awards && !personal,
					"Фотограф | Миша": awards, "Болтун | Миша": awards, "Болтун | Влад": awards && !personal,
					"Самый быстрый ответ | 00:00:10": behavior, "Рейтинг по количеству наград": awards && !personal,
					"10:00 | 6 |": activity && !personal,
				} {
					if strings.Contains(out, token) != want {
						t.Errorf("%q, ожидалось наличие: %t", token, want)
					}
				}
				if personal && activity && !strings.Contains(out, "10:00 | 3 |") {
					t.Error("Не отфильтрована личная активность")
				}
				if full {
					_, tail, _ := strings.Cut(out, "### Популярные слова без стоп-слов\n\n")
					table, _, _ := strings.Cut(tail, "\n\n")
					if strings.Count(table, "\n") != 2 {
						t.Errorf("Неверный размер рейтинга: %s", table)
					}
				}
			})
		}
	}
}

func TestMarkdownEdgeCases(t *testing.T) {
	for _, tc := range []struct{ name, data, want string }{
		{"пустой", `{}`, "Нет сообщений с корректной датой"},
		{"без текста", `{"messages":[{"type":"message","from":"Иван","from_id":"1","photo":"x"}]}`, "Нет текстовых сообщений"},
		{"без имени", `{"messages":[{"type":"message"}]}`, "Без имени"},
		{"одинаковые имена", strings.ReplaceAll(groupChat, "Миша", "Влад"), "Влад №2"},
		{"нет времени", strings.ReplaceAll(groupChat, "date_unixtime", "missing"), "Нет данных о поведении"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := runCLI(t, tc.data, 0, "-format=md")
			checkMarkdown(t, out)
			if !strings.Contains(out, tc.want) {
				t.Errorf("Нет %q", tc.want)
			}
		})
	}
}

func TestMarkdownSignatures(t *testing.T) {
	var messages []string
	for i := range 6 {
		messages = append(messages, fmt.Sprintf(`{"id":%d,"type":"message","from_id":"a","text":"рыжая лисица"}`, i))
	}
	messages = append(messages, `{"type":"message","from_id":"b","text":"один два три четыре пять шесть семь восемь девять десять"}`)
	out := runCLI(t, `{"messages":[`+strings.Join(messages, ",")+`]}`, 0, "-user", "a", "-format", "md")
	if !strings.Contains(out, "Фирменные слова") || !strings.Contains(out, "рыжая лисица | 6 | 6 | 100,00%") {
		t.Error("Не показаны фирменные выражения")
	}
}

func TestMarkdownPeriod(t *testing.T) {
	t.Run("начало", func(t *testing.T) {
		out := runCLI(t, groupChat, 0, "-format", "md", "-from", "02.01.2026", "-user", "user1")
		checkMarkdown(t, out)
		for _, want := range []string{"Сообщений | **1**", "Личный стрик | 1 день", "Болтун | Влад | 1 сообщение"} {
			if !strings.Contains(out, want) {
				t.Errorf("Нет %s", want)
			}
		}
		if strings.Contains(out, "Миша") || strings.Contains(out, "Неразлучные") {
			t.Error("Учтены сообщения до начала периода")
		}
	})
	t.Run("конец", func(t *testing.T) {
		out := runCLI(t, groupChat, 0, "-format", "md", "-to", "01.01.2026", "-activity")
		if !strings.Contains(out, "Личные стрики") || !strings.Contains(out, "Последнее сообщение | 01.01.2026 10:04:00") {
			t.Error("Неверная граница периода")
		}
	})
}
