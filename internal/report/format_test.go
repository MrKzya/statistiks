package report

import (
	"testing"
	"time"
)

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
		result := FormatDuration(test.seconds)

		if result != test.expected {
			t.Errorf("Для %d секунд ожидалось %s, получено %s",
				test.seconds, test.expected, result)
		}
	}
}

func TestPlural(t *testing.T) {
	tests := []struct {
		number int
		want   string
	}{
		{0, "сообщений"},
		{1, "сообщение"},
		{2, "сообщения"},
		{4, "сообщения"},
		{5, "сообщений"},
		{11, "сообщений"},
		{12, "сообщений"},
		{14, "сообщений"},
		{21, "сообщение"},
		{22, "сообщения"},
		{100, "сообщений"},
		{111, "сообщений"},
		{121, "сообщение"},
		{23423, "сообщения"},
	}

	for _, test := range tests {
		got := MessageWord(test.number)

		if got != test.want {
			t.Errorf("messageWord(%d) = %q, ожидалось %q",
				test.number, got, test.want)
		}
	}
}

func TestFormatDate(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"2026-12-26", "26.12.2026"},
		{"2025-01-01", "01.01.2025"},
		{"2024-02-29", "29.02.2024"},
		{"2025-02-29", "2025-02-29"},
		{"invalid", "invalid"},
		{"", ""},
	}

	for _, test := range tests {
		got := FormatDate(test.input)

		if got != test.want {
			t.Errorf("formatDate(%q) = %q, ожидалось %q",
				test.input, got, test.want)
		}
	}
}

func TestFormatGap(t *testing.T) {
	tests := []struct {
		duration time.Duration
		want     string
	}{
		{0, "00:00:00"},
		{30 * time.Second, "00:00:30"},
		{90 * time.Minute, "01:30:00"},
		{23 * time.Hour, "23:00:00"},
		{24 * time.Hour, "1 день 00:00:00"},
		{49 * time.Hour, "2 дня 01:00:00"},
		{120 * time.Hour, "5 дней 00:00:00"},
		{264 * time.Hour, "11 дней 00:00:00"},
	}

	for _, test := range tests {
		got := FormatGap(test.duration)

		if got != test.want {
			t.Errorf("formatGap(%v) = %q, ожидалось %q",
				test.duration, got, test.want)
		}
	}
}

func TestDayWord(t *testing.T) {
	tests := []struct {
		number int
		want   string
	}{
		{0, "дней"},
		{1, "день"},
		{2, "дня"},
		{5, "дней"},
		{11, "дней"},
		{14, "дней"},
		{21, "день"},
		{22, "дня"},
		{111, "дней"},
		{121, "день"},
	}

	for _, test := range tests {
		got := DayWord(test.number)

		if got != test.want {
			t.Errorf("dayWord(%d) = %q, ожидалось %q",
				test.number, got, test.want)
		}
	}
}
