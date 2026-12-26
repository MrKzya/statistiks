package main

func (m *markdown) overview() { m.general(m.user) }

func (m *markdown) general(u *UserStats) {
	c, meta, reactions := m.stats.Counters, m.stats.Meta, m.stats.Reactions
	textCount := m.stats.Text.Messages
	m.metrics()
	if u == nil {
		m.row("Тип чата", mdEscape(m.chat.Type))
		m.row("Количество записей", len(m.chat.Messages))
		m.row("Количество отправителей", len(m.users))
	} else {
		c, meta, reactions = u.Counters, u.Meta, u.Reactions
		textCount = u.Text.Messages
		m.row("Доля сообщений", percent(c.Messages, m.stats.Messages))
	}
	m.row("💬 Сообщений", "**"+number(c.Messages)+"**")
	m.row("📝 Текстовых сообщений", textCount)
	m.row("🔄 Пересланных сообщений", withShare(meta.Forwarded, c.Messages))
	m.row("❤️ Получено реакций", reactions.Count)
	m.heading("Медиа и вложения")
	m.metrics()
	m.row("Фотографий", c.Photos)
	m.row("Стикеров", c.Stickers)
	m.row("Видео", c.Videos)
	m.row("Кружочков", c.Circles)
	m.row("Голосовых", c.Voice)
	m.row("Аудиозаписей", c.Audio)
	m.row("GIF", c.Animations)
	m.row("Документов", c.Documents)
	m.row("Прочих вложений", c.Other)
	m.row("Длительность голосовых", formatDuration(c.VoiceSeconds))
	m.row("Длительность кружочков", formatDuration(c.CircleSeconds))
	m.row("Размер вложений", decimal(float64(c.Bytes)/(1024*1024))+" МиБ")
	m.heading("Редактирование, пересылки и боты")
	m.metrics()
	m.row("С отметкой редактирования", withShare(meta.Edited, c.Messages))
	m.row("Уникальных источников пересылок", len(meta.Sources))
	m.row("Сообщений через ботов", withShare(meta.ViaBot, c.Messages))
	m.row("Уникальных ботов", len(meta.Bots))
	m.ranking("Источники пересылок", topFrequency(meta.Sources, m.Top), false)
	m.ranking("Боты", topFrequency(meta.Bots, m.Top), false)

	m.heading("❤️ Реакции")
	m.metrics()
	m.row("Уникальных реакций", len(reactions.Frequency))
	m.row("Сообщений с реакциями", withShare(reactions.Messages, c.Messages))
	m.row("Максимум реакций на сообщение", reactions.Max)
	if u == nil {
		n := countSentReactions(m.stats)
		m.row("Реакций с известным автором", number(n)+" из "+number(reactions.Count)+" ("+percent(n, reactions.Count)+")")
	}
	m.ranking("Полученные реакции", topFrequency(reactions.Frequency, m.Top), false)
	if u != nil {
		sent := m.stats.SentReactions[u.ID]
		if sent != nil {
			m.heading("Поставленные реакции (по данным recent)")
			m.metrics()
			m.row("Всего поставлено", sent.Count)
			m.row("Уникальных реакций", len(sent.Frequency))
			m.ranking("Любимые реакции", topFrequency(sent.Frequency, m.Top), false)
			m.ranking("Кому чаще всего ставит реакции", topFrequency(sent.Recipients, m.Top), true)
		}
	}
}

func (m *markdown) textSection() {
	if m.user != nil {
		m.textStats(m.user.Text, true)
	} else {
		m.textStats(m.stats.Text, false)
	}
}

func (m *markdown) textStats(t TextStats, personal bool) {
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
	m.row("Среднее количество слов", decimal(averageMessages(t.Words, t.Messages)))
	m.row("Средняя длина сообщения", decimal(averageMessages(t.Characters, t.Messages)))
	m.row("Медианная длина сообщения", decimal(median(t.Lengths)))
	m.row("Длина самого длинного сообщения", t.LongestMessage)
	if d, err := parseDate(t.LongestDate); err == nil {
		m.row("Дата отправки", timestamp(d))
	}
	m.row("Уникальных словоформ", len(t.WordFrequency))
	m.row("Встретились один раз", countSingles(t.WordFrequency))
	m.row("Лексическое разнообразие", percent(len(t.WordFrequency), t.Words))
	m.ranking("Популярные слова без стоп-слов", topFrequency(filterWords(t.WordFrequency), m.Top), false)
	m.ranking("Любимые фразы", topPhrases(t.PhraseFrequency, m.Top), false)
	if personal {
		m.signatures("Фирменные слова", signatureWords(t, m.stats.Text, m.Top))
		m.signatures("Фирменные фразы", signaturePhrases(t, m.stats.Text, m.Top))
	}
	m.heading("Эмодзи")
	m.metrics()
	m.row("Всего эмодзи", t.EmojiCount)
	m.row("Уникальных эмодзи", len(t.EmojiFrequency))
	m.row("Сообщений с эмодзи", withShare(t.EmojiMessages, t.Messages))
	m.ranking("Популярные эмодзи", topFrequency(t.EmojiFrequency, m.Top), false)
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
	l := t.Links
	m.heading("Ссылки")
	m.metrics()
	m.row("Всего ссылок", l.Count)
	m.row("Уникальных ссылок", len(l.URLs))
	m.row("Уникальных доменов", len(l.Domains))
	m.row("Сообщений со ссылками", withShare(l.Messages, t.Messages))
	m.ranking("Домены", topFrequency(l.Domains, m.Top), false)
}

func (m *markdown) signatures(title string, items []SignaturePhrase) {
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
	awards := make(map[string]int)
	for _, item := range awardRanking(m.awards, m.pairs) {
		awards[item.Value] = item.Count
	}
	m.table(":Место", "Участник", ":Сообщения", ":Доля", ":Награды")
	place := 0
	for i, u := range m.users {
		if i == 0 || u.Messages != m.users[i-1].Messages {
			place = i + 1
		}
		m.row(placeLabel(place), m.name(u.ID), u.Messages, percent(u.Messages, m.stats.Messages), awards[u.ID])
	}
	m.heading("Текст")
	m.table("Участник", ":Слов", ":Символов", ":Средняя длина")
	for _, u := range m.users {
		m.row(m.name(u.ID), u.Text.Words, u.Text.Characters, decimal(averageMessages(u.Text.Characters, u.Text.Messages)))
	}
	m.heading("Реакции и ответы")
	m.table("Участник", ":Получено реакций", ":Поставлено", ":Ответов Telegram", ":Получено ответов")
	for _, u := range m.users {
		sent := 0
		if s := m.stats.SentReactions[u.ID]; s != nil {
			sent = s.Count
		}
		var replies ReplyStats
		if b := m.behavior.Users[u.ID]; b != nil {
			replies = b.Replies
		}
		m.row(m.name(u.ID), u.Reactions.Count, sent, replies.Sent, replies.Received)
	}
	m.heading("Дни общения")
	m.table("Участник", ":Активных дней", ":Личный стрик")
	for _, u := range m.users {
		days := m.activity.UserDaily[u.ID]
		m.row(m.name(u.ID), len(days), longestStreak(days).Days)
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
