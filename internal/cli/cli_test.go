package cli

import (
	"flag"
	"reflect"
	"testing"

	"github.com/MrKzya/statistiks/internal/report"
)

// Запуск без аргументов
func TestParseFlagsDefault(t *testing.T) {
	cfg, err := parseFlags(nil)
	if err != nil {
		t.Fatal(err)
	}

	expected := config{
		Format:  "text",
		Input:   "data/result.json",
		Options: report.Options{Top: 10},
	}

	if !reflect.DeepEqual(cfg, expected) {
		t.Errorf("Получено %+v, ожидалось %+v", cfg, expected)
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

	cfg, err := parseFlags(args)
	if err != nil {
		t.Fatal(err)
	}

	expected := config{
		Input:  "chat.json",
		Format: "md",
		Output: "report.md",
		From:   "01.01.2026",
		To:     "31.12.2026",
		Options: report.Options{
			User:     "Мишаня",
			Top:      25,
			Awards:   true,
			Activity: true,
			Behavior: true,
		},
		Version: true,
	}

	if !reflect.DeepEqual(cfg, expected) {
		t.Errorf("Получено %+v, ожидалось %+v", cfg, expected)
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
