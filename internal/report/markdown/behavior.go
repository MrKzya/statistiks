package markdown

import (
	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

func (m *markdown) behaviorSection() {
	if m.User != nil {
		m.userBehavior(m.User)
		return
	}
	b := m.Behavior
	n := len(b.Dialogues)
	m.metrics()
	m.row("Всего диалогов", n)
	m.row("Порог разделения диалогов", report.FormatDuration(int(analytics.DialogueGap.Seconds())))
	if n == 0 {
		m.line("\nНет данных о диалогах.")
		return
	}
	m.row("Диалогов без ответа", withShare(b.Unanswered, n))
	m.row("Диалогов с ответом", n-b.Unanswered)
	m.row("Среднее количество сообщений", decimal(b.AverageLength))
	m.row("Медианное количество сообщений", decimal(b.MedianLength))
	m.row("Средняя продолжительность", report.FormatDuration(int(b.AverageDuration.Seconds())))
	m.row("Медианная продолжительность", report.FormatDuration(int(b.MedianDuration.Seconds())))
	m.heading("Рекорды диалогов")
	m.table("Диалог", "Начало", "Конец", ":Длительность", ":Сообщений")
	dialogue := func(label string, d analytics.Dialogue) {
		m.row(label, timestamp(d.Start.Local()), timestamp(d.End.Local()), report.FormatDuration(int(d.Duration().Seconds())), d.Messages)
	}
	dialogue("Самый продолжительный", b.Longest)
	dialogue("Самый активный", b.MostActive)
	m.heading("Скорость ответа")
	m.table("Участник", ":Ответов", ":Среднее", ":Медиана")
	for _, u := range m.users {
		user := b.Users[u.ID]
		if user == nil || len(user.Responses.Times) == 0 {
			m.row(m.name(u.ID), 0, "—", "—")
			continue
		}
		s := user.Responses
		m.row(m.name(u.ID), len(s.Times), seconds(s.Average), seconds(s.Median))
	}
	// В полном отчёте подробности уже есть в карточках участников
	if !m.Full {
		for _, u := range m.users {
			m.openUser(u)
			m.userBehavior(u)
			m.line("\n</details>")
		}
	}
}

func (m *markdown) userBehavior(u *analytics.UserStats) {
	b := m.Behavior.Users[u.ID]
	if b == nil {
		m.line("Нет данных о поведении.")
		return
	}
	total := len(m.Behavior.Dialogues)
	m.heading("Инициативность")
	m.metrics()
	m.row("Начато диалогов", withShare(b.Started, total))
	m.row("Завершено диалогов", withShare(b.Finished, total))
	m.row("Начато диалогов с ответом", b.Started-b.Unanswered)
	m.row("Начато диалогов без ответа", withShare(b.Unanswered, b.Started))
	s := b.Responses
	if n := len(s.Times); n > 0 {
		m.heading("Скорость ответа")
		m.metrics()
		m.row("Количество ответов", n)
		m.row("Среднее время ответа", seconds(s.Average))
		m.row("Медианное время ответа", seconds(s.Median))
		m.row("Самый быстрый ответ", report.FormatDuration(s.Fastest))
		m.row("Самый медленный ответ", report.FormatDuration(s.Slowest))
		labels := []string{"До 10 секунд", "10–29 секунд", "30–59 секунд", "1–4 минуты", "5–29 минут", "От 30 минут"}
		m.chart("Распределение времени ответа", "Интервал", labels, s.Buckets[:], n)
	}
	runs := b.Runs
	if n := len(runs.Lengths); n > 0 {
		m.heading("Серии сообщений")
		m.metrics()
		m.row("Всего серий", n)
		m.row("Средняя длина серии", decimal(runs.Average))
		m.row("Медианная длина серии", decimal(runs.Median))
		m.row("Одиночных сообщений", withShare(runs.Singles, n))
		m.row("Серий из 5 и более сообщений", withShare(runs.FivePlus, n))
		m.row("Максимум сообщений подряд", runs.Longest)
		m.row("Начало самой длинной серии", timestamp(runs.LongestAt.Local()))
	}
	replies := b.Replies
	m.heading("Ответы Telegram")
	m.metrics()
	m.row("Отправлено ответов", replies.Sent)
	m.row("Получено от других участников", replies.Received)
	m.row("Ответов самому себе", withShare(replies.Self, replies.Sent))
	m.row("Исходное сообщение не найдено", replies.Missing)
	if len(replies.Times.Times) > 0 {
		m.row("Среднее время ответа", seconds(replies.Times.Average))
		m.row("Медианное время ответа", seconds(replies.Times.Median))
	}
	m.ranking("Кому чаще отвечает", analytics.TopFrequency(replies.Recipients, m.Options.Top), true)
}

func (m *markdown) interactionSection() {
	replies, reactions := analytics.InteractionTotals(m.Interactions)
	m.metrics()
	m.row("Уникальных пар", len(m.Interactions))
	m.row("Всего взаимодействий", replies+reactions)
	m.row("Взаимных ответов между участниками", replies)
	m.row("Реакций между участниками", reactions)
	if len(m.Interactions) == 0 {
		return
	}
	m.heading("Самые активные пары")
	m.table("Пара", ":Ответы", ":Реакции", ":Всего")
	for _, item := range m.Interactions[:min(m.Options.Top, len(m.Interactions))] {
		pair := m.name(item.Pair.First) + " ↔ " + m.name(item.Pair.Second)
		m.row(pair, item.Replies, item.Reactions, "**"+number(item.Total())+"**")
	}
}
