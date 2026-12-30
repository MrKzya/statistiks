package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/MrKzya/statistiks/internal/report"
)

// Настройки запуска программы
type config struct {
	Input                string
	Format               string
	Output               string
	From                 string
	To                   string
	Year, Month, Compare string
	Last                 int
	Exclude              []string
	ExcludeForwards      bool
	report.Options
	Version bool
}

// Разбираем аргументы командной строки
func parseFlags(args []string) (config, error) {
	return parseFlagsAt(args, time.Now())
}

func parseFlagsAt(args []string, now time.Time) (config, error) {
	var cfg config

	flags := flag.NewFlagSet("statistiks", flag.ContinueOnError)
	// Ошибку выводим один раз в Run
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	flags.BoolVar(&cfg.Wrapped, "wrapped", false, "Сформировать итоги года")
	flags.StringVar(&cfg.Year, "year", "", "ГГГГ — календарный год")
	flags.StringVar(&cfg.Month, "month", "", "ММ.ГГГГ — календарный месяц")
	flags.StringVar(&cfg.Compare, "compare", "", "ГГГГ для года, ММ.ГГГГ для месяца, ДД.ММ.ГГГГ для начала второго диапазона")
	positive := func(dst *int) func(string) error {
		return func(value string) error {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || strings.HasPrefix(value, "+") {
				return fmt.Errorf("ожидается положительное целое число")
			}
			*dst = n
			return nil
		}
	}
	flags.Func("last", "N — последние N календарных дней до последнего сообщения включительно", positive(&cfg.Last))
	flags.Func("min-messages", "N — минимум сообщений для карточек и рейтингов", positive(&cfg.MinMessages))
	flags.Func("max-users", "N — максимальное количество участников в персональном отчёте (0 — без карточек)", func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
			return fmt.Errorf("ожидается целое число от нуля")
		}
		cfg.MaxUsers = &n
		return nil
	})
	flags.Func("exclude-user", "Имя или ID исключаемого участника, можно повторять", func(s string) error {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("не указано имя участника")
		}
		cfg.Exclude = append(cfg.Exclude, s)
		return nil
	})
	flags.BoolVar(&cfg.ExcludeForwards, "exclude-forwards", false, "Исключить пересланные сообщения")
	flags.BoolVar(&cfg.Private, "private", false, "Скрыть исходные строки и включить -anonymous")
	flags.BoolVar(&cfg.Anonymous, "anonymous", false, "Заменить имена псевдонимами")
	flags.BoolVar(&cfg.NoEmoji, "no-emoji", false, "Убрать декоративные эмодзи")
	flags.BoolVar(&cfg.NoTOC, "no-toc", false, "Отключить оглавление Markdown")
	for _, mode := range []struct{ key, description string }{
		{"list-users", "Список участников"}, {"list-months", "Месяцы переписки"}, {"list-years", "Годы переписки"}, {"info", "Сведения о переписке"}, {"summary", "Краткий отчёт"},
	} {
		flags.BoolFunc(mode.key, mode.description, func(v string) error {
			enabled, err := strconv.ParseBool(v)
			if err != nil {
				return err
			}
			if enabled && cfg.Mode != "" && cfg.Mode != mode.key {
				return fmt.Errorf("информационные режимы несовместимы")
			}
			if enabled {
				cfg.Mode = mode.key
			} else if cfg.Mode == mode.key {
				cfg.Mode = ""
			}
			return nil
		})
	}
	flags.BoolVar(&cfg.Text, "text", false, "Текст, слова и фразы")
	flags.BoolVar(&cfg.Media, "media", false, "Вложения и мультимедиа")
	flags.BoolVar(&cfg.Reactions, "reactions", false, "Полученные и поставленные реакции")
	flags.BoolVar(&cfg.Links, "links", false, "Ссылки и домены")
	flags.BoolVar(&cfg.Interactions, "interactions", false, "Взаимодействия участников")
	flags.BoolVar(&cfg.Emoji, "emoji", false, "Статистика эмодзи")

	flags.StringVar(&cfg.Input, "input", "data/result.json",
		"Путь к JSON-файлу (по умолчанию data/result.json)")

	flags.StringVar(&cfg.Format, "format", "text", "Формат отчёта: text (по умолчанию) или md")
	flags.StringVar(&cfg.Output, "output", "", "Путь к отчёту (по умолчанию stdout)")

	flags.StringVar(&cfg.From, "from", "",
		"Начальная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&cfg.To, "to", "",
		"Конечная дата (ДД.ММ.ГГГГ)")

	flags.StringVar(&cfg.User, "user", "",
		"Имя или ID участника")

	flags.IntVar(&cfg.Top, "top", 10,
		"Количество позиций в рейтингах (по умолчанию 10)")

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
		help(flags)
		return config{}, err
	}
	if err != nil {
		message := "неверное значение параметра"
		switch {
		case strings.Contains(err.Error(), "needs an argument"):
			message = "не указано значение параметра"
		case strings.Contains(err.Error(), "flag provided but not defined"):
			message = "неизвестный параметр"
		}
		return config{}, fmt.Errorf("%s: %w", message, err)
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
		if _, ok := f.Value.(flag.Getter); ok && strings.TrimSpace(f.Value.String()) == "" {
			empty = f.Name
		}
	})
	if empty != "" {
		return config{}, fmt.Errorf("не указано значение -%s", empty)
	}

	if cfg.Wrapped {
		if cfg.Month != "" || cfg.From != "" || cfg.To != "" || cfg.Last != 0 {
			return config{}, fmt.Errorf("-wrapped несовместим с -month, -from, -to и -last")
		}
		if cfg.Mode != "" && cfg.Mode != "summary" {
			return config{}, fmt.Errorf("-wrapped несовместим с -%s", cfg.Mode)
		}
		if cfg.Year == "" {
			cfg.Year = strconv.Itoa(wrappedYear(now))
		}
	}
	cfg.Anonymous = cfg.Anonymous || cfg.Private
	if cfg.Mode != "" && cfg.Sections() {
		return config{}, fmt.Errorf("-%s несовместим с выбором разделов", cfg.Mode)
	}
	if cfg.Mode != "" && cfg.Mode != "summary" && cfg.Compare != "" {
		return config{}, fmt.Errorf("-%s несовместим с -compare", cfg.Mode)
	}
	if _, _, err := cfg.periods(); err != nil {
		return config{}, err
	}

	return cfg, nil
}
