package main

import "testing"

func TestFilterByDate(t *testing.T) {
	chat := Chat{
		Messages: []Message{
			{Date: "2025-12-31T23:59:59"},
			{Date: "2026-01-01T00:00:00"},
			{Date: "2026-06-15T12:00:00"},
			{Date: "2026-12-31T23:59:59"},
			{Date: "2027-01-01T00:00:00"},
		},
	}

	filtered, err := filterByDate(chat, "01.01.2026", "31.12.2026")

	if err != nil {
		t.Fatal(err)
	}

	if len(filtered.Messages) != 3 {
		t.Errorf("Получено %d сообщений, ожидалось 3",
			len(filtered.Messages))
	}

	// Проверяем сохранность исходного чата
	if len(chat.Messages) != 5 {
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
		_, err := filterByDate(Chat{}, test.from, test.to)

		if err == nil {
			t.Errorf("Ожидалась ошибка для периода %s — %s",
				test.from, test.to)
		}
	}
}
