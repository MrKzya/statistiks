package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

// Настройки запуска программы
type config struct {
	Input  string
	Format string
	Output string
	From   string
	To     string
	report.Options
	Version bool
}

// Разбираем аргументы командной строки
func parseFlags(args []string) (config, error) {
	var cfg config

	flags := flag.NewFlagSet("statistiks", flag.ContinueOnError)
	// Ошибку выводим один раз в Run
	flags.SetOutput(io.Discard)

	flags.StringVar(&cfg.Input, "input", "data/result.json",
		"Путь к JSON-файлу переписки")

	flags.StringVar(&cfg.Format, "format", "text", "Формат отчёта: text или md")
	flags.StringVar(&cfg.Output, "output", "", "Путь к отчёту (по умолчанию stdout)")

	flags.StringVar(&cfg.From, "from", "",
		"Начальная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&cfg.To, "to", "",
		"Конечная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&cfg.User, "user", "",
		"Имя или ID участника")

	flags.IntVar(&cfg.Top, "top", 10,
		"Количество позиций в рейтингах")

	flags.BoolVar(&cfg.Awards, "awards", false,
		"Показать номинации")

	flags.BoolVar(&cfg.Activity, "activity", false,
		"Показать активность переписки")

	flags.BoolVar(&cfg.Behavior, "behavior", false,
		"Показать поведенческую статистику")

	flags.BoolVar(&cfg.Version, "version", false,
		"Показать версию программы")

	err := flags.Parse(args)
	if err == flag.ErrHelp {
		flags.SetOutput(os.Stdout)
		flags.Usage()
	}
	if err != nil {
		return config{}, err
	}

	if flags.NArg() != 0 {
		return config{}, fmt.Errorf("неизвестный аргумент: %s", flags.Arg(0))
	}

	if cfg.Format != "text" && cfg.Format != "md" {
		return config{}, fmt.Errorf("неизвестный формат %q, ожидается text или md", cfg.Format)
	}

	if cfg.Top < 1 {
		return config{}, fmt.Errorf("значение -top должно быть больше нуля")
	}

	var empty string
	flags.Visit(func(f *flag.Flag) {
		if strings.TrimSpace(f.Value.String()) == "" {
			empty = f.Name
		}
	})
	if empty != "" {
		return config{}, fmt.Errorf("не указано значение -%s", empty)
	}

	if _, _, err := analytics.DateBounds(cfg.From, cfg.To); err != nil {
		return config{}, err
	}

	return cfg, nil
}
