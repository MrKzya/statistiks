package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "0.7.0"

// Настройки запуска программы
type Config struct {
	Input  string
	Format string
	Output string
	From   string
	To     string
	User   string
	Top    int

	Awards   bool
	Activity bool
	Behavior bool
	Version  bool
}

// Разбираем аргументы командной строки
func parseFlags(args []string) (Config, error) {
	var config Config

	flags := flag.NewFlagSet("statistiks", flag.ContinueOnError)
	// Ошибку выводим один раз в run
	flags.SetOutput(io.Discard)

	flags.StringVar(&config.Input, "input", "data/result.json",
		"Путь к JSON-файлу переписки")

	flags.StringVar(&config.Format, "format", "text", "Формат отчёта: text или md")
	flags.StringVar(&config.Output, "output", "", "Путь к отчёту (по умолчанию stdout)")

	flags.StringVar(&config.From, "from", "",
		"Начальная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&config.To, "to", "",
		"Конечная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&config.User, "user", "",
		"Имя или ID участника")

	flags.IntVar(&config.Top, "top", 10,
		"Количество позиций в рейтингах")

	flags.BoolVar(&config.Awards, "awards", false,
		"Показать номинации")

	flags.BoolVar(&config.Activity, "activity", false,
		"Показать активность переписки")

	flags.BoolVar(&config.Behavior, "behavior", false,
		"Показать поведенческую статистику")

	flags.BoolVar(&config.Version, "version", false,
		"Показать версию программы")

	err := flags.Parse(args)
	if err == flag.ErrHelp {
		flags.SetOutput(os.Stdout)
		flags.Usage()
	}
	if err != nil {
		return Config{}, err
	}

	if flags.NArg() != 0 {
		return Config{}, fmt.Errorf("неизвестный аргумент: %s", flags.Arg(0))
	}

	if config.Format != "text" && config.Format != "md" {
		return Config{}, fmt.Errorf("неизвестный формат %q, ожидается text или md", config.Format)
	}

	if config.Top < 1 {
		return Config{}, fmt.Errorf("значение -top должно быть больше нуля")
	}

	var empty string
	flags.Visit(func(f *flag.Flag) {
		if strings.TrimSpace(f.Value.String()) == "" {
			empty = f.Name
		}
	})
	if empty != "" {
		return Config{}, fmt.Errorf("не указано значение -%s", empty)
	}

	if _, _, err := dateBounds(config.From, config.To); err != nil {
		return Config{}, err
	}

	return config, nil
}

// Ищем участника по имени или ID
func findUser(stats Stats, query string) (*UserStats, error) {
	query = strings.TrimSpace(query)

	if query == "" {
		return nil, fmt.Errorf("не указано имя участника")
	}

	// Сначала проверяем ID
	if user, ok := stats.Users[query]; ok {
		return user, nil
	}

	var found *UserStats

	for _, user := range stats.Users {
		if strings.EqualFold(user.Name, query) {
			if found != nil {
				return nil, fmt.Errorf(
					"найдено несколько участников с именем %q, укажите ID",
					query,
				)
			}

			found = user
		}
	}

	if found == nil {
		return nil, fmt.Errorf("участник %q не найден", query)
	}

	return found, nil
}
