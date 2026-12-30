package analytics

import (
	"slices"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

// Формат даты в экспорте тг
const telegramDateFormat = "2006-01-02T15:04:05"

// преобразуем строку с датой в time.Time
func ParseDate(date string) (time.Time, error) {
	return time.Parse(telegramDateFormat, date)
}

// собираем временную статистику переписку
func CalculateActivity(chat model.Chat) Activity {
	return CalculateUserActivity(chat, "")
}

// Пустой ID означает всю переписку
func CalculateUserActivity(chat model.Chat, id string) Activity {
	var activity Activity

	// Резервируем память под даты сообщений
	activity.Timestamps = make([]time.Time, 0,
		len(chat.Messages))

	// кол-во сообщений по датам
	activity.Daily = make(map[string]int)
	activity.UserDaily = make(map[string]map[string]int)
	activity.DailySenders = make(map[string]int)

	for _, msg := range chat.Messages {
		if msg.Type != "message" || (id != "" && msg.FromID != id) {
			continue
		}

		// Преобразование даты
		date, err := ParseDate(msg.Date)
		if err != nil {
			continue
		}

		activity.addTime(date)

		// Группировка сообщений по датам
		day := date.Format("2006-01-02")
		activity.Daily[day]++

		// Собираем персональную активность
		if msg.FromID != "" {
			id := msg.FromID

			// Создаем словарь дат нового участника
			if activity.UserDaily[id] == nil {
				activity.UserDaily[id] = make(map[string]int)
			}

			// Учитываем отправителя только один раз за день
			if activity.UserDaily[id][day] == 0 {
				activity.DailySenders[day]++
			}

			activity.UserDaily[id][day]++
		}
	}

	activity.sortTimes()
	return activity
}

func (activity *Activity) addTime(date time.Time) {
	activity.Messages++

	// Сохраняем время отправки сообщения
	activity.Timestamps = append(activity.Timestamps, date)

	// самое раннее сообщение
	if activity.FirstMessage.IsZero() || date.Before(activity.FirstMessage) {
		activity.FirstMessage = date
	}

	// самое позднее сообщение
	if activity.LastMessage.IsZero() || date.After(activity.LastMessage) {
		activity.LastMessage = date
	}

	// Активность по часам и дням недели
	activity.Hourly[date.Hour()]++
	activity.Weekday[date.Weekday()]++
}

func (activity *Activity) sortTimes() {
	slices.SortFunc(activity.Timestamps, time.Time.Compare)
}

// Для карточек берём готовые дневные счётчики и за один проход собираем
// время сообщений только тех участников, которые попадут в отчёт.
func (activity *Activity) CardActivities(chat model.Chat, users []*UserStats) map[string]*Activity {
	cards := make(map[string]*Activity, len(users))
	for _, user := range users {
		if user.ID != "" {
			cards[user.ID] = &Activity{
				Daily:      activity.UserDaily[user.ID],
				Timestamps: make([]time.Time, 0, user.Messages),
			}
		}
	}
	for i := range chat.Messages {
		msg := &chat.Messages[i]
		card := cards[msg.FromID]
		if card == nil || msg.Type != "message" {
			continue
		}
		if date, err := ParseDate(msg.Date); err == nil {
			card.addTime(date)
		}
	}
	for _, card := range cards {
		card.sortTimes()
	}
	return cards
}

// поиск индекса максимального элемента
func MaxIndex(values []int) int {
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

// Поиск самого активного периода
func BusiestPeriod(periods map[string]int) (string, int) {
	var bestPeriod string
	var maxCount int

	for period, count := range periods {
		if count > maxCount || (count == maxCount && period < bestPeriod) {
			bestPeriod = period
			maxCount = count
		}
	}

	return bestPeriod, maxCount
}

// Количество календарных дней с учетом первого и последнего
func CalendarDays(first, last time.Time) int {
	if first.IsZero() || last.IsZero() {
		return 0
	}

	start := time.Date(first.Year(), first.Month(), first.Day(),
		0, 0, 0, 0, time.UTC)

	end := time.Date(last.Year(), last.Month(), last.Day(),
		0, 0, 0, 0, time.UTC)

	return int(end.Sub(start).Hours()/24) + 1
}

func AverageMessages(messages, days int) float64 {
	if days == 0 {
		return 0
	}

	return float64(messages) / float64(days)
}

// самая длинная серия дней общения
func LongestStreak(daily map[string]int) Streak {
	var best Streak
	var current Streak

	// Даты активности
	dates := make([]string, 0, len(daily))

	for day := range daily {
		dates = append(dates, day)
	}

	// Даты по возрастанию
	slices.Sort(dates)

	for _, day := range dates {
		date, err := time.Parse("2006-01-02", day)
		if err != nil {
			continue
		}

		// Проверяем, идет ли день сразу за предыдущим
		if current.Days > 0 && date.Equal(current.End.AddDate(0, 0, 1)) {
			current.Days++
		} else {
			// Новая серия
			current.Start = date
			current.Days = 1
		}

		current.End = date

		// Обновляем рекорд
		if current.Days > best.Days {
			best = current
		}
	}

	return best
}

// Ищем серию дней с заданным минимумом участников
func SharedStreak(activity Activity, minUsers int) Streak {
	days := make(map[string]int)

	for day, count := range activity.DailySenders {
		if count >= minUsers {
			days[day] = count
		}
	}

	return LongestStreak(days)
}

// Ищем самую длинную паузу между сообщениями
func LongestGap(timestamps []time.Time) Gap {
	var best Gap

	// Начинаем со второго сообщения
	for i := 1; i < len(timestamps); i++ {
		previous := timestamps[i-1]
		current := timestamps[i]

		// Разница между соседними сообщениями
		duration := current.Sub(previous)

		if duration > best.Duration {
			best.Start = previous
			best.End = current
			best.Duration = duration
		}
	}

	return best
}

// Ищем максимальное количество сообщений за заданный интервал
func PeakActivity(timestamps []time.Time, window time.Duration) Peak {
	var best Peak

	if window <= 0 {
		return best
	}

	left := 0

	for right, current := range timestamps {
		// Убираем сообщения за пределами окна
		for current.Sub(timestamps[left]) >= window {
			left++
		}

		// Количество сообщений внутри окна
		count := right - left + 1

		// Обновляем рекорд
		if count > best.Count {
			best.Start = timestamps[left]
			best.End = current
			best.Count = count
		}
	}

	return best
}

// Активность по месяцам
func MonthlyActivity(daily map[string]int) map[string]int {
	monthly := make(map[string]int)

	for date, count := range daily {
		month := date[:7]
		monthly[month] += count
	}

	return monthly
}

// Активность по годам
func YearlyActivity(daily map[string]int) map[string]int {
	yearly := make(map[string]int)

	for date, count := range daily {
		year := date[:4]
		yearly[year] += count
	}

	return yearly
}

// Сортировка периодов по возрастанию
func SortedPeriods(periods map[string]int) []string {
	keys := make([]string, 0, len(periods))

	for period := range periods {
		keys = append(keys, period)
	}

	slices.Sort(keys)

	return keys
}
