package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/MrKzya/statistiks/internal/parser"
	"github.com/MrKzya/statistiks/internal/report"
)

func Run(args []string) int {
	cfg, err := parseFlags(args)
	if err == flag.ErrHelp {
		return 0
	}
	if err != nil {
		for _, arg := range args {
			key, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if key == "private" || key == "anonymous" {
				err = fmt.Errorf("ошибка параметров в приватном режиме, проверьте значения и совместимость флагов (-help)")
				break
			}
		}
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if cfg.Version {
		fmt.Println("statistiks", report.Version)
		return 0
	}
	failure := func(message string, err error) int {
		if cfg.Anonymous {
			fmt.Fprintln(os.Stderr, message)
		} else {
			fmt.Fprintln(os.Stderr, message+":", err)
		}
		return 1
	}
	chat, err := parser.Load(cfg.Input)
	if err != nil {
		return failure("Ошибка загрузки переписки", err)
	}
	data, err := cfg.analyze(chat)
	if err == errExcluded {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err != nil {
		return failure("Ошибка анализа, проверьте участников и период", err)
	}
	if err := cfg.export(data); err != nil {
		return failure("Ошибка записи отчёта", err)
	}
	return 0
}
