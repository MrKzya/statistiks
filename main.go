package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// Запуск программы с указанными аргументами
func run(args []string) int {
	config, err := parseFlags(args)
	if err == flag.ErrHelp {
		return 0
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	if config.Version {
		fmt.Println("statistiks", version)
		return 0
	}

	// Загружаем переписку
	chat, err := loadChat(config.Input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка загрузки переписки:", err)
		return 1
	}

	// Фильтруем сообщения по датам
	chat, err = filterByDate(chat, config.From, config.To)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	report, err := prepareReport(chat, config)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := report.export(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка записи отчёта:", err)
		return 1
	}
	return 0
}
