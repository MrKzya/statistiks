package main

import (
	"fmt"
	"math"
	"time"
)

// функция вывода информации о чате
func printChatInfo(chat Chat, activity Activity) {
	fmt.Println("Название:", chat.Name)
	fmt.Println("Тип:", chat.Type)
	fmt.Println("ID:", chat.ID)
	fmt.Println("Количество записей:", len(chat.Messages))

	printMessageDates(activity)
}

func printMessageDates(activity Activity) {
	if activity.Messages > 0 {
		fmt.Println("Первое сообщение:",
			activity.FirstMessage.Format("02.01.2006 15:04:05"))
		fmt.Println("Последнее сообщение:",
			activity.LastMessage.Format("02.01.2006 15:04:05"))
	}
}

// функция вывода статистики
func (c Config) printStats(stats Stats, activity Activity, behavior BehaviorStats) {
	fmt.Println("\nСтатистика переписки")
	fmt.Println("Количество отправителей:", len(stats.Users))

	printCounters(stats.Counters)
	c.printMetaStats(stats.Meta, stats.Messages)
	c.printTextStats(stats.Text)
	c.printReactionStats(stats.Reactions, stats.Messages)

	identified := countSentReactions(stats)

	fmt.Printf("\nРеакций с известным автором: %d из %d (%.2f%%)\n",
		identified,
		stats.Reactions.Count,
		percentage(identified, stats.Reactions.Count),
	)

	// Статистика каждого чатерса по убыванию активности
	for _, user := range sortedUsers(stats) {
		fmt.Println("\nУчастник:", user.Name)
		c.printParticipant(user, stats, activity, behavior)
	}
}

func (c Config) printParticipant(user *UserStats, stats Stats, activity Activity, behavior BehaviorStats) {
	// Доля сообщений участника
	percent := percentage(user.Messages, stats.Messages)
	fmt.Printf("Активность: %.2f%%\n", percent)

	printCounters(user.Counters)
	c.printMetaStats(user.Meta, user.Messages)
	c.printTextStats(user.Text)
	c.printParticipantBehavior(user.ID, behavior, stats.Users)
	c.printReactionStats(user.Reactions, user.Messages)
	c.printSentReactions(stats.SentReactions[user.ID], stats.Users)
	printSignature(
		"Фирменные слова",
		signatureWords(user.Text, stats.Text, c.Top),
	)

	printSignature(
		"Фирменные фразы",
		signaturePhrases(user.Text, stats.Text, c.Top),
	)
	if c.User == "" {
		printStreak("Личный стрик", longestStreak(activity.UserDaily[user.ID]))
	}
}

func (c Config) printParticipantBehavior(id string, behavior BehaviorStats, users map[string]*UserStats) {
	user := behavior.Users[id]
	if user == nil {
		if c.User != "" {
			fmt.Println("Нет данных о поведении")
		}
		return
	}
	printUserBehavior(user, len(behavior.Dialogues))
	c.printReplyStats(user.Replies, users)
}

// счетчики сообщений и вложений
func printCounters(c Counters) {
	fmt.Println("Сообщений:", c.Messages)
	fmt.Println("Фотографий:", c.Photos)
	fmt.Println("Стикеров:", c.Stickers)
	fmt.Println("Видео:", c.Videos)
	fmt.Println("Кружочков:", c.Circles)
	fmt.Println("Голосовых:", c.Voice)
	fmt.Println("Аудиозаписей:", c.Audio)
	fmt.Println("GIF:", c.Animations)
	fmt.Println("Документов:", c.Documents)
	fmt.Println("Прочих вложений:", c.Other)

	// Продолжительность голосовых и кружочков
	fmt.Println("Длительность голосовых:", formatDuration(c.VoiceSeconds))
	fmt.Println("Длительность кружочков:", formatDuration(c.CircleSeconds))
	// Переводим байты в мебибайты
	fmt.Printf("Размер вложений: %.2f МиБ\n", float64(c.Bytes)/(1024*1024))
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
func (c Config) printActivity(activity Activity) {
	if c.User == "" {
		fmt.Println("\nАктивность переписки")
	} else {
		fmt.Println("\nАктивность участника")
		if c.Activity {
			fmt.Println("Сообщений с корректной датой:", activity.Messages)
		}
		printMessageDates(activity)
	}

	if len(activity.Daily) == 0 {
		fmt.Println("Нет сообщений с корректной датой")
		return
	}

	// Границы переписки
	fmt.Println("Активных дней:", len(activity.Daily))

	// Количество сообщений по часам
	fmt.Println("\nАктивность по часам")

	for hour, count := range activity.Hourly {
		fmt.Printf("%02d:00 — %d\n", hour, count)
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

	fmt.Println("\nАктивность по дням недели")

	// дни недели начиная с понедельника
	for i := 1; i <= 7; i++ {
		day := i % 7
		fmt.Printf("%s — %d\n", days[day], activity.Weekday[day])
	}

	// Продолжительность переписки
	totalDays := calendarDays(activity.FirstMessage, activity.LastMessage)
	activeDays := len(activity.Daily)

	fmt.Println("\nОбщая активность")
	fmt.Println("Календарных дней:", totalDays)
	fmt.Println("Дней молчания:", totalDays-activeDays)

	avgDaily := int(math.Round(averageMessages(activity.Messages, totalDays)))
	avgActive := int(math.Round(averageMessages(activity.Messages, activeDays)))

	fmt.Printf("В среднем за день: %d %s\n",
		avgDaily, messageWord(avgDaily))

	fmt.Printf("В среднем за активный день: %d %s\n",
		avgActive, messageWord(avgActive))

	// Рекорды активности
	hour := maxIndex(activity.Hourly[:])
	weekday := maxIndex(activity.Weekday[:])
	monthly := monthlyActivity(activity.Daily)
	yearly := yearlyActivity(activity.Daily)
	day, count := busiestPeriod(activity.Daily)

	fmt.Println("\nРекорды активности")

	fmt.Printf("Самый активный час: %02d:00 — %d %s\n",
		hour, activity.Hourly[hour],
		messageWord(activity.Hourly[hour]))

	fmt.Printf("Самый активный день недели: %s — %d %s\n",
		days[weekday], activity.Weekday[weekday],
		messageWord(activity.Weekday[weekday]))

	fmt.Printf("Самая активная дата: %s — %d %s\n",
		formatDate(day), count, messageWord(count))

	// Самый активный месяц
	bestMonth, monthCount := busiestPeriod(monthly)

	if bestMonth != "" {
		fmt.Printf("Самый активный месяц: %s.%s — %d %s\n",
			bestMonth[5:], bestMonth[:4], monthCount, messageWord(monthCount))
	}

	// Самый активный год
	bestYear, yearCount := busiestPeriod(yearly)

	if bestYear != "" {
		fmt.Printf("Самый активный год: %s — %d %s\n",
			bestYear, yearCount, messageWord(yearCount))
	}

	// Стрики общения
	fmt.Println("\nНепрерывное общение")
	if c.User == "" {
		printStreak("Общий стрик", longestStreak(activity.Daily))
		printStreak("Совместный стрик", sharedStreak(activity, 2))
	} else {
		printStreak("Личный стрик", longestStreak(activity.Daily))
	}

	// Самая продолжительная пауза
	gap := longestGap(activity.Timestamps)

	if gap.Duration > 0 {
		fmt.Println("\nСамая долгая пауза")
		fmt.Println("Продолжительность:", formatGap(gap.Duration))
		fmt.Println("Начало:", gap.Start.Format("02.01.2006 15:04:05"))
		fmt.Println("Конец:", gap.End.Format("02.01.2006 15:04:05"))
	}

	// Рекорды активности за различные интервалы
	fmt.Println("\nПиковая активность")

	printPeak("За минуту", peakActivity(activity.Timestamps, time.Minute))
	printPeak("За 5 минут", peakActivity(activity.Timestamps, 5*time.Minute))
	printPeak("За 15 минут", peakActivity(activity.Timestamps, 15*time.Minute))
	printPeak("За час", peakActivity(activity.Timestamps, time.Hour))
	printPeak("За сутки", peakActivity(activity.Timestamps, 24*time.Hour))

	// Активность по месяцам
	fmt.Println("\nАктивность по месяцам")
	for _, month := range sortedPeriods(monthly) {
		fmt.Printf("%s.%s — %d\n",
			month[5:], month[:4], monthly[month])
	}

	// Активность по годам
	fmt.Println("\nАктивность по годам")
	for _, year := range sortedPeriods(yearly) {
		fmt.Printf("%s — %d\n", year, yearly[year])
	}
}

// Выводим продолжительность и границы стрика
func printStreak(name string, streak Streak) {
	if streak.Days == 0 {
		fmt.Printf("%s: нет\n", name)
		return
	}

	fmt.Printf("%s: %d %s (%s — %s)\n",
		name,
		streak.Days,
		dayWord(streak.Days),
		streak.Start.Format("02.01.2006"),
		streak.End.Format("02.01.2006"),
	)
}

// Форматируем продолжительные интервалы времени
func formatGap(duration time.Duration) string {
	seconds := int(duration.Seconds())

	days := seconds / 86400
	remaining := seconds % 86400

	if days > 0 {
		return fmt.Sprintf("%d %s %s", days, dayWord(days),
			formatDuration(remaining))
	}

	return formatDuration(remaining)
}

// Выводим рекорд активности за интервал
func printPeak(name string, peak Peak) {
	if peak.Count == 0 {
		return
	}

	fmt.Printf("%s: %d %s\n", name, peak.Count,
		messageWord(peak.Count))

	fmt.Printf("  %s — %s\n",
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
func (c Config) printTextStats(stats TextStats) {
	fmt.Println("\nТекстовая статистика")

	if stats.Messages == 0 {
		fmt.Println("Нет текстовых сообщений")
		return
	}

	fmt.Println("Текстовых сообщений:", stats.Messages)
	fmt.Println("Слов:", stats.Words)
	fmt.Println("Символов:", stats.Characters)
	fmt.Println("Символов без пробелов:", stats.CharactersNoSpace)
	fmt.Println("Однословных сообщений:", stats.SingleWord)

	avgWords := float64(stats.Words) / float64(stats.Messages)
	avgChars := float64(stats.Characters) / float64(stats.Messages)

	fmt.Printf("Среднее количество слов: %.2f\n", avgWords)
	fmt.Printf("Средняя длина сообщения: %.2f\n", avgChars)
	fmt.Printf("Медианная длина сообщения: %.2f\n",
		median(stats.Lengths))

	fmt.Println("Длина самого длинного сообщения:",
		stats.LongestMessage)

	date, err := parseDate(stats.LongestDate)
	if err == nil {
		fmt.Println("Дата отправки:",
			date.Format("02.01.2006 15:04:05"))
	}

	// Лексическая статистика
	unique := len(stats.WordFrequency)
	singles := countSingles(stats.WordFrequency)

	fmt.Println("\nЛексическая статистика")
	fmt.Println("Уникальных словоформ:", unique)
	fmt.Println("Встретились один раз:", singles)

	fmt.Printf("Лексическое разнообразие: %.2f%%\n",
		percentage(unique, stats.Words))

	filtered := filterWords(stats.WordFrequency)

	printFrequency(fmt.Sprintf("Топ-%d слов без стоп-слов", c.Top),
		topFrequency(filtered, c.Top))

	printFrequency(fmt.Sprintf("Топ-%d любимых фраз", c.Top),
		topPhrases(stats.PhraseFrequency, c.Top))

	c.printEmojiStats(stats)
	printStyleStats(stats.Style, stats.Messages)
	c.printLinkStats(stats.Links, stats.Messages)
}

// Вывод частотного рейтинга
func printFrequency(title string, items []Frequency) {
	if len(items) == 0 {
		return
	}

	fmt.Println("\n" + title)

	for i, item := range items {
		fmt.Printf("%2d. %-20s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func printSignature(title string, items []SignaturePhrase) {
	if len(items) == 0 {
		return
	}

	fmt.Println("\n" + title)

	for i, item := range items {
		fmt.Printf(
			"%2d. %-25s — %d из %d (%.2f%%)\n",
			i+1,
			item.Value,
			item.Count,
			item.Total,
			item.Share,
		)
	}
}

func (c Config) printEmojiStats(stats TextStats) {
	if stats.EmojiCount == 0 {
		return
	}

	fmt.Println("\nСтатистика эмодзи")

	fmt.Printf("Всего эмодзи: %d\n", stats.EmojiCount)
	fmt.Printf("Уникальных эмодзи: %d\n", len(stats.EmojiFrequency))
	fmt.Printf("Сообщений с эмодзи: %d\n", stats.EmojiMessages)

	fmt.Printf("Доля текстовых сообщений с эмодзи: %.2f%%\n",
		percentage(stats.EmojiMessages, stats.Messages))

	fmt.Println(fmt.Sprintf("\nТоп-%d эмодзи", c.Top))

	for i, item := range topFrequency(stats.EmojiFrequency, c.Top) {
		fmt.Printf("%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (c Config) printReactionStats(stats ReactionStats, messages int) {
	if stats.Count == 0 {
		return
	}

	fmt.Println("\nСтатистика реакций")

	fmt.Printf("Получено реакций: %d\n", stats.Count)
	fmt.Printf("Уникальных реакций: %d\n", len(stats.Frequency))
	fmt.Printf("Сообщений с реакциями: %d\n", stats.Messages)

	fmt.Printf("Доля сообщений с реакциями: %.2f%%\n",
		percentage(stats.Messages, messages))

	fmt.Printf("Максимум реакций на сообщение: %d\n", stats.Max)

	fmt.Println(fmt.Sprintf("\nТоп-%d реакций", c.Top))

	for i, item := range topFrequency(stats.Frequency, c.Top) {
		fmt.Printf("%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}
}

func (c Config) printSentReactions(
	stats *SentReactionStats,
	users map[string]*UserStats,
) {
	if stats == nil || stats.Count == 0 {
		return
	}

	fmt.Println("\nПоставленные реакции (по данным recent)")

	fmt.Printf("Всего поставлено: %d\n", stats.Count)
	fmt.Printf("Уникальных реакций: %d\n", len(stats.Frequency))

	fmt.Println("\nЛюбимые реакции")

	for i, item := range topFrequency(stats.Frequency, c.Top) {
		fmt.Printf("%2d. %s — %d\n",
			i+1, item.Value, item.Count)
	}

	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Println("\nКому чаще всего ставит реакции")

	for i, item := range topFrequency(stats.Recipients, c.Top) {
		name := item.Value

		if recipient := users[item.Value]; recipient != nil {
			if recipient.Name != "" {
				name = recipient.Name
			}
		}

		fmt.Printf("%2d. %-20s — %d\n",
			i+1, name, item.Count)
	}
}

// Выводим статистику стиля общения
func printStyleStats(stats StyleStats, messages int) {
	if messages == 0 {
		return
	}

	fmt.Println("\nСтиль общения")

	fmt.Printf("Сообщений со смехом: %d (%.2f%%)\n",
		stats.LaughMessages,
		percentage(stats.LaughMessages, messages))

	fmt.Printf("Сообщений капсом: %d (%.2f%%)\n",
		stats.CapsMessages,
		percentage(stats.CapsMessages, messages))

	fmt.Printf("Сообщений с вопросами: %d (%.2f%%)\n",
		stats.QuestionMessages,
		percentage(stats.QuestionMessages, messages))

	fmt.Printf("Сообщений с восклицаниями: %d (%.2f%%)\n",
		stats.ExclamationMessages,
		percentage(stats.ExclamationMessages, messages))

	fmt.Println()

	fmt.Printf("Вопросительных знаков: %d\n", stats.QuestionMarks)
	fmt.Printf("Восклицательных знаков: %d\n", stats.ExclamationMarks)
	fmt.Printf("Многоточий: %d\n", stats.Ellipses)
}

// Выводим статистику ссылок
func (c Config) printLinkStats(stats LinkStats, messages int) {
	if stats.Count == 0 {
		return
	}

	fmt.Println("\nСтатистика ссылок")
	fmt.Println("Всего ссылок:", stats.Count)
	fmt.Println("Уникальных ссылок:", len(stats.URLs))
	fmt.Println("Уникальных доменов:", len(stats.Domains))
	fmt.Println("Сообщений со ссылками:", stats.Messages)

	fmt.Printf(
		"Доля текстовых сообщений со ссылками: %.2f%%\n",
		percentage(stats.Messages, messages),
	)

	printFrequency(
		fmt.Sprintf("Топ-%d доменов", c.Top),
		topFrequency(stats.Domains, c.Top),
	)
}

// Выводим статистику диалогов
func printBehavior(stats BehaviorStats) {
	fmt.Println("\nПоведенческая статистика")

	count := len(stats.Dialogues)

	if count == 0 {
		fmt.Println("Нет данных")
		return
	}

	fmt.Printf("Всего диалогов: %d\n", count)

	fmt.Printf("Порог разделения диалогов: %s\n",
		formatDuration(int(dialogueGap.Seconds())))

	fmt.Printf("Диалогов без ответа: %d (%.2f%%)\n",
		stats.Unanswered,
		percentage(stats.Unanswered, count))

	fmt.Printf("Диалогов с ответом: %d\n",
		count-stats.Unanswered)

	fmt.Printf("\nСреднее количество сообщений: %.2f\n",
		stats.AverageLength)

	fmt.Printf("Медианное количество сообщений: %.2f\n",
		stats.MedianLength)

	fmt.Println("Средняя продолжительность:",
		formatDuration(int(stats.AverageDuration.Seconds())))

	fmt.Println("Медианная продолжительность:",
		formatDuration(int(stats.MedianDuration.Seconds())))

	printDialogue("Самый продолжительный диалог", stats.Longest)
	printDialogue("Самый активный диалог", stats.MostActive)
}

// Выводим информацию о конкретном диалоге
func printDialogue(title string, dialogue Dialogue) {
	const layout = "02.01.2006 15:04:05"

	fmt.Println("\n" + title)

	fmt.Println("Начало:", dialogue.Start.Local().Format(layout))
	fmt.Println("Конец:", dialogue.End.Local().Format(layout))

	fmt.Println("Продолжительность:",
		formatDuration(int(dialogue.Duration().Seconds())))

	fmt.Println("Сообщений:", dialogue.Messages)
}

// Инициативность участника
func printUserBehavior(user *UserBehavior, total int) {
	if user == nil {
		return
	}

	fmt.Println("\nИнициативность")

	fmt.Printf("Начато диалогов: %d (%.2f%%)\n",
		user.Started,
		percentage(user.Started, total))

	fmt.Printf("Завершено диалогов: %d (%.2f%%)\n",
		user.Finished,
		percentage(user.Finished, total))

	fmt.Printf("Начато диалогов с ответом: %d\n",
		user.Started-user.Unanswered)

	fmt.Printf("Начато диалогов без ответа: %d (%.2f%%)\n",
		user.Unanswered,
		percentage(user.Unanswered, user.Started))

	printResponseStats(user.Responses)
	printRunStats(user.Runs)
}

// Выводим статистику скорости ответа
func printResponseStats(stats ResponseStats) {
	count := len(stats.Times)

	if count == 0 {
		return
	}

	fmt.Println("\nСкорость ответа")
	fmt.Printf("Количество ответов: %d\n", count)

	fmt.Printf("Среднее время ответа: %s\n",
		formatDuration(int(math.Round(stats.Average))))

	fmt.Printf("Медианное время ответа: %s\n",
		formatDuration(int(math.Round(stats.Median))))

	fmt.Printf("Самый быстрый ответ: %s\n",
		formatDuration(stats.Fastest))

	fmt.Printf("Самый медленный ответ: %s\n",
		formatDuration(stats.Slowest))

	labels := []string{
		"До 10 секунд",
		"10–29 секунд",
		"30–59 секунд",
		"1–4 минуты",
		"5–29 минут",
		"От 30 минут",
	}

	fmt.Println("\nРаспределение времени ответа")

	for i, label := range labels {
		value := stats.Buckets[i]

		fmt.Printf("%-20s — %d (%.2f%%)\n",
			label, value, percentage(value, count))
	}
}

// Статистика серий сообщений
func printRunStats(stats MessageRunStats) {
	count := len(stats.Lengths)

	if count == 0 {
		return
	}

	fmt.Println("\nСерии сообщений")

	fmt.Printf("Всего серий: %d\n", count)
	fmt.Printf("Средняя длина серии: %.2f\n", stats.Average)
	fmt.Printf("Медианная длина серии: %.2f\n", stats.Median)

	fmt.Printf("Одиночных сообщений: %d (%.2f%%)\n",
		stats.Singles, percentage(stats.Singles, count))

	fmt.Printf("Серий из 5 и более сообщений: %d (%.2f%%)\n",
		stats.FivePlus, percentage(stats.FivePlus, count))

	fmt.Printf("Максимум сообщений подряд: %d\n",
		stats.Longest)

	fmt.Printf("Начало самой длинной серии: %s\n",
		stats.LongestAt.Local().Format("02.01.2006 15:04:05"))
}

// Выводим статистику явных ответов
func (c Config) printReplyStats(stats ReplyStats, users map[string]*UserStats) {
	if stats.Sent == 0 && stats.Received == 0 {
		return
	}

	fmt.Println("\nОтветы Telegram")

	fmt.Printf("Отправлено ответов: %d\n", stats.Sent)
	fmt.Printf("Получено от других участников: %d\n", stats.Received)

	fmt.Printf("Ответов самому себе: %d (%.2f%%)\n",
		stats.Self,
		percentage(stats.Self, stats.Sent))

	fmt.Printf("Исходное сообщение не найдено: %d\n",
		stats.Missing)

	if len(stats.Times.Times) > 0 {
		fmt.Printf("Среднее время ответа: %s\n",
			formatDuration(int(math.Round(stats.Times.Average))))

		fmt.Printf("Медианное время ответа: %s\n",
			formatDuration(int(math.Round(stats.Times.Median))))
	}

	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Println("\nКому чаще отвечает")

	for i, item := range topFrequency(stats.Recipients, c.Top) {
		name := item.Value

		if user := users[item.Value]; user != nil && user.Name != "" {
			name = user.Name
		}

		fmt.Printf("%2d. %-24s — %d\n", i+1, name, item.Count)
	}
}

// Статистика редактирований, пересылок и ботов
func (c Config) printMetaStats(stats MessageMetaStats, total int) {
	if total == 0 {
		return
	}

	fmt.Println("\nДополнительная статистика сообщений")

	fmt.Printf("С отметкой редактирования: %d (%.2f%%)\n",
		stats.Edited, percentage(stats.Edited, total))

	fmt.Printf("Пересланных сообщений: %d (%.2f%%)\n",
		stats.Forwarded, percentage(stats.Forwarded, total))

	fmt.Printf("Уникальных источников пересылок: %d\n",
		len(stats.Sources))

	fmt.Printf("Сообщений через ботов: %d (%.2f%%)\n",
		stats.ViaBot, percentage(stats.ViaBot, total))

	fmt.Printf("Уникальных ботов: %d\n", len(stats.Bots))

	if len(stats.Sources) > 0 {
		fmt.Println(fmt.Sprintf("\nТоп-%d источников пересылок", c.Top))

		for i, item := range topFrequency(stats.Sources, c.Top) {
			fmt.Printf("%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}

	if len(stats.Bots) > 0 {
		fmt.Println(fmt.Sprintf("\nТоп-%d ботов", c.Top))

		for i, item := range topFrequency(stats.Bots, c.Top) {
			fmt.Printf("%2d. %-30s — %d\n",
				i+1, item.Value, item.Count)
		}
	}
}

// Выводим рейтинг пар участников
func (c Config) printInteractions(items []Interaction, users map[string]*UserStats) {
	if len(items) == 0 {
		return
	}

	fmt.Println("\nВзаимодействия между участниками")

	name := func(id string) string {
		if user := users[id]; user != nil && user.Name != "" {
			return user.Name
		}

		return id
	}

	totalReplies := 0
	totalReactions := 0

	for _, item := range items {
		totalReplies += item.Replies
		totalReactions += item.Reactions
	}

	fmt.Printf("Уникальных пар: %d\n", len(items))
	fmt.Printf("Всего взаимодействий: %d\n",
		totalReplies+totalReactions)

	fmt.Printf("Взаимных ответов между участниками: %d\n",
		totalReplies)

	fmt.Printf("Реакций между участниками: %d\n",
		totalReactions)

	fmt.Println(fmt.Sprintf("\nТоп-%d пар участников", c.Top))

	for i, item := range items[:min(c.Top, len(items))] {
		fmt.Printf("\n%d. %s ↔ %s\n",
			i+1,
			name(item.Pair.First),
			name(item.Pair.Second))

		fmt.Printf("   Всего взаимодействий: %d\n", item.Total())
		fmt.Printf("   Ответов: %d\n", item.Replies)
		fmt.Printf("   Реакций: %d\n", item.Reactions)
	}
}

// Выводим номинации участников
func printAwards(awards []Award, users map[string]*UserStats) {
	if len(awards) == 0 {
		return
	}

	fmt.Println("\nНоминации")

	for _, award := range awards {
		fmt.Printf("\n%s\n", award.Title)

		value := formatAwardValue(award)

		for _, id := range award.Winners {
			name := awardUserName(id, users)

			fmt.Printf("   %s — %s\n", name, value)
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
func printPairAward(pairs []Interaction, users map[string]*UserStats) {
	if len(pairs) == 0 {
		return
	}

	fmt.Println("\n🤝 Неразлучные")

	for _, item := range pairs {
		first := awardUserName(item.Pair.First, users)
		second := awardUserName(item.Pair.Second, users)

		fmt.Printf("   %s и %s — %d %s\n",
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
func (c Config) printAwardRanking(
	awards []Award,
	pairs []Interaction,
	users map[string]*UserStats,
) {
	count := len(awards)

	if len(pairs) > 0 {
		count++
	}

	if c.User != "" {
		fmt.Println("\nВыиграно номинаций:", count)
		return
	}

	ranking := awardRanking(awards, pairs)
	if len(ranking) == 0 {
		return
	}

	fmt.Printf("\nВсего номинаций: %d\n", count)
	fmt.Println("\n🏆 Рейтинг по количеству наград")

	medals := []string{"🥇", "🥈", "🥉"}

	place := 0

	for i, item := range ranking[:min(c.Top, len(ranking))] {
		if i == 0 || item.Count != ranking[i-1].Count {
			place = i + 1
		}

		label := fmt.Sprintf("%d.", place)

		if place <= len(medals) {
			label = medals[place-1]
		}

		name := awardUserName(item.Value, users)

		fmt.Printf("%s %s — %d %s\n",
			label,
			name,
			item.Count,
			plural(item.Count, "награда", "награды", "наград"))
	}
}
