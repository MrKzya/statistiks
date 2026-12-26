package main

import "testing"

// Проверяем преобразование даты тг
func TestParseDate(t *testing.T) {
	date, err := parseDate("2026-12-01T10:33:44")

	if err != nil {
		t.Fatal(err)
	}

	// Проверяем календарную дату
	if date.Year() != 2026 || date.Month() != 12 || date.Day() != 1 {
		t.Error("Неверная дата")
	}

	// Проверяем время
	if date.Hour() != 10 || date.Minute() != 33 || date.Second() != 44 {
		t.Error("Неверное время")
	}

	// проверяем обработку некорректной даты
	_, err = parseDate("invalid")

	if err == nil {
		t.Error("Ожидалась ошибка парсинга")
	}
}
