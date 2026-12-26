package main

import "time"

// Формат даты в экспорте тг
const telegramDateFormat = "2006-01-02T15:04:05"

// преобразуем строку с датой в time.Time
func parseDate(date string) (time.Time, error) {
	return time.Parse(telegramDateFormat, date)
}

// собираем временную статистику переписку
func calculateActivity(chat Chat) Activity {
	var activity Activity

	// кол-во сообщений по датам
	activity.Daily = make(map[string]int)

	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}

		// Преобразование даты
		date, err := parseDate(msg.Date)
		if err != nil {
			continue
		}

		activity.Messages++

		// самое раннее сообщение
		if activity.FirstMessage.IsZero() || date.Before(activity.FirstMessage) {
			activity.FirstMessage = date
		}

		// самое позднее сообщение
		if activity.LastMessage.IsZero() || date.After(activity.LastMessage) {
			activity.LastMessage = date
		}

		// Группировка сообщений по датам
		day := date.Format("2006-01-02")
		activity.Daily[day]++

		// Активность по часам и дням недели
		activity.Hourly[date.Hour()]++
		activity.Weekday[date.Weekday()]++
	}

	return activity
}

// поиск индекса максимального элемента
func maxIndex(values []int) int {
	if len(values) == 0 {
		return -1
	}

	index := 0

	for i, value := range values {
		if value > values[index] {
			index = i
		}
	}

	return index
}

// Ищем дату с максимальным количеством сообщений
func busiestDay(daily map[string]int) (string, int) {
	var day string
	var maxCount int

	for date, count := range daily {
		if count > maxCount || (count == maxCount && date < day) {
			day = date
			maxCount = count
		}
	}

	return day, maxCount
}

// Количество календарных дней с учетом первого и последнего
func calendarDays(first, last time.Time) int {
	if first.IsZero() || last.IsZero() {
		return 0
	}

	start := time.Date(first.Year(), first.Month(), first.Day(),
		0, 0, 0, 0, time.UTC)

	end := time.Date(last.Year(), last.Month(), last.Day(),
		0, 0, 0, 0, time.UTC)

	return int(end.Sub(start).Hours()/24) + 1
}

func averageMessages(messages, days int) float64 {
	if days == 0 {
		return 0
	}

	return float64(messages) / float64(days)
}
