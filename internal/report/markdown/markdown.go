package markdown

import (
	"fmt"
	"io"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

type markdown struct {
	*report.Data
	w     io.Writer
	level int
	users []*analytics.UserStats
	names map[string]string
}

// Одноимённых участников различаем по номеру, не раскрывая ID
func (m *markdown) prepareNames() {
	m.names = make(map[string]string)
	counts := make(map[string]int)
	for _, u := range m.users {
		name := mdEscape(u.Name)
		if name == "" {
			name = "Без имени"
		}
		counts[name]++
		m.names[u.ID] = name
	}
	seen := make(map[string]int)
	for _, u := range m.users {
		name := m.names[u.ID]
		if counts[name] > 1 {
			seen[name]++
			m.names[u.ID] = name + " №" + number(seen[name])
		}
	}
}

func (m *markdown) name(id string) string {
	if name, ok := m.names[id]; ok {
		return name
	}
	return "Неизвестный участник"
}

// Write формирует отчёт в Markdown.
func Write(w io.Writer, r *report.Data) {
	m := &markdown{Data: r, w: w, level: 3, users: analytics.SortedUsers(r.Stats)}
	m.prepareNames()
	if r.User != nil {
		m.users = []*analytics.UserStats{r.User}
	}
	m.header()

	// Из одного списка строим и оглавление, и сами разделы
	type section struct {
		id, title string
		render    func()
	}
	var sections []section
	if r.Full {
		sections = append(sections, section{"overview", "📈 Общая статистика", m.overview})
		if r.User == nil && len(m.users) > 1 {
			sections = append(sections, section{"compare", "👥 Сравнение участников", m.compare})
		}
		sections = append(sections, section{"text", "📝 Текстовая статистика", m.textSection})
	}
	if r.Full || r.Options.Activity {
		sections = append(sections, section{"activity", "📅 Активность", func() { m.activitySection(r.Activity, r.User != nil) }})
	}
	if r.Full || r.Options.Behavior {
		sections = append(sections, section{"behavior", "💬 Поведенческая статистика", m.behaviorSection},
			section{"interactions", "🤝 Взаимодействия", m.interactionSection})
	}
	if r.Full && r.User == nil && len(m.users) > 0 {
		sections = append(sections, section{"users", "👤 Персональная статистика", m.participants})
	}
	if r.Full || r.Options.Awards {
		sections = append(sections, section{"awards", "🏆 Номинации", func() { m.awardSection(r.Awards, r.Pairs, r.User == nil) }})
	}

	m.line("\n<a id=\"contents\"></a>\n\n## Содержание\n")
	for _, s := range sections {
		m.line("- [" + s.title + "](#" + s.id + ")")
	}
	for _, s := range sections {
		m.line("\n---\n\n<a id=\"" + s.id + "\"></a>\n\n## " + s.title + "\n")
		s.render()
		m.line("\n[↑ К содержанию](#contents)")
	}
	m.line("\n---\n\n*Сгенерировано с помощью [statistiks](https://github.com/MrKzya/statistiks) v" + report.Version + "*")
}

func (m *markdown) header() {
	if m.User == nil {
		m.line("# 📊 Статистика переписки\n")
	} else {
		m.line("# 📊 Персональная статистика\n")
		m.line("> **Участник:** " + m.name(m.User.ID) + "  ")
	}
	if name := mdEscape(m.Chat.Name); name != "" {
		m.line("> **Название:** " + name + "  ")
	}
	a := m.Activity
	if a.Messages > 0 {
		first, last := a.FirstMessage.Format("02.01.2006"), a.LastMessage.Format("02.01.2006")
		m.line("> **Период сообщений:** " + first + " — " + last + "  ")
	}
	if m.Full && m.User == nil {
		m.line("> **Участников:** " + number(len(m.users)) + "  ")
	}
	if m.Full || m.Options.Activity {
		m.line("> **Активных дней:** " + number(len(a.Daily)))
	}
}

func (m *markdown) openUser(u *analytics.UserStats) {
	m.line("\n<details>")
	fmt.Fprintf(m.w, "<summary>👤 %s — %s %s</summary>\n\n", m.name(u.ID), number(u.Messages), report.MessageWord(u.Messages))
}

func (m *markdown) participants() {
	// Подзаголовки внутри карточки на один уровень ниже
	card := *m
	card.level++
	for _, u := range m.users {
		card.Data = m.ForUser(u)
		m.openUser(u)
		m.heading("Общая статистика")
		card.general(u)

		m.heading("Текстовая статистика")
		card.textStats(u.Text, true)

		m.heading("Активность")
		if u.ID != "" {
			card.activitySection(card.Activity, true)
		} else {
			m.line("Нет данных об активности.")
		}

		m.heading("Поведенческая статистика")
		card.userBehavior(u)

		m.heading("Номинации")
		card.awardSection(card.Awards, card.Pairs, false)
		m.line("\n</details>")
	}
}
