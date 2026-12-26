package cli

import (
	"flag"
	"fmt"
	"os"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/parser"
	"github.com/MrKzya/statistiks/internal/report"
)

// Запуск программы с указанными аргументами
func Run(args []string) int {
	cfg, err := parseFlags(args)
	if err == flag.ErrHelp {
		return 0
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	if cfg.Version {
		fmt.Println("statistiks", report.Version)
		return 0
	}

	// Загружаем переписку
	chat, err := parser.Load(cfg.Input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка загрузки переписки:", err)
		return 1
	}

	// Фильтруем сообщения по датам
	chat, err = analytics.FilterByDate(chat, cfg.From, cfg.To)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	data, err := report.Prepare(chat, cfg.Options)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := cfg.export(data); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка записи отчёта:", err)
		return 1
	}
	return 0
}
