package markdown

import (
	"fmt"
	"io"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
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
		if m.Options.Anonymous {
			name = u.Name
		}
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
	if m.Options.Anonymous {
		return m.Aliases[id]
	}
	return "Неизвестный участник"
}

// Write формирует отчёт в Markdown.
func Write(w io.Writer, r *report.Data) {
	m := &markdown{Data: r, w: w, level: 3, users: r.Users()}
	m.prepareNames()
	if r.User != nil {
		m.users = []*analytics.UserStats{r.User}
		if _, ok := m.names[r.User.ID]; !ok {
			m.prepareNames()
		}
	}
	m.header()
	var notice string
	if r.Full || r.Options.Activity || r.Options.Behavior || r.Options.Reactions {
		m.users, notice = r.LimitUsers(m.users)
		if notice != "" && (!r.Full || len(m.users) == 0) {
			m.line("\n" + notice)
		}
	}
	if r.Empty {
		m.line("\nНет сообщений за выбранный период.")
	}

	// Из одного списка строим и оглавление, и сами разделы
	type section struct {
		id, title string
		render    func()
	}
	var sections []section
	if r.Options.Mode != "" {
		tables := r.InfoTables(mdEscape)
		ids := [...]string{"info", "participants", "media", "dialogs", "ranking"}
		for i, t := range tables {
			sections = append(sections, section{ids[i], t.Title, func() { m.renderTable(t, false) }})
		}
	}
	plainTitles := len(sections)
	if !r.Full {
		o := r.Options
		for _, part := range []struct {
			on        bool
			id, title string
			draw      func()
		}{
			{o.Text, "text", "📝 Текстовая статистика", m.textSection},
			{o.Media, "media", "📷 Медиа и вложения", m.mediaSection},
			{o.Reactions, "reactions", "❤️ Реакции", m.reactionSection},
			{o.Links, "links", "🔗 Ссылки", m.linkSection},
			{o.Emoji, "emoji", "😄 Эмодзи", m.emojiSection},
		} {
			if part.on {
				sections = append(sections, section{part.id, part.title, part.draw})
			}
		}
	}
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
		sections = append(sections, section{"behavior", "💬 Поведенческая статистика", m.behaviorSection})
	}
	if r.Full || r.Options.Behavior || r.Options.Interactions {
		sections = append(sections, section{"interactions", "🤝 Взаимодействия", m.interactionSection})
	}
	if r.Full && r.User == nil && len(m.users) > 0 {
		sections = append(sections, section{"users", "👤 Персональная статистика", func() { m.participants(notice) }})
	}
	if r.Full || r.Options.Awards {
		sections = append(sections, section{"awards", "🏆 Номинации", func() { m.awardSection(r.Awards, r.Pairs, r.User == nil) }})
	}

	if len(r.Comparison) > 0 {
		sections = append(sections, section{"periods", "📊 Сравнение периодов", func() {
			for _, table := range r.Comparison {
				m.heading(table.Title)
				m.renderTable(table, true)
			}
		}})
	}
	if r.Options.NoEmoji {
		for i := plainTitles; i < len(sections); i++ {
			sections[i].title = r.Options.Decorate(sections[i].title)
		}
	}
	if !r.Options.NoTOC {
		m.line("\n<a id=\"contents\"></a>\n\n## Содержание\n")
		for _, s := range sections {
			m.line("- [" + s.title + "](#" + s.id + ")")
		}
	}
	for _, s := range sections {
		anchor := ""
		if !r.Options.NoTOC {
			anchor = "<a id=\"" + s.id + "\"></a>\n\n"
		}
		m.line("\n---\n\n" + anchor + "## " + s.title + "\n")
		s.render()
		if !r.Options.NoTOC {
			m.line("\n[↑ К содержанию](#contents)")
		}
	}
	m.line("\n---\n\n*Сгенерировано с помощью [statistiks](https://github.com/MrKzya/statistiks) v" + report.Version + "*")
}

func (m *markdown) header() {
	title := "Статистика переписки"
	if m.User != nil {
		title = "Персональная статистика"
	}
	if m.Options.Mode != "" {
		title = m.ModeTitle()
	}
	if m.Title != "" {
		title = m.Title
	}
	if !m.Options.Wrapped {
		title = m.Options.Decorate("📊 " + title)
	}
	m.line("# " + title + "\n")
	if m.User != nil {
		m.line("> **Участник:** " + m.name(m.User.ID) + "  ")
	}
	if m.Options.Mode != "" {
		return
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
		m.line("> **Участников:** " + number(len(m.Stats.Users)) + "  ")
	}
	if m.Full || m.Options.Activity {
		m.line("> **Активных дней:** " + number(len(a.Daily)))
	}
}

func (m *markdown) openUser(u *analytics.UserStats) {
	m.line("\n<details>")
	fmt.Fprintf(m.w, "<summary>%s — %s %s</summary>\n\n", m.Options.Decorate("👤 "+m.name(u.ID)), number(u.Messages), report.MessageWord(u.Messages))
}

func (m *markdown) participants(notice string) {
	if notice != "" {
		m.line(notice)
	}
	// Подзаголовки внутри карточки на один уровень ниже
	card := *m
	card.level++
	activities := m.Activity.CardActivities(m.Chat, m.users)
	for _, u := range m.users {
		m.openUser(u)
		m.heading("Общая статистика")
		card.general(u)

		m.heading("Текстовая статистика")
		card.textStats(u.Text, true)

		m.heading("Активность")
		if activity := activities[u.ID]; activity != nil {
			card.activitySection(*activity, true)
		} else {
			m.line("Нет данных об активности.")
		}

		m.heading("Поведенческая статистика")
		card.userBehavior(u)

		m.heading("Номинации")
		card.awardSection(awards.ForUser(m.Awards, u.ID), analytics.UserInteractions(m.Pairs, u.ID), false)
		m.line("\n</details>")
	}
}
