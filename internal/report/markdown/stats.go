package markdown

import (
	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/report"
)

func (m *markdown) overview() { m.general(m.User) }

func (m *markdown) general(u *analytics.UserStats) {
	c, meta, reactions := m.Stats.Counters, m.Stats.Meta, m.Stats.Reactions
	textCount := m.Stats.Text.Messages
	m.metrics()
	if u == nil {
		m.row("Тип чата", mdEscape(m.Chat.Type))
		m.row("Количество записей", len(m.Chat.Messages))
		m.row("Количество отправителей", len(m.Stats.Users))
	} else {
		c, meta, reactions = u.Counters, u.Meta, u.Reactions
		textCount = u.Text.Messages
		m.row("Доля сообщений", percent(c.Messages, m.Stats.Messages))
	}
	m.row(m.Options.Decorate("💬 Сообщений"), "**"+number(c.Messages)+"**")
	m.row(m.Options.Decorate("📝 Текстовых сообщений"), textCount)
	m.row(m.Options.Decorate("🔄 Пересланных сообщений"), withShare(meta.Forwarded, c.Messages))
	m.row(m.Options.Decorate("❤️ Получено реакций"), reactions.Count)
	m.heading("Медиа и вложения")
	m.metrics()
	m.media(c)
	m.heading("Редактирование, пересылки и боты")
	m.metrics()
	m.row("С отметкой редактирования", withShare(meta.Edited, c.Messages))
	m.row("Уникальных источников пересылок", len(meta.Sources))
	m.row("Сообщений через ботов", withShare(meta.ViaBot, c.Messages))
	m.row("Уникальных ботов", len(meta.Bots))
	if m.Options.Allows(report.Source) {
		m.ranking("Источники пересылок", analytics.TopFrequency(meta.Sources, m.Options.Top), false)
		m.ranking("Боты", analytics.TopFrequency(meta.Bots, m.Options.Top), false)
	}

	m.heading(m.Options.Decorate("❤️ Реакции"))
	m.metrics()
	m.reactions(u, c, reactions)
}

func (m *markdown) media(c analytics.Counters) {
	m.row("Фотографий", c.Photos)
	m.row("Стикеров", c.Stickers)
	m.row("Видео", c.Videos)
	m.row("Кружочков", c.Circles)
	m.row("Голосовых", c.Voice)
	m.row("Аудиозаписей", c.Audio)
	m.row("GIF", c.Animations)
	m.row("Документов", c.Documents)
	m.row("Прочих вложений", c.Other)
	m.row("Длительность голосовых", report.FormatDuration(c.VoiceSeconds))
	m.row("Длительность кружочков", report.FormatDuration(c.CircleSeconds))
	m.row("Размер вложений", decimal(float64(c.Bytes)/(1024*1024))+" МиБ")
}

func (m *markdown) reactions(u *analytics.UserStats, c analytics.Counters, reactions analytics.ReactionStats) {
	m.row("Уникальных реакций", len(reactions.Frequency))
	m.row("Сообщений с реакциями", withShare(reactions.Messages, c.Messages))
	m.row("Максимум реакций на сообщение", reactions.Max)
	if u == nil {
		n := analytics.CountSentReactions(m.Stats)
		m.row("Реакций с известным автором", number(n)+" из "+number(reactions.Count)+" ("+percent(n, reactions.Count)+")")
	}
	if m.Options.Allows(report.Reaction) {
		m.ranking("Полученные реакции", analytics.TopFrequency(reactions.Frequency, m.Options.Top), false)
	}
	if u != nil {
		sent := m.Stats.SentReactions[u.ID]
		if sent != nil {
			m.heading("Поставленные реакции (по данным recent)")
			m.metrics()
			m.row("Всего поставлено", sent.Count)
			m.row("Уникальных реакций", len(sent.Frequency))
			if m.Options.Allows(report.Reaction) {
				m.ranking("Любимые реакции", analytics.TopFrequency(sent.Frequency, m.Options.Top), false)
			}
			m.ranking("Кому чаще всего ставит реакции", m.Recipients(sent.Recipients), true)
		}
	}
}

func (m *markdown) textSection() {
	if m.User != nil {
		m.textStats(m.User.Text, true)
	} else {
		m.textStats(m.Stats.Text, false)
	}
}

func (m *markdown) textStats(t analytics.TextStats, personal bool) {
	if t.Messages == 0 {
		m.line("Нет текстовых сообщений.")
		return
	}
	m.metrics()
	m.row("Текстовых сообщений", t.Messages)
	m.row("Слов", t.Words)
	m.row("Символов", t.Characters)
	m.row("Символов без пробелов", t.CharactersNoSpace)
	m.row("Однословных сообщений", t.SingleWord)
	m.row("Среднее количество слов", decimal(analytics.AverageMessages(t.Words, t.Messages)))
	m.row("Средняя длина сообщения", decimal(analytics.AverageMessages(t.Characters, t.Messages)))
	m.row("Медианная длина сообщения", decimal(analytics.Median(t.Lengths)))
	m.row("Длина самого длинного сообщения", t.LongestMessage)
	if d, err := analytics.ParseDate(t.LongestDate); err == nil {
		m.row("Дата отправки", timestamp(d))
	}
	m.row("Уникальных словоформ", len(t.WordFrequency))
	m.row("Встретились один раз", analytics.CountSingles(t.WordFrequency))
	m.row("Лексическое разнообразие", percent(len(t.WordFrequency), t.Words))
	if m.Options.Allows(report.Vocabulary) {
		m.ranking("Популярные слова без стоп-слов", analytics.TopFrequency(analytics.FilterWords(t.WordFrequency), m.Options.Top), false)
		m.ranking("Любимые фразы", analytics.TopPhrases(t.PhraseFrequency, m.Options.Top), false)
	}
	if personal && m.Options.Allows(report.Vocabulary) {
		m.signatures("Фирменные слова", analytics.SignatureWords(t, m.Stats.Text, m.Options.Top))
		m.signatures("Фирменные фразы", analytics.SignaturePhrases(t, m.Stats.Text, m.Options.Top))
	}
	if m.Full {
		m.emoji(t)
	}
	s := t.Style
	m.heading("Стиль общения")
	m.metrics()
	m.row("Сообщений со смехом", withShare(s.LaughMessages, t.Messages))
	m.row("Сообщений капсом", withShare(s.CapsMessages, t.Messages))
	m.row("Сообщений с вопросами", withShare(s.QuestionMessages, t.Messages))
	m.row("Сообщений с восклицаниями", withShare(s.ExclamationMessages, t.Messages))
	m.row("Вопросительных знаков", s.QuestionMarks)
	m.row("Восклицательных знаков", s.ExclamationMarks)
	m.row("Многоточий", s.Ellipses)
	if m.Full {
		m.links(t)
	}
}

func (m *markdown) emoji(t analytics.TextStats) {
	if m.Full {
		m.heading("Эмодзи")
	}
	m.metrics()
	m.row("Всего эмодзи", t.EmojiCount)
	m.row("Уникальных эмодзи", len(t.EmojiFrequency))
	m.row("Сообщений с эмодзи", withShare(t.EmojiMessages, t.Messages))
	if m.Options.Allows(report.Emoji) {
		m.ranking("Популярные эмодзи", analytics.TopFrequency(t.EmojiFrequency, m.Options.Top), false)
	}
}

func (m *markdown) links(t analytics.TextStats) {
	l := t.Links
	if m.Full {
		m.heading("Ссылки")
	}
	m.metrics()
	m.row("Всего ссылок", l.Count)
	m.row("Уникальных ссылок", len(l.URLs))
	m.row("Уникальных доменов", len(l.Domains))
	m.row("Сообщений со ссылками", withShare(l.Messages, t.Messages))
	if m.Options.Allows(report.Domain) {
		m.ranking("Домены", analytics.TopFrequency(l.Domains, m.Options.Top), false)
	}
}

func (m *markdown) signatures(title string, items []analytics.SignaturePhrase) {
	if len(items) == 0 {
		return
	}
	m.heading(title)
	m.table("Выражение", ":Участник", ":Весь чат", ":Доля")
	for _, item := range items {
		m.row(mdEscape(item.Value), item.Count, item.Total, decimal(item.Share)+"%")
	}
}

func (m *markdown) compare() {
	nominations := make(map[string]int)
	for _, item := range awards.Ranking(m.Awards, m.Pairs) {
		nominations[item.Value] = item.Count
	}
	m.table(":Место", "Участник", ":Сообщения", ":Доля", ":Награды")
	place := 0
	for i, u := range m.users {
		if i == 0 || u.Messages != m.users[i-1].Messages {
			place = i + 1
		}
		m.row(m.place(place), m.name(u.ID), u.Messages, percent(u.Messages, m.Stats.Messages), nominations[u.ID])
	}
	m.heading("Текст")
	m.table("Участник", ":Слов", ":Символов", ":Средняя длина")
	for _, u := range m.users {
		m.row(m.name(u.ID), u.Text.Words, u.Text.Characters, decimal(analytics.AverageMessages(u.Text.Characters, u.Text.Messages)))
	}
	m.heading("Реакции и ответы")
	m.table("Участник", ":Получено реакций", ":Поставлено", ":Ответов Telegram", ":Получено ответов")
	for _, u := range m.users {
		sent := 0
		if s := m.Stats.SentReactions[u.ID]; s != nil {
			sent = s.Count
		}
		var replies analytics.ReplyStats
		if b := m.Behavior.Users[u.ID]; b != nil {
			replies = b.Replies
		}
		m.row(m.name(u.ID), u.Reactions.Count, sent, replies.Sent, replies.Received)
	}
	m.heading("Дни общения")
	m.table("Участник", ":Активных дней", ":Личный стрик")
	for _, u := range m.users {
		days := m.Activity.UserDaily[u.ID]
		m.row(m.name(u.ID), len(days), analytics.LongestStreak(days).Days)
	}
	m.heading("Фото, видео и голосовые")
	m.table("Участник", ":Фото", ":Видео", ":Кружочки", ":Голосовые")
	for _, u := range m.users {
		m.row(m.name(u.ID), u.Photos, u.Videos, u.Circles, u.Voice)
	}
	m.heading("Другие вложения")
	m.table("Участник", ":Стикеры", ":GIF", ":Аудио", ":Документы", ":Прочие")
	for _, u := range m.users {
		m.row(m.name(u.ID), u.Stickers, u.Animations, u.Audio, u.Documents, u.Other)
	}
}
