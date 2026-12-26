package text

import (
	"fmt"
	"math"
	"time"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

// временная статистика
func (out textOutput) printActivity(activity analytics.Activity) {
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
	totalDays := analytics.CalendarDays(activity.FirstMessage, activity.LastMessage)
	activeDays := len(activity.Daily)

	fmt.Fprintln(out.w, "\nОбщая активность")
	fmt.Fprintln(out.w, "Календарных дней:", totalDays)
	fmt.Fprintln(out.w, "Дней молчания:", totalDays-activeDays)

	avgDaily := int(math.Round(analytics.AverageMessages(activity.Messages, totalDays)))
	avgActive := int(math.Round(analytics.AverageMessages(activity.Messages, activeDays)))

	fmt.Fprintf(out.w, "В среднем за день: %d %s\n",
		avgDaily, report.MessageWord(avgDaily))

	fmt.Fprintf(out.w, "В среднем за активный день: %d %s\n",
		avgActive, report.MessageWord(avgActive))

	// Рекорды активности
	hour := analytics.MaxIndex(activity.Hourly[:])
	weekday := analytics.MaxIndex(activity.Weekday[:])
	monthly := analytics.MonthlyActivity(activity.Daily)
	yearly := analytics.YearlyActivity(activity.Daily)
	day, count := analytics.BusiestPeriod(activity.Daily)

	fmt.Fprintln(out.w, "\nРекорды активности")

	fmt.Fprintf(out.w, "Самый активный час: %02d:00 — %d %s\n",
		hour, activity.Hourly[hour],
		report.MessageWord(activity.Hourly[hour]))

	fmt.Fprintf(out.w, "Самый активный день недели: %s — %d %s\n",
		days[weekday], activity.Weekday[weekday],
		report.MessageWord(activity.Weekday[weekday]))

	fmt.Fprintf(out.w, "Самая активная дата: %s — %d %s\n",
		report.FormatDate(day), count, report.MessageWord(count))

	// Самый активный месяц
	bestMonth, monthCount := analytics.BusiestPeriod(monthly)

	if bestMonth != "" {
		fmt.Fprintf(out.w, "Самый активный месяц: %s.%s — %d %s\n",
			bestMonth[5:], bestMonth[:4], monthCount, report.MessageWord(monthCount))
	}

	// Самый активный год
	bestYear, yearCount := analytics.BusiestPeriod(yearly)

	if bestYear != "" {
		fmt.Fprintf(out.w, "Самый активный год: %s — %d %s\n",
			bestYear, yearCount, report.MessageWord(yearCount))
	}

	// Стрики общения
	fmt.Fprintln(out.w, "\nНепрерывное общение")
	if out.User == "" {
		out.printStreak("Общий стрик", analytics.LongestStreak(activity.Daily))
		out.printStreak("Совместный стрик", analytics.SharedStreak(activity, 2))
	} else {
		out.printStreak("Личный стрик", analytics.LongestStreak(activity.Daily))
	}

	// Самая продолжительная пауза
	gap := analytics.LongestGap(activity.Timestamps)

	if gap.Duration > 0 {
		fmt.Fprintln(out.w, "\nСамая долгая пауза")
		fmt.Fprintln(out.w, "Продолжительность:", report.FormatGap(gap.Duration))
		fmt.Fprintln(out.w, "Начало:", gap.Start.Format("02.01.2006 15:04:05"))
		fmt.Fprintln(out.w, "Конец:", gap.End.Format("02.01.2006 15:04:05"))
	}

	// Рекорды активности за различные интервалы
	fmt.Fprintln(out.w, "\nПиковая активность")

	out.printPeak("За минуту", analytics.PeakActivity(activity.Timestamps, time.Minute))
	out.printPeak("За 5 минут", analytics.PeakActivity(activity.Timestamps, 5*time.Minute))
	out.printPeak("За 15 минут", analytics.PeakActivity(activity.Timestamps, 15*time.Minute))
	out.printPeak("За час", analytics.PeakActivity(activity.Timestamps, time.Hour))
	out.printPeak("За сутки", analytics.PeakActivity(activity.Timestamps, 24*time.Hour))

	// Активность по месяцам
	fmt.Fprintln(out.w, "\nАктивность по месяцам")
	for _, month := range analytics.SortedPeriods(monthly) {
		fmt.Fprintf(out.w, "%s.%s — %d\n",
			month[5:], month[:4], monthly[month])
	}

	// Активность по годам
	fmt.Fprintln(out.w, "\nАктивность по годам")
	for _, year := range analytics.SortedPeriods(yearly) {
		fmt.Fprintf(out.w, "%s — %d\n", year, yearly[year])
	}
}

// Выводим продолжительность и границы стрика
func (out textOutput) printStreak(name string, streak analytics.Streak) {
	if streak.Days == 0 {
		fmt.Fprintf(out.w, "%s: нет\n", name)
		return
	}

	fmt.Fprintf(out.w, "%s: %d %s (%s — %s)\n",
		name,
		streak.Days,
		report.DayWord(streak.Days),
		streak.Start.Format("02.01.2006"),
		streak.End.Format("02.01.2006"),
	)
}

// Выводим рекорд активности за интервал
func (out textOutput) printPeak(name string, peak analytics.Peak) {
	if peak.Count == 0 {
		return
	}

	fmt.Fprintf(out.w, "%s: %d %s\n", name, peak.Count,
		report.MessageWord(peak.Count))

	fmt.Fprintf(out.w, "  %s — %s\n",
		peak.Start.Format("02.01.2006 15:04:05"),
		peak.End.Format("02.01.2006 15:04:05"),
	)
}
