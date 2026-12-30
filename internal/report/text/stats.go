package text

import (
	"fmt"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

func (out textOutput) participants() []*analytics.UserStats {
	users, notice := out.data.LimitUsers(out.data.Users())
	if notice != "" {
		fmt.Fprintln(out.w, "\n"+notice)
	}
	return users
}

// функция вывода статистики
func (out textOutput) printStats(stats analytics.Stats, activity analytics.Activity, behavior analytics.BehaviorStats) {
	fmt.Fprintln(out.w, "\nСтатистика переписки")
	fmt.Fprintln(out.w, "Количество отправителей:", len(stats.Users))

	out.printCounters(stats.Counters)
	out.printMetaStats(stats.Meta, stats.Messages)
	out.printTextStats(stats.Text)
	out.printReactionStats(stats.Reactions, stats.Messages)

	identified := analytics.CountSentReactions(stats)

	fmt.Fprintf(out.w, "\nРеакций с известным автором: %d из %d (%.2f%%)\n",
		identified,
		stats.Reactions.Count,
		analytics.Percentage(identified, stats.Reactions.Count),
	)

	// Статистика каждого чатерса по убыванию активности
	for _, user := range out.participants() {
		fmt.Fprintln(out.w, "\nУчастник:", user.Name)
		out.printParticipant(user, stats, activity, behavior)
	}
}

func (out textOutput) printParticipant(user *analytics.UserStats, stats analytics.Stats, activity analytics.Activity, behavior analytics.BehaviorStats) {
	// Доля сообщений участника
	percent := analytics.Percentage(user.Messages, stats.Messages)
	fmt.Fprintf(out.w, "Активность: %.2f%%\n", percent)

	out.printCounters(user.Counters)
	out.printMetaStats(user.Meta, user.Messages)
	out.printTextStats(user.Text)
	out.printParticipantBehavior(user.ID, behavior, stats.Users)
	out.printReactionStats(user.Reactions, user.Messages)
	out.printSentReactions(stats.SentReactions[user.ID], stats.Users)
	out.signatures(user, stats)
	if out.User == "" {
		out.printStreak("Личный стрик", analytics.LongestStreak(activity.UserDaily[user.ID]))
	}
}

// счетчики сообщений и вложений
func (out textOutput) printCounters(c analytics.Counters) {
	fmt.Fprintln(out.w, "Сообщений:", c.Messages)
	fmt.Fprintln(out.w, "Фотографий:", c.Photos)
	fmt.Fprintln(out.w, "Стикеров:", c.Stickers)
	fmt.Fprintln(out.w, "Видео:", c.Videos)
	fmt.Fprintln(out.w, "Кружочков:", c.Circles)
	fmt.Fprintln(out.w, "Голосовых:", c.Voice)
	fmt.Fprintln(out.w, "Аудиозаписей:", c.Audio)
	fmt.Fprintln(out.w, "GIF:", c.Animations)
	fmt.Fprintln(out.w, "Документов:", c.Documents)
	fmt.Fprintln(out.w, "Прочих вложений:", c.Other)

	// Продолжительность голосовых и кружочков
	fmt.Fprintln(out.w, "Длительность голосовых:", report.FormatDuration(c.VoiceSeconds))
	fmt.Fprintln(out.w, "Длительность кружочков:", report.FormatDuration(c.CircleSeconds))
	// Переводим байты в мебибайты
	fmt.Fprintf(out.w, "Размер вложений: %.2f МиБ\n", float64(c.Bytes)/(1024*1024))
}

// Вывод текстовой статистики
func (out textOutput) printTextStats(stats analytics.TextStats) {
	fmt.Fprintln(out.w, "\nТекстовая статистика")

	if stats.Messages == 0 {
		fmt.Fprintln(out.w, "Нет текстовых сообщений")
		return
	}

	fmt.Fprintln(out.w, "Текстовых сообщений:", stats.Messages)
	fmt.Fprintln(out.w, "Слов:", stats.Words)
	fmt.Fprintln(out.w, "Символов:", stats.Characters)
	fmt.Fprintln(out.w, "Символов без пробелов:", stats.CharactersNoSpace)
	fmt.Fprintln(out.w, "Однословных сообщений:", stats.SingleWord)

	avgWords := float64(stats.Words) / float64(stats.Messages)
	avgChars := float64(stats.Characters) / float64(stats.Messages)

	fmt.Fprintf(out.w, "Среднее количество слов: %.2f\n", avgWords)
	fmt.Fprintf(out.w, "Средняя длина сообщения: %.2f\n", avgChars)
	fmt.Fprintf(out.w, "Медианная длина сообщения: %.2f\n",
		analytics.Median(stats.Lengths))

	fmt.Fprintln(out.w, "Длина самого длинного сообщения:",
		stats.LongestMessage)

	date, err := analytics.ParseDate(stats.LongestDate)
	if err == nil {
		fmt.Fprintln(out.w, "Дата отправки:",
			date.Format("02.01.2006 15:04:05"))
	}

	// Лексическая статистика
	unique := len(stats.WordFrequency)
	singles := analytics.CountSingles(stats.WordFrequency)

	fmt.Fprintln(out.w, "\nЛексическая статистика")
	fmt.Fprintln(out.w, "Уникальных словоформ:", unique)
	fmt.Fprintln(out.w, "Встретились один раз:", singles)

	fmt.Fprintf(out.w, "Лексическое разнообразие: %.2f%%\n",
		analytics.Percentage(unique, stats.Words))

	if out.Allows(report.Vocabulary) {
		filtered := analytics.FilterWords(stats.WordFrequency)

		out.printFrequency(fmt.Sprintf("Топ-%d слов без стоп-слов", out.Top),
			analytics.TopFrequency(filtered, out.Top))

		out.printFrequency(fmt.Sprintf("Топ-%d любимых фраз", out.Top),
			analytics.TopPhrases(stats.PhraseFrequency, out.Top))

	}
	if out.data.Full {
		out.printEmojiStats(stats)
	}
	out.printStyleStats(stats.Style, stats.Messages)
	if out.data.Full {
		out.printLinkStats(stats.Links, stats.Messages)
	}
}

// Вывод частотного рейтинга
func (out textOutput) printFrequency(title string, items []analytics.Frequency) {
	if len(items) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\n"+title)

	for i, item := range items {
		fmt.Fprintf(out.w, "%2d. %-20s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printSignature(title string, items []analytics.SignaturePhrase) {
	if len(items) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\n"+title)

	for i, item := range items {
		fmt.Fprintf(out.w,
			"%2d. %-25s — %d из %d (%.2f%%)\n",
			i+1,
			item.Value,
			item.Count,
			item.Total,
			item.Share,
		)
	}
}

func (out textOutput) printEmojiStats(stats analytics.TextStats) {
	if stats.EmojiCount == 0 && !out.Emoji {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика эмодзи")

	fmt.Fprintf(out.w, "Всего эмодзи: %d\n", stats.EmojiCount)
	fmt.Fprintf(out.w, "Уникальных эмодзи: %d\n", len(stats.EmojiFrequency))
	fmt.Fprintf(out.w, "Сообщений с эмодзи: %d\n", stats.EmojiMessages)

	fmt.Fprintf(out.w, "Доля текстовых сообщений с эмодзи: %.2f%%\n",
		analytics.Percentage(stats.EmojiMessages, stats.Messages))

	if !out.Allows(report.Emoji) {
		return
	}
	fmt.Fprintf(out.w, "\nТоп-%d эмодзи\n", out.Top)

	for i, item := range report.EmojiRanking(stats.EmojiFrequency, out.Top) {
		fmt.Fprintf(out.w, "%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printReactionStats(stats analytics.ReactionStats, messages int) {
	if stats.Count == 0 && !out.Reactions {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика реакций")

	fmt.Fprintf(out.w, "Получено реакций: %d\n", stats.Count)
	fmt.Fprintf(out.w, "Уникальных реакций: %d\n", len(stats.Frequency))
	fmt.Fprintf(out.w, "Сообщений с реакциями: %d\n", stats.Messages)

	fmt.Fprintf(out.w, "Доля сообщений с реакциями: %.2f%%\n",
		analytics.Percentage(stats.Messages, messages))

	fmt.Fprintf(out.w, "Максимум реакций на сообщение: %d\n", stats.Max)

	if !out.Allows(report.Reaction) {
		return
	}
	fmt.Fprintf(out.w, "\nТоп-%d реакций\n", out.Top)

	for i, item := range report.EmojiRanking(stats.Frequency, out.Top) {
		fmt.Fprintf(out.w, "%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printSentReactions(
	stats *analytics.SentReactionStats,
	users map[string]*analytics.UserStats,
) {
	if stats == nil || stats.Count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nПоставленные реакции (по данным recent)")

	fmt.Fprintf(out.w, "Всего поставлено: %d\n", stats.Count)
	fmt.Fprintf(out.w, "Уникальных реакций: %d\n", len(stats.Frequency))

	if out.Allows(report.Reaction) {
		fmt.Fprintln(out.w, "\nЛюбимые реакции")

		for i, item := range report.EmojiRanking(stats.Frequency, out.Top) {
			fmt.Fprintf(out.w, "%2d. %s — %d\n",
				i+1, item.Value, item.Count)
		}

	}
	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nКому чаще всего ставит реакции")

	for i, item := range out.data.Recipients(stats.Recipients) {
		name := out.awardUserName(item.Value, users)

		fmt.Fprintf(out.w, "%2d. %-20s — %d\n",
			i+1, name, item.Count)
	}
}

// Выводим статистику стиля общения
func (out textOutput) printStyleStats(stats analytics.StyleStats, messages int) {
	if messages == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСтиль общения")

	fmt.Fprintf(out.w, "Сообщений со смехом: %d (%.2f%%)\n",
		stats.LaughMessages,
		analytics.Percentage(stats.LaughMessages, messages))

	fmt.Fprintf(out.w, "Сообщений капсом: %d (%.2f%%)\n",
		stats.CapsMessages,
		analytics.Percentage(stats.CapsMessages, messages))

	fmt.Fprintf(out.w, "Сообщений с вопросами: %d (%.2f%%)\n",
		stats.QuestionMessages,
		analytics.Percentage(stats.QuestionMessages, messages))

	fmt.Fprintf(out.w, "Сообщений с восклицаниями: %d (%.2f%%)\n",
		stats.ExclamationMessages,
		analytics.Percentage(stats.ExclamationMessages, messages))

	fmt.Fprintln(out.w)

	fmt.Fprintf(out.w, "Вопросительных знаков: %d\n", stats.QuestionMarks)
	fmt.Fprintf(out.w, "Восклицательных знаков: %d\n", stats.ExclamationMarks)
	fmt.Fprintf(out.w, "Многоточий: %d\n", stats.Ellipses)
}

// Выводим статистику ссылок
func (out textOutput) printLinkStats(stats analytics.LinkStats, messages int) {
	if stats.Count == 0 && !out.Links {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика ссылок")
	fmt.Fprintln(out.w, "Всего ссылок:", stats.Count)
	fmt.Fprintln(out.w, "Уникальных ссылок:", len(stats.URLs))
	fmt.Fprintln(out.w, "Уникальных доменов:", len(stats.Domains))
	fmt.Fprintln(out.w, "Сообщений со ссылками:", stats.Messages)

	fmt.Fprintf(out.w,
		"Доля текстовых сообщений со ссылками: %.2f%%\n",
		analytics.Percentage(stats.Messages, messages),
	)

	if !out.Allows(report.Domain) {
		return
	}
	out.printFrequency(
		fmt.Sprintf("Топ-%d доменов", out.Top),
		analytics.TopFrequency(stats.Domains, out.Top),
	)
}

// Статистика редактирований, пересылок и ботов
func (out textOutput) printMetaStats(stats analytics.MessageMetaStats, total int) {
	if total == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nДополнительная статистика сообщений")

	fmt.Fprintf(out.w, "С отметкой редактирования: %d (%.2f%%)\n",
		stats.Edited, analytics.Percentage(stats.Edited, total))

	fmt.Fprintf(out.w, "Пересланных сообщений: %d (%.2f%%)\n",
		stats.Forwarded, analytics.Percentage(stats.Forwarded, total))

	fmt.Fprintf(out.w, "Уникальных источников пересылок: %d\n",
		len(stats.Sources))

	fmt.Fprintf(out.w, "Сообщений через ботов: %d (%.2f%%)\n",
		stats.ViaBot, analytics.Percentage(stats.ViaBot, total))

	fmt.Fprintf(out.w, "Уникальных ботов: %d\n", len(stats.Bots))

	if !out.Allows(report.Source) {
		return
	}
	if len(stats.Sources) > 0 {
		fmt.Fprintf(out.w, "\nТоп-%d источников пересылок\n", out.Top)

		for i, item := range analytics.TopFrequency(stats.Sources, out.Top) {
			fmt.Fprintf(out.w, "%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}

	if len(stats.Bots) > 0 {
		fmt.Fprintf(out.w, "\nТоп-%d ботов\n", out.Top)

		for i, item := range analytics.TopFrequency(stats.Bots, out.Top) {
			fmt.Fprintf(out.w, "%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}
}

func (out textOutput) signatures(user *analytics.UserStats, stats analytics.Stats) {
	if !out.Allows(report.Vocabulary) {
		return
	}
	out.printSignature(
		"Фирменные слова",
		analytics.SignatureWords(user.Text, stats.Text, out.Top),
	)

	out.printSignature(
		"Фирменные фразы",
		analytics.SignaturePhrases(user.Text, stats.Text, out.Top),
	)
}
