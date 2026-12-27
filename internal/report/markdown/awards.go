package markdown

import (
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/report"
)

// Сохраняем склонение и единицы измерения из текстового отчёта
func mdAwardValue(a awards.Award) string {
	value := report.FormatAwardValue(a)
	if a.Unit == "секунд голосовых" {
		return value
	}
	n, unit, _ := strings.Cut(value, " ")
	whole, frac, ok := strings.Cut(n, ",")
	n = report.GroupDigits(whole)
	if ok {
		n += "," + frac
	}
	return n + " " + unit
}

func (m *markdown) awardSection(nominations []awards.Award, pairs []analytics.Interaction, all bool) {
	n := len(nominations)
	if len(pairs) > 0 {
		n++
	}
	label := "Выиграно номинаций"
	if all {
		label = "Всего номинаций"
	}
	m.line("**" + label + ": " + number(n) + "**\n")
	if n == 0 {
		return
	}
	m.table("Номинация", "Победитель", ":Результат")
	for _, a := range nominations {
		for _, id := range a.Winners {
			m.row(m.Options.Decorate(a.Title), m.name(id), mdAwardValue(a))
		}
	}
	for _, item := range pairs {
		total := item.Total()
		pair := m.name(item.Pair.First) + " и " + m.name(item.Pair.Second)
		m.row(m.Options.Decorate("🤝 Неразлучные"), pair, number(total)+" "+report.Plural(total, "взаимодействие", "взаимодействия", "взаимодействий"))
	}
	if !all {
		return
	}
	m.heading("Рейтинг по количеству наград")
	m.table(":Место", "Участник", ":Награды")
	ranking := awards.Ranking(nominations, pairs)
	place := 0
	for i, item := range ranking[:min(m.Options.Top, len(ranking))] {
		if i == 0 || item.Count != ranking[i-1].Count {
			place = i + 1
		}
		m.row(m.place(place), m.name(item.Value), item.Count)
	}
}
