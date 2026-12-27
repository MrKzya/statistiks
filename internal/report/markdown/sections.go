package markdown

import (
	"slices"

	"github.com/MrKzya/statistiks/internal/report"
)

func (m *markdown) place(n int) string {
	if m.Options.NoEmoji {
		return number(n)
	}
	return placeLabel(n)
}

func (m *markdown) renderTable(t report.Table, comparison bool) {
	columns := slices.Clone(t.Columns)
	if comparison {
		for i := 1; i < len(columns); i++ {
			columns[i] = ":" + columns[i]
		}
	}
	if len(t.Rows) == 0 {
		m.line("Нет данных.")
		if total := m.ListTotal(0); total != "" {
			m.line("\n" + total)
		}
		return
	}
	m.table(columns...)
	for _, row := range t.Rows {
		cells := make([]any, len(row))
		for i, value := range row {
			cells[i] = value
		}
		m.row(cells...)
	}
	if total := m.ListTotal(len(t.Rows)); total != "" {
		m.line("\n" + total)
	}
}

func (m *markdown) mediaSection() {
	c, _, _, _ := m.Selected()
	m.metrics()
	m.row("Сообщений", c.Messages)
	m.media(c)
}

func (m *markdown) emojiSection() {
	_, t, _, _ := m.Selected()
	m.emoji(t)
}

func (m *markdown) linkSection() {
	_, t, _, _ := m.Selected()
	m.links(t)
}

func (m *markdown) reactionSection() {
	c, _, reactions, _ := m.Selected()
	m.metrics()
	m.row("Получено реакций", reactions.Count)
	m.reactions(m.User, c, reactions)
	if m.User == nil {
		for _, u := range m.users {
			m.openUser(u)
			m.metrics()
			m.row("Получено реакций", u.Reactions.Count)
			m.reactions(u, u.Counters, u.Reactions)
			m.line("\n</details>")
		}
	}
}
