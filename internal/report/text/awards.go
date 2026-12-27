package text

import (
	"fmt"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/report"
)

// Выводим номинации участников
func (out textOutput) printAwards(nominations []awards.Award, users map[string]*analytics.UserStats) {
	if len(nominations) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nНоминации")

	for _, award := range nominations {
		fmt.Fprintf(out.w, "\n%s\n", out.Decorate(award.Title))

		value := report.FormatAwardValue(award)

		for _, id := range award.Winners {
			name := out.awardUserName(id, users)

			fmt.Fprintf(out.w, "   %s — %s\n", name, value)
		}
	}
}

// Получаем имя участника по ID
func (out textOutput) awardUserName(id string, users map[string]*analytics.UserStats) string {
	if user := users[id]; user != nil && user.Name != "" {
		return user.Name
	}

	if out.Anonymous {
		return out.data.Aliases[id]
	}
	return id
}

// Парная номинация
func (out textOutput) printPairAward(pairs []analytics.Interaction, users map[string]*analytics.UserStats) {
	if len(pairs) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\n"+out.Decorate("🤝 Неразлучные"))

	for _, item := range pairs {
		first := out.awardUserName(item.Pair.First, users)
		second := out.awardUserName(item.Pair.Second, users)

		fmt.Fprintf(out.w, "   %s и %s — %d %s\n",
			first,
			second,
			item.Total(),
			report.Plural(item.Total(),
				"взаимодействие",
				"взаимодействия",
				"взаимодействий"))
	}
}

// Итоговый рейтинг участников
func (out textOutput) printAwardRanking(
	nominations []awards.Award,
	pairs []analytics.Interaction,
	users map[string]*analytics.UserStats,
) {
	count := len(nominations)

	if len(pairs) > 0 {
		count++
	}

	if out.User != "" {
		fmt.Fprintln(out.w, "\nВыиграно номинаций:", count)
		return
	}

	ranking := awards.Ranking(nominations, pairs)
	if len(ranking) == 0 {
		return
	}

	fmt.Fprintf(out.w, "\nВсего номинаций: %d\n", count)
	fmt.Fprintln(out.w, "\n"+out.Decorate("🏆 Рейтинг по количеству наград"))

	medals := []string{"🥇", "🥈", "🥉"}

	place := 0

	for i, item := range ranking[:min(out.Top, len(ranking))] {
		if i == 0 || item.Count != ranking[i-1].Count {
			place = i + 1
		}

		label := fmt.Sprintf("%d.", place)

		if !out.NoEmoji && place <= len(medals) {
			label = medals[place-1]
		}

		name := out.awardUserName(item.Value, users)

		fmt.Fprintf(out.w, "%s %s — %d %s\n",
			label,
			name,
			item.Count,
			report.Plural(item.Count, "награда", "награды", "наград"))
	}
}
