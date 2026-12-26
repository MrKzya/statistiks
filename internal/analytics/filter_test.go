package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestFilterByDate(t *testing.T) {
	chat := model.Chat{
		Name: "Test Chat",
		Messages: []model.Message{
			{Date: "2025-12-31T23:59:59"},
			{Date: "2026-01-01T00:00:00"},
			{Date: "2026-06-15T12:00:00"},
			{Date: "2026-12-31T23:59:59"},
			{Date: "2027-01-01T00:00:00"},
			{Date: "invalid"},
		},
	}

	filtered, err := FilterByDate(chat, "01.01.2026", "31.12.2026")
	if err != nil {
		t.Fatal(err)
	}

	if len(filtered.Messages) != 3 {
		t.Fatalf("Получено %d сообщений, ожидалось 3",
			len(filtered.Messages))
	}

	// Проверяем конкретные сообщения
	expected := []string{
		"2026-01-01T00:00:00",
		"2026-06-15T12:00:00",
		"2026-12-31T23:59:59",
	}

	for i, msg := range filtered.Messages {
		if msg.Date != expected[i] {
			t.Errorf("Получена дата %s, ожидалась %s",
				msg.Date, expected[i])
		}
	}

	// Проверяем сохранность метаданных
	if filtered.Name != chat.Name {
		t.Error("Потеряно название чата")
	}

	// Проверяем сохранность исходного чата
	if len(chat.Messages) != 6 {
		t.Error("Исходный чат был изменен")
	}
}

func TestFilterByDateErrors(t *testing.T) {
	tests := []struct {
		from string
		to   string
	}{
		{"abc", "31.12.2026"},
		{"01.01.2026", "abc"},
		{"31.02.2026", "31.12.2026"},
		{"31.12.2026", "01.01.2026"},
	}

	for _, test := range tests {
		_, err := FilterByDate(model.Chat{}, test.from, test.to)

		if err == nil {
			t.Errorf("Ожидалась ошибка для периода %s — %s",
				test.from, test.to)
		}
	}
}
