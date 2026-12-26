package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

func TestMarkdownEscapeCLI(t *testing.T) {
	value := "Ира👩‍💻 | ` *_ [фото](https://bad.example) ![x] <img src=x> &lt; \\"
	value += "\r\n</summary>\u202e\u2066\u0001\u2028# Подмена"
	data, err := json.Marshal(model.Chat{Name: value, Type: value, Messages: []model.Message{
		{Type: "message", From: value, FromID: "privateID", ForwardedFrom: value, ViaBot: value,
			Reactions: []model.Reaction{{Emoji: value, Count: 1, Recent: []model.RecentReaction{{FromID: "privateOther"}}}}},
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
	if !utf8.ValidString(out) || !strings.HasPrefix(out, "# 📊 ") || !strings.HasSuffix(out, " v"+report.Version+"*\n") {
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
