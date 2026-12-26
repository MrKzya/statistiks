package main

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"time"
)

type textOutput struct {
	Config
	w io.Writer
}

func (out textOutput) write(r *report) {
	user := r.user
	if user != nil {
		fmt.Fprintln(out.w, "Участник:", awardUserName(user.ID, r.stats.Users))
	}
	if r.full {
		if user == nil {
			out.printChatInfo(r.chat, r.activity)
			out.printStats(r.stats, r.activity, r.behavior)
		} else {
			out.printParticipant(user, r.stats, r.activity, r.behavior)
		}
	}
	if r.full || out.Activity {
		out.printActivity(r.activity)
	}
	if r.full || out.Behavior {
		if user == nil {
			out.printBehavior(r.behavior)
		} else if !r.full {
			fmt.Fprintln(out.w, "\nПоведенческая статистика")
			out.printParticipantBehavior(user.ID, r.behavior, r.stats.Users)
		}
		out.printInteractions(r.interactions, r.stats.Users)
	}
	if r.full || out.Awards {
		out.printAwards(r.awards, r.stats.Users)
		out.printPairAward(r.pairs, r.stats.Users)
		out.printAwardRanking(r.awards, r.pairs, r.stats.Users)
	}
}

// функция вывода информации о чате
func (out textOutput) printChatInfo(chat Chat, activity Activity) {
	fmt.Fprintln(out.w, "Название:", chat.Name)
	fmt.Fprintln(out.w, "Тип:", chat.Type)
	fmt.Fprintln(out.w, "ID:", chat.ID)
	fmt.Fprintln(out.w, "Количество записей:", len(chat.Messages))

	out.printMessageDates(activity)
}

func (out textOutput) printMessageDates(activity Activity) {
	if activity.Messages > 0 {
		fmt.Fprintln(out.w, "Первое сообщение:",
			activity.FirstMessage.Format("02.01.2006 15:04:05"))
		fmt.Fprintln(out.w, "Последнее сообщение:",
			activity.LastMessage.Format("02.01.2006 15:04:05"))
	}
}

// функция вывода статистики
func (out textOutput) printStats(stats Stats, activity Activity, behavior BehaviorStats) {
	fmt.Fprintln(out.w, "\nСтатистика переписки")
	fmt.Fprintln(out.w, "Количество отправителей:", len(stats.Users))

	out.printCounters(stats.Counters)
	out.printMetaStats(stats.Meta, stats.Messages)
	out.printTextStats(stats.Text)
	out.printReactionStats(stats.Reactions, stats.Messages)

	identified := countSentReactions(stats)

	fmt.Fprintf(out.w, "\nРеакций с известным автором: %d из %d (%.2f%%)\n",
		identified,
		stats.Reactions.Count,
		percentage(identified, stats.Reactions.Count),
	)

	// Статистика каждого чатерса по убыванию активности
	for _, user := range sortedUsers(stats) {
		fmt.Fprintln(out.w, "\nУчастник:", user.Name)
		out.printParticipant(user, stats, activity, behavior)
	}
}

func (out textOutput) printParticipant(user *UserStats, stats Stats, activity Activity, behavior BehaviorStats) {
	// Доля сообщений участника
	percent := percentage(user.Messages, stats.Messages)
	fmt.Fprintf(out.w, "Активность: %.2f%%\n", percent)

	out.printCounters(user.Counters)
	out.printMetaStats(user.Meta, user.Messages)
	out.printTextStats(user.Text)
	out.printParticipantBehavior(user.ID, behavior, stats.Users)
	out.printReactionStats(user.Reactions, user.Messages)
	out.printSentReactions(stats.SentReactions[user.ID], stats.Users)
	out.printSignature(
		"Фирменные слова",
		signatureWords(user.Text, stats.Text, out.Top),
	)

	out.printSignature(
		"Фирменные фразы",
		signaturePhrases(user.Text, stats.Text, out.Top),
	)
	if out.User == "" {
		out.printStreak("Личный стрик", longestStreak(activity.UserDaily[user.ID]))
	}
}

func (out textOutput) printParticipantBehavior(id string, behavior BehaviorStats, users map[string]*UserStats) {
	user := behavior.Users[id]
	if user == nil {
		if out.User != "" {
			fmt.Fprintln(out.w, "Нет данных о поведении")
		}
		return
	}
	out.printUserBehavior(user, len(behavior.Dialogues))
	out.printReplyStats(user.Replies, users)
}

// счетчики сообщений и вложений
func (out textOutput) printCounters(c Counters) {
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
	fmt.Fprintln(out.w, "Длительность голосовых:", formatDuration(c.VoiceSeconds))
	fmt.Fprintln(out.w, "Длительность кружочков:", formatDuration(c.CircleSeconds))
	// Переводим байты в мебибайты
	fmt.Fprintf(out.w, "Размер вложений: %.2f МиБ\n", float64(c.Bytes)/(1024*1024))
}

// преобразуем дату в дд.мм.гггг
func formatDate(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}

	return parsed.Format("02.01.2006")
}

func formatDuration(seconds int) string {
	hours := seconds / 3600
	minutes := seconds % 3600 / 60
	seconds = seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// временная статистикаа
func (out textOutput) printActivity(activity Activity) {
	if out.User == "" {
		fmt.Fprintln(out.w, "\nАктивность переписки")
	} else {
		fmt.Fprintln(out.w, "\nАктивность участника")
		if out.Activity {
			fmt.Fprintln(out.w, "Сообщений с корректной датой:", activity.Messages)
		}
		out.printMessageDates(activity)
	}

	if len(activity.Daily) == 0 {
		fmt.Fprintln(out.w, "Нет сообщений с корректной датой")
		return
	}

	// Границы переписки
	fmt.Fprintln(out.w, "Активных дней:", len(activity.Daily))

	// Количество сообщений по часам
	fmt.Fprintln(out.w, "\nАктивность по часам")

	for hour, count := range activity.Hourly {
		fmt.Fprintf(out.w, "%02d:00 — %d\n", hour, count)
	}

	days := [7]string{
		"Воскресенье",
		"Понедельник",
		"Вторник",
		"Среда",
		"Четверг",
		"Пятница",
		"Суббота",
	}

	fmt.Fprintln(out.w, "\nАктивность по дням недели")

	// дни недели начиная с понедельника
	for i := 1; i <= 7; i++ {
		day := i % 7
		fmt.Fprintf(out.w, "%s — %d\n", days[day], activity.Weekday[day])
	}

	// Продолжительность переписки
	totalDays := calendarDays(activity.FirstMessage, activity.LastMessage)
	activeDays := len(activity.Daily)

	fmt.Fprintln(out.w, "\nОбщая активность")
	fmt.Fprintln(out.w, "Календарных дней:", totalDays)
	fmt.Fprintln(out.w, "Дней молчания:", totalDays-activeDays)

	avgDaily := int(math.Round(averageMessages(activity.Messages, totalDays)))
	avgActive := int(math.Round(averageMessages(activity.Messages, activeDays)))

	fmt.Fprintf(out.w, "В среднем за день: %d %s\n",
		avgDaily, messageWord(avgDaily))

	fmt.Fprintf(out.w, "В среднем за активный день: %d %s\n",
		avgActive, messageWord(avgActive))

	// Рекорды активности
	hour := maxIndex(activity.Hourly[:])
	weekday := maxIndex(activity.Weekday[:])
	monthly := monthlyActivity(activity.Daily)
	yearly := yearlyActivity(activity.Daily)
	day, count := busiestPeriod(activity.Daily)

	fmt.Fprintln(out.w, "\nРекорды активности")

	fmt.Fprintf(out.w, "Самый активный час: %02d:00 — %d %s\n",
		hour, activity.Hourly[hour],
		messageWord(activity.Hourly[hour]))

	fmt.Fprintf(out.w, "Самый активный день недели: %s — %d %s\n",
		days[weekday], activity.Weekday[weekday],
		messageWord(activity.Weekday[weekday]))

	fmt.Fprintf(out.w, "Самая активная дата: %s — %d %s\n",
		formatDate(day), count, messageWord(count))

	// Самый активный месяц
	bestMonth, monthCount := busiestPeriod(monthly)

	if bestMonth != "" {
		fmt.Fprintf(out.w, "Самый активный месяц: %s.%s — %d %s\n",
			bestMonth[5:], bestMonth[:4], monthCount, messageWord(monthCount))
	}

	// Самый активный год
	bestYear, yearCount := busiestPeriod(yearly)

	if bestYear != "" {
		fmt.Fprintf(out.w, "Самый активный год: %s — %d %s\n",
			bestYear, yearCount, messageWord(yearCount))
	}

	// Стрики общения
	fmt.Fprintln(out.w, "\nНепрерывное общение")
	if out.User == "" {
		out.printStreak("Общий стрик", longestStreak(activity.Daily))
		out.printStreak("Совместный стрик", sharedStreak(activity, 2))
	} else {
		out.printStreak("Личный стрик", longestStreak(activity.Daily))
	}

	// Самая продолжительная пауза
	gap := longestGap(activity.Timestamps)

	if gap.Duration > 0 {
		fmt.Fprintln(out.w, "\nСамая долгая пауза")
		fmt.Fprintln(out.w, "Продолжительность:", formatGap(gap.Duration))
		fmt.Fprintln(out.w, "Начало:", gap.Start.Format("02.01.2006 15:04:05"))
		fmt.Fprintln(out.w, "Конец:", gap.End.Format("02.01.2006 15:04:05"))
	}

	// Рекорды активности за различные интервалы
	fmt.Fprintln(out.w, "\nПиковая активность")

	out.printPeak("За минуту", peakActivity(activity.Timestamps, time.Minute))
	out.printPeak("За 5 минут", peakActivity(activity.Timestamps, 5*time.Minute))
	out.printPeak("За 15 минут", peakActivity(activity.Timestamps, 15*time.Minute))
	out.printPeak("За час", peakActivity(activity.Timestamps, time.Hour))
	out.printPeak("За сутки", peakActivity(activity.Timestamps, 24*time.Hour))

	// Активность по месяцам
	fmt.Fprintln(out.w, "\nАктивность по месяцам")
	for _, month := range sortedPeriods(monthly) {
		fmt.Fprintf(out.w, "%s.%s — %d\n",
			month[5:], month[:4], monthly[month])
	}

	// Активность по годам
	fmt.Fprintln(out.w, "\nАктивность по годам")
	for _, year := range sortedPeriods(yearly) {
		fmt.Fprintf(out.w, "%s — %d\n", year, yearly[year])
	}
}

// Выводим продолжительность и границы стрика
func (out textOutput) printStreak(name string, streak Streak) {
	if streak.Days == 0 {
		fmt.Fprintf(out.w, "%s: нет\n", name)
		return
	}

	fmt.Fprintf(out.w, "%s: %d %s (%s — %s)\n",
		name,
		streak.Days,
		dayWord(streak.Days),
		streak.Start.Format("02.01.2006"),
		streak.End.Format("02.01.2006"),
	)
}

// Форматируем продолжительные интервалы времени
func formatGap(duration time.Duration) string {
	return formatGapDays(duration, strconv.Itoa)
}

func formatGapDays(duration time.Duration, digits func(int) string) string {
	seconds := int(duration.Seconds())

	days := seconds / 86400
	remaining := seconds % 86400

	if days > 0 {
		return fmt.Sprintf("%s %s %s", digits(days), dayWord(days),
			formatDuration(remaining))
	}

	return formatDuration(remaining)
}

// Выводим рекорд активности за интервал
func (out textOutput) printPeak(name string, peak Peak) {
	if peak.Count == 0 {
		return
	}

	fmt.Fprintf(out.w, "%s: %d %s\n", name, peak.Count,
		messageWord(peak.Count))

	fmt.Fprintf(out.w, "  %s — %s\n",
		peak.Start.Format("02.01.2006 15:04:05"),
		peak.End.Format("02.01.2006 15:04:05"),
	)
}

// Выбор правильной формы слова
func plural(n int, one, few, many string) string {
	if n%100 >= 11 && n%100 <= 14 {
		return many
	}

	switch n % 10 {
	case 1:
		return one
	case 2, 3, 4:
		return few
	default:
		return many
	}
}

// правильыне склонения
func messageWord(n int) string {
	return plural(n, "сообщение", "сообщения", "сообщений")
}

func dayWord(n int) string {
	return plural(n, "день", "дня", "дней")
}

// Вывод текстовой статистики
func (out textOutput) printTextStats(stats TextStats) {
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
		median(stats.Lengths))

	fmt.Fprintln(out.w, "Длина самого длинного сообщения:",
		stats.LongestMessage)

	date, err := parseDate(stats.LongestDate)
	if err == nil {
		fmt.Fprintln(out.w, "Дата отправки:",
			date.Format("02.01.2006 15:04:05"))
	}

	// Лексическая статистика
	unique := len(stats.WordFrequency)
	singles := countSingles(stats.WordFrequency)

	fmt.Fprintln(out.w, "\nЛексическая статистика")
	fmt.Fprintln(out.w, "Уникальных словоформ:", unique)
	fmt.Fprintln(out.w, "Встретились один раз:", singles)

	fmt.Fprintf(out.w, "Лексическое разнообразие: %.2f%%\n",
		percentage(unique, stats.Words))

	filtered := filterWords(stats.WordFrequency)

	out.printFrequency(fmt.Sprintf("Топ-%d слов без стоп-слов", out.Top),
		topFrequency(filtered, out.Top))

	out.printFrequency(fmt.Sprintf("Топ-%d любимых фраз", out.Top),
		topPhrases(stats.PhraseFrequency, out.Top))

	out.printEmojiStats(stats)
	out.printStyleStats(stats.Style, stats.Messages)
	out.printLinkStats(stats.Links, stats.Messages)
}

// Вывод частотного рейтинга
func (out textOutput) printFrequency(title string, items []Frequency) {
	if len(items) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\n"+title)

	for i, item := range items {
		fmt.Fprintf(out.w, "%2d. %-20s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printSignature(title string, items []SignaturePhrase) {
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

func (out textOutput) printEmojiStats(stats TextStats) {
	if stats.EmojiCount == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика эмодзи")

	fmt.Fprintf(out.w, "Всего эмодзи: %d\n", stats.EmojiCount)
	fmt.Fprintf(out.w, "Уникальных эмодзи: %d\n", len(stats.EmojiFrequency))
	fmt.Fprintf(out.w, "Сообщений с эмодзи: %d\n", stats.EmojiMessages)

	fmt.Fprintf(out.w, "Доля текстовых сообщений с эмодзи: %.2f%%\n",
		percentage(stats.EmojiMessages, stats.Messages))

	fmt.Fprintf(out.w, "\nТоп-%d эмодзи\n", out.Top)

	for i, item := range topFrequency(stats.EmojiFrequency, out.Top) {
		fmt.Fprintf(out.w, "%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printReactionStats(stats ReactionStats, messages int) {
	if stats.Count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика реакций")

	fmt.Fprintf(out.w, "Получено реакций: %d\n", stats.Count)
	fmt.Fprintf(out.w, "Уникальных реакций: %d\n", len(stats.Frequency))
	fmt.Fprintf(out.w, "Сообщений с реакциями: %d\n", stats.Messages)

	fmt.Fprintf(out.w, "Доля сообщений с реакциями: %.2f%%\n",
		percentage(stats.Messages, messages))

	fmt.Fprintf(out.w, "Максимум реакций на сообщение: %d\n", stats.Max)

	fmt.Fprintf(out.w, "\nТоп-%d реакций\n", out.Top)

	for i, item := range topFrequency(stats.Frequency, out.Top) {
		fmt.Fprintf(out.w, "%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (out textOutput) printSentReactions(
	stats *SentReactionStats,
	users map[string]*UserStats,
) {
	if stats == nil || stats.Count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nПоставленные реакции (по данным recent)")

	fmt.Fprintf(out.w, "Всего поставлено: %d\n", stats.Count)
	fmt.Fprintf(out.w, "Уникальных реакций: %d\n", len(stats.Frequency))

	fmt.Fprintln(out.w, "\nЛюбимые реакции")

	for i, item := range topFrequency(stats.Frequency, out.Top) {
		fmt.Fprintf(out.w, "%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}

	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nКому чаще всего ставит реакции")

	for i, item := range topFrequency(stats.Recipients, out.Top) {
		name := item.Value

		if recipient := users[item.Value]; recipient != nil {
			if recipient.Name != "" {
				name = recipient.Name
			}
		}

		fmt.Fprintf(out.w, "%2d. %-20s — %d\n",
			i+1, name, item.Count)
	}
}

// Выводим статистику стиля общения
func (out textOutput) printStyleStats(stats StyleStats, messages int) {
	if messages == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСтиль общения")

	fmt.Fprintf(out.w, "Сообщений со смехом: %d (%.2f%%)\n",
		stats.LaughMessages,
		percentage(stats.LaughMessages, messages))

	fmt.Fprintf(out.w, "Сообщений капсом: %d (%.2f%%)\n",
		stats.CapsMessages,
		percentage(stats.CapsMessages, messages))

	fmt.Fprintf(out.w, "Сообщений с вопросами: %d (%.2f%%)\n",
		stats.QuestionMessages,
		percentage(stats.QuestionMessages, messages))

	fmt.Fprintf(out.w, "Сообщений с восклицаниями: %d (%.2f%%)\n",
		stats.ExclamationMessages,
		percentage(stats.ExclamationMessages, messages))

	fmt.Fprintln(out.w)

	fmt.Fprintf(out.w, "Вопросительных знаков: %d\n", stats.QuestionMarks)
	fmt.Fprintf(out.w, "Восклицательных знаков: %d\n", stats.ExclamationMarks)
	fmt.Fprintf(out.w, "Многоточий: %d\n", stats.Ellipses)
}

// Выводим статистику ссылок
func (out textOutput) printLinkStats(stats LinkStats, messages int) {
	if stats.Count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСтатистика ссылок")
	fmt.Fprintln(out.w, "Всего ссылок:", stats.Count)
	fmt.Fprintln(out.w, "Уникальных ссылок:", len(stats.URLs))
	fmt.Fprintln(out.w, "Уникальных доменов:", len(stats.Domains))
	fmt.Fprintln(out.w, "Сообщений со ссылками:", stats.Messages)

	fmt.Fprintf(out.w,
		"Доля текстовых сообщений со ссылками: %.2f%%\n",
		percentage(stats.Messages, messages),
	)

	out.printFrequency(
		fmt.Sprintf("Топ-%d доменов", out.Top),
		topFrequency(stats.Domains, out.Top),
	)
}

// Выводим статистику диалогов
func (out textOutput) printBehavior(stats BehaviorStats) {
	fmt.Fprintln(out.w, "\nПоведенческая статистика")

	count := len(stats.Dialogues)

	if count == 0 {
		fmt.Fprintln(out.w, "Нет данных")
		return
	}

	fmt.Fprintf(out.w, "Всего диалогов: %d\n", count)

	fmt.Fprintf(out.w, "Порог разделения диалогов: %s\n",
		formatDuration(int(dialogueGap.Seconds())))

	fmt.Fprintf(out.w, "Диалогов без ответа: %d (%.2f%%)\n",
		stats.Unanswered,
		percentage(stats.Unanswered, count))

	fmt.Fprintf(out.w, "Диалогов с ответом: %d\n",
		count-stats.Unanswered)

	fmt.Fprintf(out.w, "\nСреднее количество сообщений: %.2f\n",
		stats.AverageLength)

	fmt.Fprintf(out.w, "Медианное количество сообщений: %.2f\n",
		stats.MedianLength)

	fmt.Fprintln(out.w, "Средняя продолжительность:",
		formatDuration(int(stats.AverageDuration.Seconds())))

	fmt.Fprintln(out.w, "Медианная продолжительность:",
		formatDuration(int(stats.MedianDuration.Seconds())))

	out.printDialogue("Самый продолжительный диалог", stats.Longest)
	out.printDialogue("Самый активный диалог", stats.MostActive)
}

// Выводим информацию о конкретном диалоге
func (out textOutput) printDialogue(title string, dialogue Dialogue) {
	const layout = "02.01.2006 15:04:05"

	fmt.Fprintln(out.w, "\n"+title)

	fmt.Fprintln(out.w, "Начало:", dialogue.Start.Local().Format(layout))
	fmt.Fprintln(out.w, "Конец:", dialogue.End.Local().Format(layout))

	fmt.Fprintln(out.w, "Продолжительность:",
		formatDuration(int(dialogue.Duration().Seconds())))

	fmt.Fprintln(out.w, "Сообщений:", dialogue.Messages)
}

// Инициативность участника
func (out textOutput) printUserBehavior(user *UserBehavior, total int) {
	if user == nil {
		return
	}

	fmt.Fprintln(out.w, "\nИнициативность")

	fmt.Fprintf(out.w, "Начато диалогов: %d (%.2f%%)\n",
		user.Started,
		percentage(user.Started, total))

	fmt.Fprintf(out.w, "Завершено диалогов: %d (%.2f%%)\n",
		user.Finished,
		percentage(user.Finished, total))

	fmt.Fprintf(out.w, "Начато диалогов с ответом: %d\n",
		user.Started-user.Unanswered)

	fmt.Fprintf(out.w, "Начато диалогов без ответа: %d (%.2f%%)\n",
		user.Unanswered,
		percentage(user.Unanswered, user.Started))

	out.printResponseStats(user.Responses)
	out.printRunStats(user.Runs)
}

// Выводим статистику скорости ответа
func (out textOutput) printResponseStats(stats ResponseStats) {
	count := len(stats.Times)

	if count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСкорость ответа")
	fmt.Fprintf(out.w, "Количество ответов: %d\n", count)

	fmt.Fprintf(out.w, "Среднее время ответа: %s\n",
		formatDuration(int(math.Round(stats.Average))))

	fmt.Fprintf(out.w, "Медианное время ответа: %s\n",
		formatDuration(int(math.Round(stats.Median))))

	fmt.Fprintf(out.w, "Самый быстрый ответ: %s\n",
		formatDuration(stats.Fastest))

	fmt.Fprintf(out.w, "Самый медленный ответ: %s\n",
		formatDuration(stats.Slowest))

	labels := []string{
		"До 10 секунд",
		"10–29 секунд",
		"30–59 секунд",
		"1–4 минуты",
		"5–29 минут",
		"От 30 минут",
	}

	fmt.Fprintln(out.w, "\nРаспределение времени ответа")

	for i, label := range labels {
		value := stats.Buckets[i]

		fmt.Fprintf(out.w, "%-20s — %d (%.2f%%)\n",
			label, value, percentage(value, count))
	}
}

// Статистика серий сообщений
func (out textOutput) printRunStats(stats MessageRunStats) {
	count := len(stats.Lengths)

	if count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСерии сообщений")

	fmt.Fprintf(out.w, "Всего серий: %d\n", count)
	fmt.Fprintf(out.w, "Средняя длина серии: %.2f\n", stats.Average)
	fmt.Fprintf(out.w, "Медианная длина серии: %.2f\n", stats.Median)

	fmt.Fprintf(out.w, "Одиночных сообщений: %d (%.2f%%)\n",
		stats.Singles, percentage(stats.Singles, count))

	fmt.Fprintf(out.w, "Серий из 5 и более сообщений: %d (%.2f%%)\n",
		stats.FivePlus, percentage(stats.FivePlus, count))

	fmt.Fprintf(out.w, "Максимум сообщений подряд: %d\n",
		stats.Longest)

	fmt.Fprintf(out.w, "Начало самой длинной серии: %s\n",
		stats.LongestAt.Local().Format("02.01.2006 15:04:05"))
}

// Выводим статистику явных ответов
func (out textOutput) printReplyStats(stats ReplyStats, users map[string]*UserStats) {
	if stats.Sent == 0 && stats.Received == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nОтветы Telegram")

	fmt.Fprintf(out.w, "Отправлено ответов: %d\n", stats.Sent)
	fmt.Fprintf(out.w, "Получено от других участников: %d\n", stats.Received)

	fmt.Fprintf(out.w, "Ответов самому себе: %d (%.2f%%)\n",
		stats.Self,
		percentage(stats.Self, stats.Sent))

	fmt.Fprintf(out.w, "Исходное сообщение не найдено: %d\n",
		stats.Missing)

	if len(stats.Times.Times) > 0 {
		fmt.Fprintf(out.w, "Среднее время ответа: %s\n",
			formatDuration(int(math.Round(stats.Times.Average))))

		fmt.Fprintf(out.w, "Медианное время ответа: %s\n",
			formatDuration(int(math.Round(stats.Times.Median))))
	}

	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nКому чаще отвечает")

	for i, item := range topFrequency(stats.Recipients, out.Top) {
		name := item.Value

		if user := users[item.Value]; user != nil && user.Name != "" {
			name = user.Name
		}

		fmt.Fprintf(out.w, "%2d. %-24s — %d\n", i+1, name, item.Count)
	}
}

// Статистика редактирований, пересылок и ботов
func (out textOutput) printMetaStats(stats MessageMetaStats, total int) {
	if total == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nДополнительная статистика сообщений")

	fmt.Fprintf(out.w, "С отметкой редактирования: %d (%.2f%%)\n",
		stats.Edited, percentage(stats.Edited, total))

	fmt.Fprintf(out.w, "Пересланных сообщений: %d (%.2f%%)\n",
		stats.Forwarded, percentage(stats.Forwarded, total))

	fmt.Fprintf(out.w, "Уникальных источников пересылок: %d\n",
		len(stats.Sources))

	fmt.Fprintf(out.w, "Сообщений через ботов: %d (%.2f%%)\n",
		stats.ViaBot, percentage(stats.ViaBot, total))

	fmt.Fprintf(out.w, "Уникальных ботов: %d\n", len(stats.Bots))

	if len(stats.Sources) > 0 {
		fmt.Fprintf(out.w, "\nТоп-%d источников пересылок\n", out.Top)

		for i, item := range topFrequency(stats.Sources, out.Top) {
			fmt.Fprintf(out.w, "%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}

	if len(stats.Bots) > 0 {
		fmt.Fprintf(out.w, "\nТоп-%d ботов\n", out.Top)

		for i, item := range topFrequency(stats.Bots, out.Top) {
			fmt.Fprintf(out.w, "%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}
}

// Выводим рейтинг пар участников
func (out textOutput) printInteractions(items []Interaction, users map[string]*UserStats) {
	if len(items) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nВзаимодействия между участниками")

	name := func(id string) string {
		if user := users[id]; user != nil && user.Name != "" {
			return user.Name
		}

		return id
	}

	totalReplies, totalReactions := interactionTotals(items)

	fmt.Fprintf(out.w, "Уникальных пар: %d\n", len(items))
	fmt.Fprintf(out.w, "Всего взаимодействий: %d\n",
		totalReplies+totalReactions)

	fmt.Fprintf(out.w, "Взаимных ответов между участниками: %d\n",
		totalReplies)

	fmt.Fprintf(out.w, "Реакций между участниками: %d\n",
		totalReactions)

	fmt.Fprintf(out.w, "\nТоп-%d пар участников\n", out.Top)

	for i, item := range items[:min(out.Top, len(items))] {
		fmt.Fprintf(out.w, "\n%d. %s ↔ %s\n",
			i+1,
			name(item.Pair.First),
			name(item.Pair.Second))

		fmt.Fprintf(out.w, "   Всего взаимодействий: %d\n", item.Total())
		fmt.Fprintf(out.w, "   Ответов: %d\n", item.Replies)
		fmt.Fprintf(out.w, "   Реакций: %d\n", item.Reactions)
	}
}

// Выводим номинации участников
func (out textOutput) printAwards(awards []Award, users map[string]*UserStats) {
	if len(awards) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nНоминации")

	for _, award := range awards {
		fmt.Fprintf(out.w, "\n%s\n", award.Title)

		value := formatAwardValue(award)

		for _, id := range award.Winners {
			name := awardUserName(id, users)

			fmt.Fprintf(out.w, "   %s — %s\n", name, value)
		}
	}
}

// Получаем имя участника по ID
func awardUserName(id string, users map[string]*UserStats) string {
	if user := users[id]; user != nil && user.Name != "" {
		return user.Name
	}

	return id
}

// Парная номинация
func (out textOutput) printPairAward(pairs []Interaction, users map[string]*UserStats) {
	if len(pairs) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\n🤝 Неразлучные")

	for _, item := range pairs {
		first := awardUserName(item.Pair.First, users)
		second := awardUserName(item.Pair.Second, users)

		fmt.Fprintf(out.w, "   %s и %s — %d %s\n",
			first,
			second,
			item.Total(),
			plural(item.Total(),
				"взаимодействие",
				"взаимодействия",
				"взаимодействий"))
	}
}

// Итоговый рейтинг участников
func (out textOutput) printAwardRanking(
	awards []Award,
	pairs []Interaction,
	users map[string]*UserStats,
) {
	count := len(awards)

	if len(pairs) > 0 {
		count++
	}

	if out.User != "" {
		fmt.Fprintln(out.w, "\nВыиграно номинаций:", count)
		return
	}

	ranking := awardRanking(awards, pairs)
	if len(ranking) == 0 {
		return
	}

	fmt.Fprintf(out.w, "\nВсего номинаций: %d\n", count)
	fmt.Fprintln(out.w, "\n🏆 Рейтинг по количеству наград")

	medals := []string{"🥇", "🥈", "🥉"}

	place := 0

	for i, item := range ranking[:min(out.Top, len(ranking))] {
		if i == 0 || item.Count != ranking[i-1].Count {
			place = i + 1
		}

		label := fmt.Sprintf("%d.", place)

		if place <= len(medals) {
			label = medals[place-1]
		}

		name := awardUserName(item.Value, users)

		fmt.Fprintf(out.w, "%s %s — %d %s\n",
			label,
			name,
			item.Count,
			plural(item.Count, "награда", "награды", "наград"))
	}
}
