package main

import (
	"flag"
	"testing"
)

// Запуск без аргументов
func TestParseFlagsDefault(t *testing.T) {
	config, err := parseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := Config{
		Format: "text",
		Input:  "data/result.json",
		Top:    10,
	}

	if config != expected {
		t.Errorf("Получено %+v, ожидалось %+v", config, expected)
	}
}

// Запуск со всеми аргументами
func TestParseFlagsCustom(t *testing.T) {
	args := []string{
		"-input", "chat.json",
		"-format", "md",
		"-output", "report.md",
		"-from", "01.01.2026",
		"-to", "31.12.2026",
		"-user", "Мишаня",
		"-top", "25",
		"-awards",
		"-activity",
		"-behavior",
		"-version",
	}

	config, err := parseFlags(args)
	if err != nil {
		t.Fatal(err)
	}

	expected := Config{
		Input:    "chat.json",
		Format:   "md",
		Output:   "report.md",
		From:     "01.01.2026",
		To:       "31.12.2026",
		User:     "Мишаня",
		Top:      25,
		Awards:   true,
		Activity: true,
		Behavior: true,
		Version:  true,
	}

	if config != expected {
		t.Errorf("Получено %+v, ожидалось %+v", config, expected)
	}
}

// Некорректные аргументы
func TestParseFlagsInvalid(t *testing.T) {
	tests := [][]string{
		{"-unknown"},
		{"-top", "0"},
		{"-top", "-10"},
		{"-top", "abc"},
		{"-input", ""},
		{"-input"},
		{"-user"},
		{"hello"},
	}

	for _, args := range tests {
		_, err := parseFlags(args)

		if err == nil {
			t.Errorf("Ожидалась ошибка для %v", args)
		}
	}
}

// Вызов справки
func TestParseFlagsHelp(t *testing.T) {
	for _, arg := range []string{"-h", "-help"} {
		_, err := parseFlags([]string{arg})

		if err != flag.ErrHelp {
			t.Errorf("Ожидалась справка для %s", arg)
		}
	}
}

func TestFindUser(t *testing.T) {
	stats := Stats{
		Users: map[string]*UserStats{
			"user1": {ID: "user1", Name: "Влад"},
			"user2": {ID: "user2", Name: "Мишаня"},
			"user3": {ID: "user3", Name: "Егор"},
			"user4": {ID: "user4", Name: "Егор"},
		},
	}

	tests := []struct {
		query string
		id    string
	}{
		{"Влад", "user1"},
		{"влад", "user1"},
		{"ВЛАД", "user1"},
		{"  Влад  ", "user1"},
		{"МИШАНЯ", "user2"},
		{"user2", "user2"},
		{"user3", "user3"},
	}

	for _, test := range tests {
		user, err := findUser(stats, test.query)
		if err != nil {
			t.Fatal(err)
		}

		if user.ID != test.id {
			t.Errorf("Для %q получен ID %s, ожидался %s",
				test.query, user.ID, test.id)
		}
	}

	invalid := []string{
		"",
		"   ",
		"Неизвестный",
		"Егор",
	}

	for _, query := range invalid {
		_, err := findUser(stats, query)

		if err == nil {
			t.Errorf("Ожидалась ошибка для %q", query)
		}
	}
}
