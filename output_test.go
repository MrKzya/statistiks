package main

import "testing"

// Проверяем форматирование продолжительности
func TestFormatDuration(t *testing.T) {
	tests := []struct {
		seconds  int
		expected string
	}{
		{0, "00:00:00"},
		{9, "00:00:09"},
		{60, "00:01:00"},
		{72, "00:01:12"},
		{3600, "01:00:00"},
		{3661, "01:01:01"},
		{90000, "25:00:00"},
	}

	// Перебираем тестовые случаи
	for _, test := range tests {
		result := formatDuration(test.seconds)

		if result != test.expected {
			t.Errorf("Для %d секунд ожидалось %s, получено %s",
				test.seconds, test.expected, result)
		}
	}
}
