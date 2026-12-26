package analytics

import (
	"encoding/json"
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestExtractText(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`"Привет"`, "Привет"},
		{`""`, ""},
		{`null`, ""},
		{`[]`, ""},
		{`"Hello 👋"`, "Hello 👋"},
		{`"Первая\nВторая"`, "Первая\nВторая"},
		{
			`["Всем ", {"type":"bold","text":"привет"}, "!"]`,
			"Всем привет!",
		},
		{
			`[{"type":"italic","text":"Hello"}, " world"]`,
			"Hello world",
		},
		{
			`["Сайт: ", {"type":"link","text":"https://github.com"}]`,
			"Сайт: https://github.com",
		},
	}

	for _, test := range tests {
		got := extractText(json.RawMessage(test.input))

		if got != test.want {
			t.Errorf("extractText(%s) = %q, ожидалось %q",
				test.input, got, test.want)
		}
	}
}

func TestSplitWordsHyphens(t *testing.T) {
	text := "Какой-то Wi-Fi из-за дождя"

	words := splitWords(text)

	expected := []string{
		"Какой-то",
		"Wi-Fi",
		"из-за",
		"дождя",
	}

	if len(words) != len(expected) {
		t.Fatalf("unexpected words: %v", words)
	}

	for i, word := range words {
		if word != expected[i] {
			t.Errorf("expected %q, got %q", expected[i], word)
		}
	}
}

func TestNormalizeText(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"ПрИвЕт", "привет"},
		{"ВСЁ РАВНО", "все равно"},
		{"Ёжик", "ежик"},
		{"GoLang", "golang"},
		{"", ""},
	}

	for _, tt := range tests {
		got := normalizeText(tt.input)

		if got != tt.want {
			t.Errorf("normalizeText(%q) = %q, want %q",
				tt.input, got, tt.want)
		}
	}
}

func TestAnalyzeText(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		clean      string
		messages   int
		words      int
		characters int
		noSpace    int
		single     int
	}{
		{"Пустое сообщение", "", "", 0, 0, 0, 0, 0},
		{"Пробелы", "   ", "   ", 0, 0, 0, 0, 0},
		{"Одно слово", "Привет", "Привет", 1, 1, 6, 6, 1},
		{"Два слова", "Привет мир", "Привет мир", 1, 2, 10, 9, 0},
		{"Эмодзи", "🔥", "🔥", 1, 0, 1, 1, 0},
		{"Перенос строки", "раз\nдва", "раз\nдва", 1, 2, 7, 6, 0},
		{"Удалённый код", "abc", "", 1, 0, 3, 3, 0},
		{"Текст с кодом", "Вот abc", "Вот ", 1, 1, 7, 6, 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stats, words := analyzeText(test.text, test.clean)

			if stats.Messages != test.messages {
				t.Errorf("Сообщений: %d, ожидалось %d",
					stats.Messages, test.messages)
			}

			if stats.Words != test.words || len(words) != test.words {
				t.Errorf("Слов: %d, ожидалось %d",
					stats.Words, test.words)
			}

			if stats.Characters != test.characters {
				t.Errorf("Символов: %d, ожидалось %d",
					stats.Characters, test.characters)
			}

			if stats.CharactersNoSpace != test.noSpace {
				t.Errorf("Символов без пробелов: %d, ожидалось %d",
					stats.CharactersNoSpace, test.noSpace)
			}

			if stats.SingleWord != test.single {
				t.Errorf("Однословных сообщений: %d, ожидалось %d",
					stats.SingleWord, test.single)
			}

			if stats.LongestMessage != test.characters {
				t.Error("Неверная длина сообщения")
			}
		})
	}
}

func TestMedian(t *testing.T) {
	tests := []struct {
		values []int
		want   float64
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{5}, 5},
		{[]int{1, 2}, 1.5},
		{[]int{3, 1, 2}, 2},
		{[]int{4, 1, 3, 2}, 2.5},
		{[]int{5, 5, 5}, 5},
		{[]int{1, 2, 1000}, 2},
	}

	for _, test := range tests {
		got := Median(test.values)

		if got != test.want {
			t.Errorf("median(%v) = %v, ожидалось %v",
				test.values, got, test.want)
		}
	}
}

func TestMedianPreservesOrder(t *testing.T) {
	values := []int{9, 2, 5}

	Median(values)

	if values[0] != 9 || values[1] != 2 || values[2] != 5 {
		t.Error("Вычисление медианы изменило исходный слайс")
	}
}

func TestTextStatsAdd(t *testing.T) {
	var total TextStats

	first, _ := analyzeText("Привет", "Привет")
	first.LongestDate = "2026-01-01T10:00:00"

	second, _ := analyzeText("Как дела", "Как дела")
	second.LongestDate = "2026-01-02T10:00:00"

	total.add(first)
	total.add(second)
	total.add(TextStats{})

	if total.Messages != 2 {
		t.Error("Ожидалось 2 сообщения")
	}

	if total.Words != 3 {
		t.Error("Ожидалось 3 слова")
	}

	if total.Characters != 14 {
		t.Error("Ожидалось 14 символов")
	}

	if total.CharactersNoSpace != 13 {
		t.Error("Ожидалось 13 символов без пробелов")
	}

	if total.SingleWord != 1 {
		t.Error("Ожидалось одно однословное сообщение")
	}

	if total.LongestMessage != 8 {
		t.Error("Неверная максимальная длина")
	}

	if total.LongestDate != second.LongestDate {
		t.Error("Неверная дата самого длинного сообщения")
	}

	if len(total.Lengths) != 2 {
		t.Error("Неверное количество сохранённых длин")
	}
}

// Проверяем восстановление разметки из поля text
func TestMessageEntitiesFallback(t *testing.T) {
	msg := model.Message{
		Text: json.RawMessage(`[
            "Смотри ",
            {
                "type": "link",
                "text": "https://example.org/?q=test"
            }
        ]`),
	}

	entities := messageEntities(msg)

	if len(entities) != 2 {
		t.Fatalf("Ожидалось 2 элемента, получено %d", len(entities))
	}

	if entities[0].Type != "plain" {
		t.Error("Первый элемент должен быть обычным текстом")
	}

	if entities[1].Type != "link" {
		t.Error("Второй элемент должен быть ссылкой")
	}

	text := extractText(msg.Text)
	clean := cleanText(text, entities)

	stats, words := analyzeText(text, clean)

	if stats.Words != 1 {
		t.Error("Ссылка попала в подсчёт слов")
	}

	style := analyzeStyle(clean, words)

	if style.QuestionMarks != 0 {
		t.Error("Параметры URL попали в статистику вопросов")
	}
}

// Готовая разметка имеет приоритет
func TestMessageEntitiesPriority(t *testing.T) {
	msg := model.Message{
		Text: json.RawMessage(`["Другой текст"]`),
		TextEntities: []model.TextEntity{
			{Type: "plain", Text: "Привет"},
		},
	}

	entities := messageEntities(msg)

	if len(entities) != 1 || entities[0].Text != "Привет" {
		t.Error("Не использована готовая разметка")
	}
}
