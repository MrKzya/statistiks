package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func help(flags *flag.FlagSet) {
	fmt.Fprintln(os.Stdout, "statistiks [параметры]")
	for _, group := range []struct{ title, keys string }{
		{"Входные и выходные данные", "input format output"},
		{"Фильтрация по времени", "wrapped year month from to last"},
		{"Фильтрация участников", "user exclude-user min-messages max-users exclude-forwards top"},
		{"Сравнение периодов", "compare"},
		{"Информационные режимы", "list-users list-years list-months info summary"},
		{"Выбор разделов", "activity behavior awards text media reactions links interactions emoji"},
		{"Приватность", "anonymous private"},
		{"Оформление", "no-emoji no-toc"},
		{"Служебные команды", "version"},
	} {
		fmt.Fprintln(os.Stdout, "\n"+group.title)
		for _, key := range strings.Fields(group.keys) {
			fmt.Fprintf(os.Stdout, "  -%-18s %s\n", key, flags.Lookup(key).Usage)
		}
	}
	fmt.Fprintln(os.Stdout, `  -h, -help           Показать справку

Выберите один вид периода. Для сравнения нужны -wrapped, -year, -month или пара -from и -to.
Информационные режимы несовместимы друг с другом и с выбором разделов.
Из них только -summary поддерживает -compare. Разделы можно сочетать между собой.
-behavior включает взаимодействия. -no-toc действует только в Markdown.
Обезличивание не исключает идентификацию по косвенным признакам.

Для -wrapped с января по ноябрь берётся прошлый год, в декабре — текущий.
Укажите -year, чтобы выбрать другой год. -max-users не ограничивает рейтинги.

Примеры
  statistiks -wrapped
  statistiks -wrapped -year 2025
  statistiks -wrapped -max-users 10
  statistiks -wrapped -max-users 10 -format md -output result.md
  statistiks -year 2026 -compare 2025
  statistiks -month 12.2026 -compare 11.2026
  statistiks -from 01.09.2026 -to 30.09.2026 -compare 01.09.2025
  statistiks -list-months -year 2026
  statistiks -last 30 -summary -private -format md -output report.md
  statistiks -user Ира -media -links -top 5`)
}
