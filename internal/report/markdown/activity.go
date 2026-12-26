package markdown

import (
	"fmt"
	"math"
	"time"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

func mdStreak(s analytics.Streak) string {
	if s.Days == 0 {
		return "нет"
	}
	dates := s.Start.Format("02.01.2006") + " — " + s.End.Format("02.01.2006")
	return number(s.Days) + " " + report.DayWord(s.Days) + " (" + dates + ")"
}

func periodLabel(key string) string {
	if len(key) == 7 {
		return key[5:] + "." + key[:4]
	}
	return key
}

func (m *markdown) periods(title, label string, periods map[string]int) {
	labels := analytics.SortedPeriods(periods)
	values := make([]int, len(labels))
	for i, key := range labels {
		values[i] = periods[key]
		labels[i] = periodLabel(key)
	}
	m.chart(title, label, labels, values, 0)
}

func (m *markdown) activitySection(a analytics.Activity, personal bool) {
	if a.Messages == 0 {
		m.line("Нет сообщений с корректной датой.")
		return
	}
	days := analytics.CalendarDays(a.FirstMessage, a.LastMessage)
	active := len(a.Daily)
	m.metrics()
	m.row("Первое сообщение", timestamp(a.FirstMessage))
	m.row("Последнее сообщение", timestamp(a.LastMessage))
	m.row("Сообщений с корректной датой", a.Messages)
	m.row("Активных дней", active)
	m.row("Календарных дней", days)
	m.row("Дней молчания", days-active)
	m.row("В среднем за день", int(math.Round(analytics.AverageMessages(a.Messages, days))))
	m.row("В среднем за активный день", int(math.Round(analytics.AverageMessages(a.Messages, active))))
	if personal {
		m.row("Личный стрик", mdStreak(analytics.LongestStreak(a.Daily)))
	} else {
		m.row("Общий стрик", mdStreak(analytics.LongestStreak(a.Daily)))
		m.row("Совместный стрик", mdStreak(analytics.SharedStreak(a, 2)))
	}
	if gap := analytics.LongestGap(a.Timestamps); gap.Duration > 0 {
		m.row("Самая долгая пауза", report.FormatGapDays(gap.Duration, number))
		m.row("Начало паузы", timestamp(gap.Start))
		m.row("Конец паузы", timestamp(gap.End))
	}
	if !personal && !m.Full && len(m.users) > 0 {
		m.heading("Личные стрики")
		m.table("Участник", ":Дни подряд")
		for _, u := range m.users {
			m.row(m.name(u.ID), mdStreak(analytics.LongestStreak(a.UserDaily[u.ID])))
		}
	}

	hours := make([]string, 24)
	for i := range hours {
		hours[i] = fmt.Sprintf("%02d:00", i)
	}
	weekdays := []string{"Воскресенье", "Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота"}
	months, years := analytics.MonthlyActivity(a.Daily), analytics.YearlyActivity(a.Daily)
	hour, weekday := analytics.MaxIndex(a.Hourly[:]), analytics.MaxIndex(a.Weekday[:])
	day, n := analytics.BusiestPeriod(a.Daily)
	month, nm := analytics.BusiestPeriod(months)
	year, ny := analytics.BusiestPeriod(years)
	m.heading("Рекорды активности")
	m.table("Период", "Самый активный период", ":Сообщений")
	m.row("Час", hours[hour], a.Hourly[hour])
	m.row("День недели", weekdays[weekday], a.Weekday[weekday])
	m.row("Дата", report.FormatDate(day), n)
	m.row("Месяц", periodLabel(month), nm)
	m.row("Год", year, ny)

	m.heading("Пиковая активность")
	m.table("Интервал", ":Сообщений", "Начало", "Конец")
	for _, interval := range []struct {
		name   string
		window time.Duration
	}{
		{"Минута", time.Minute},
		{"5 минут", 5 * time.Minute},
		{"15 минут", 15 * time.Minute},
		{"Час", time.Hour},
		{"Сутки", 24 * time.Hour},
	} {
		p := analytics.PeakActivity(a.Timestamps, interval.window)
		m.row(interval.name, p.Count, timestamp(p.Start), timestamp(p.End))
	}
	m.chart("Активность по часам", "Время", hours, a.Hourly[:], 0)
	m.chart("Активность по дням недели", "День", append(weekdays[1:], weekdays[0]), append(a.Weekday[1:], a.Weekday[0]), 0)
	m.periods("Активность по месяцам", "Месяц", months)
	m.periods("Активность по годам", "Год", years)
}
