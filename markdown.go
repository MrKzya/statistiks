package main

import (
	"fmt"
	"io"
)

type markdown struct {
	*report
	w     io.Writer
	level int
	users []*UserStats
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

func writeMarkdown(w io.Writer, r *report) {
	m := &markdown{report: r, w: w, level: 3, users: sortedUsers(r.stats)}
	m.prepareNames()
	if r.user != nil {
		m.users = []*UserStats{r.user}
	}
	m.header()

	// Из одного списка строим и оглавление, и сами разделы
	type section struct {
		id, title string
		render    func()
	}
	var sections []section
	if r.full {
		sections = append(sections, section{"overview", "📈 Общая статистика", m.overview})
		if r.user == nil && len(m.users) > 1 {
			sections = append(sections, section{"compare", "👥 Сравнение участников", m.compare})
		}
		sections = append(sections, section{"text", "📝 Текстовая статистика", m.textSection})
	}
	if r.full || r.Activity {
		sections = append(sections, section{"activity", "📅 Активность", func() { m.activitySection(r.activity, r.user != nil) }})
	}
	if r.full || r.Behavior {
		sections = append(sections, section{"behavior", "💬 Поведенческая статистика", m.behaviorSection},
			section{"interactions", "🤝 Взаимодействия", m.interactionSection})
	}
	if r.full && r.user == nil && len(m.users) > 0 {
		sections = append(sections, section{"users", "👤 Персональная статистика", m.participants})
	}
	if r.full || r.Awards {
		sections = append(sections, section{"awards", "🏆 Номинации", func() { m.awardSection(r.awards, r.pairs, r.user == nil) }})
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
	m.line("\n---\n\n*Сгенерировано с помощью [statistiks](https://github.com/MrKzya/statistiks) v" + version + "*")
}

func (m *markdown) header() {
	if m.user == nil {
		m.line("# 📊 Статистика переписки\n")
	} else {
		m.line("# 📊 Персональная статистика\n")
		m.line("> **Участник:** " + m.name(m.user.ID) + "  ")
	}
	if name := mdEscape(m.chat.Name); name != "" {
		m.line("> **Название:** " + name + "  ")
	}
	a := m.activity
	if a.Messages > 0 {
		first, last := a.FirstMessage.Format("02.01.2006"), a.LastMessage.Format("02.01.2006")
		m.line("> **Период сообщений:** " + first + " — " + last + "  ")
	}
	if m.full && m.user == nil {
		m.line("> **Участников:** " + number(len(m.users)) + "  ")
	}
	if m.full || m.Activity {
		m.line("> **Активных дней:** " + number(len(a.Daily)))
	}
}

func (m *markdown) openUser(u *UserStats) {
	m.line("\n<details>")
	fmt.Fprintf(m.w, "<summary>👤 %s — %s %s</summary>\n\n", m.name(u.ID), number(u.Messages), messageWord(u.Messages))
}

func (m *markdown) participants() {
	// Подзаголовки внутри карточки на один уровень ниже
	card := *m
	card.level++
	for _, u := range m.users {
		m.openUser(u)
		m.heading("Общая статистика")
		card.general(u)

		m.heading("Текстовая статистика")
		card.textStats(u.Text, true)

		m.heading("Активность")
		if u.ID != "" {
			card.activitySection(calculateUserActivity(m.chat, u.ID), true)
		} else {
			m.line("Нет данных об активности.")
		}

		m.heading("Поведенческая статистика")
		card.userBehavior(u)

		m.heading("Номинации")
		card.awardSection(userAwards(m.awards, u.ID), userInteractions(m.pairs, u.ID), false)
		m.line("\n</details>")
	}
}
