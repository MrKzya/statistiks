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

	if activity.Messages > 0 {
		fmt.Println("Первое сообщение:",
			activity.FirstMessage.Format("02.01.2006 15:04:05"))
		fmt.Println("Последнее сообщение:",
			activity.LastMessage.Format("02.01.2006 15:04:05"))
	}
}

// функция вывода статистики
func printStats(stats Stats, activity Activity) {
	fmt.Println("\nСтатистика переписки")
	fmt.Println("Количество отправителей:", len(stats.Users))

	printCounters(stats.Counters)

	// Статистика каждого чатерса по убыванию активности
	for _, user := range sortedUsers(stats) {
		fmt.Println("\nУчастник:", user.Name)

		// Доля сообщений участника
		percent := percentage(user.Messages, stats.Messages)
		fmt.Printf("Активность: %.2f%%\n", percent)

		printCounters(user.Counters)

		// Персональный стрик участника
		streak := longestStreak(activity.UserDaily[user.ID])
		printStreak("Личный стрик", streak)
	}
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
func printActivity(activity Activity) {
	fmt.Println("\nАктивность переписки")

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
	printStreak("Общий стрик", longestStreak(activity.Daily))
	printStreak("Совместный стрик", sharedStreak(activity, 2))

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
