package analytics

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

// Проверяем преобразование даты тг
func TestParseDate(t *testing.T) {
	date, err := ParseDate("2026-12-01T10:33:44")

	if err != nil {
		t.Fatal(err)
	}

	// Проверяем календарную дату
	if date.Year() != 2026 || date.Month() != 12 || date.Day() != 1 {
		t.Error("Неверная дата")
	}

	// Проверяем время
	if date.Hour() != 10 || date.Minute() != 33 || date.Second() != 44 {
		t.Error("Неверное время")
	}

	// проверяем обработку некорректной даты
	_, err = ParseDate("invalid")

	if err == nil {
		t.Error("Ожидалась ошибка парсинга")
	}
}

func TestCalculateActivity(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{
				Type:   "message",
				FromID: "user1",
				Date:   "2026-01-01T10:00:00",
			},
			{
				Type:   "message",
				FromID: "user1",
				Date:   "2026-01-01T10:30:00",
			},
			{
				Type:   "message",
				FromID: "user2",
				Date:   "2026-01-02T15:00:00",
			},
			{
				Type: "service",
				Date: "2026-01-03T12:00:00",
			},
			{
				Type: "message",
				Date: "invalid",
			},
		},
	}

	activity := CalculateActivity(chat)

	if activity.Messages != 3 {
		t.Errorf("Сообщений: %d, ожидалось 3", activity.Messages)
	}

	if len(activity.Daily) != 2 {
		t.Errorf("Активных дней: %d, ожидалось 2", len(activity.Daily))
	}

	if activity.Hourly[10] != 2 {
		t.Error("Неверная активность в 10 часов")
	}

	if activity.Daily["2026-01-01"] != 2 {
		t.Error("Неверная активность за 1 января")
	}

	if activity.DailySenders["2026-01-01"] != 1 {
		t.Error("Один отправитель посчитан несколько раз")
	}

	if activity.UserDaily["user1"]["2026-01-01"] != 2 {
		t.Error("Неверная персональная активность")
	}

	if len(activity.Timestamps) != 3 {
		t.Error("Неверное количество временных меток")
	}
}

func TestLongestStreak(t *testing.T) {
	daily := map[string]int{
		"2025-12-30": 5,
		"2025-12-31": 10,
		"2026-01-01": 15,
		"2026-01-02": 20,
		"2026-01-05": 100,
		"2026-01-06": 50,
	}

	streak := LongestStreak(daily)

	if streak.Days != 4 {
		t.Errorf("Стрик: %d, ожидалось 4", streak.Days)
	}

	if streak.Start.Format("2006-01-02") != "2025-12-30" {
		t.Error("Неверное начало стрика")
	}

	if streak.End.Format("2006-01-02") != "2026-01-02" {
		t.Error("Неверный конец стрика")
	}
}

func TestEmptyStreak(t *testing.T) {
	streak := LongestStreak(nil)

	if streak.Days != 0 {
		t.Error("У пустого чата появился стрик")
	}
}

func TestSharedStreak(t *testing.T) {
	activity := Activity{
		DailySenders: map[string]int{
			"2026-01-01": 1,
			"2026-01-02": 2,
			"2026-01-03": 3,
			"2026-01-04": 2,
			"2026-01-05": 1,
		},
	}

	streak := SharedStreak(activity, 2)

	if streak.Days != 3 {
		t.Errorf("Совместный стрик: %d, ожидалось 3", streak.Days)
	}
}

func TestLongestGap(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	timestamps := []time.Time{
		start,
		start.Add(time.Hour),
		start.Add(5 * time.Hour),
		start.Add(6 * time.Hour),
	}

	gap := LongestGap(timestamps)

	if gap.Duration != 4*time.Hour {
		t.Errorf("Пауза: %v, ожидалось 4 часа", gap.Duration)
	}

	if !gap.Start.Equal(timestamps[1]) {
		t.Error("Неверное начало паузы")
	}

	if !gap.End.Equal(timestamps[2]) {
		t.Error("Неверный конец паузы")
	}
}

func TestPeakActivity(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	timestamps := []time.Time{
		start,
		start.Add(10 * time.Second),
		start.Add(20 * time.Second),
		start.Add(30 * time.Second),
		start.Add(2 * time.Minute),
	}

	peak := PeakActivity(timestamps, time.Minute)

	if peak.Count != 4 {
		t.Errorf("Пик: %d, ожидалось 4", peak.Count)
	}

	if !peak.Start.Equal(timestamps[0]) {
		t.Error("Неверное начало пика")
	}

	if !peak.End.Equal(timestamps[3]) {
		t.Error("Неверный конец пика")
	}
}

func TestPeakBoundary(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	timestamps := []time.Time{
		start,
		start.Add(59 * time.Second),
		start.Add(60 * time.Second),
	}

	peak := PeakActivity(timestamps, time.Minute)

	if peak.Count != 2 {
		t.Errorf("Пик: %d, ожидалось 2", peak.Count)
	}
}

func TestMaxIndex(t *testing.T) {
	values := []int{10, 25, 100, 50, 20}

	got := MaxIndex(values)

	if got != 2 {
		t.Errorf("Получен индекс %d, ожидался 2", got)
	}
}

func TestBusiestPeriod(t *testing.T) {
	periods := map[string]int{
		"2026-01": 100,
		"2026-02": 500,
		"2026-03": 500,
		"2026-04": 200,
	}

	period, count := BusiestPeriod(periods)

	if period != "2026-02" {
		t.Errorf("Получен период %s, ожидался 2026-02", period)
	}

	if count != 500 {
		t.Errorf("Получено %d, ожидалось 500", count)
	}
}

func TestCalendarDays(t *testing.T) {
	start := time.Date(2026, 1, 1, 23, 59, 59, 0, time.UTC)
	end := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)

	if CalendarDays(start, end) != 2 {
		t.Error("Неверный подсчет календарных дней")
	}

	if CalendarDays(start, start) != 1 {
		t.Error("Один день должен считаться за один день")
	}

	if CalendarDays(time.Time{}, time.Time{}) != 0 {
		t.Error("Пустые даты должны возвращать 0")
	}
}

func TestAverageMessages(t *testing.T) {
	if AverageMessages(100, 4) != 25 {
		t.Error("Неверное среднее значение")
	}

	if AverageMessages(5, 2) != 2.5 {
		t.Error("Потеря дробной части")
	}

	if AverageMessages(100, 0) != 0 {
		t.Error("Неверная обработка деления на ноль")
	}
}

func TestPeriodActivity(t *testing.T) {
	daily := map[string]int{
		"2025-12-31": 10,
		"2026-01-01": 20,
		"2026-01-02": 30,
		"2026-02-01": 40,
	}

	monthly := MonthlyActivity(daily)
	yearly := YearlyActivity(daily)

	if monthly["2026-01"] != 50 {
		t.Error("Неверная сумма за январь")
	}

	if monthly["2026-02"] != 40 {
		t.Error("Неверная сумма за февраль")
	}

	if yearly["2025"] != 10 {
		t.Error("Неверная сумма за 2025 год")
	}

	if yearly["2026"] != 90 {
		t.Error("Неверная сумма за 2026 год")
	}

	if len(monthly) != 3 || len(yearly) != 2 {
		t.Error("Неверное количество периодов")
	}
}

func TestSortedPeriods(t *testing.T) {
	periods := map[string]int{
		"2026-03": 10,
		"2025-12": 50,
		"2026-01": 20,
	}

	got := SortedPeriods(periods)

	want := []string{
		"2025-12",
		"2026-01",
		"2026-03",
	}

	if !slices.Equal(got, want) {
		t.Errorf("Получено %v, ожидалось %v", got, want)
	}
}

func TestInvalidPeakWindow(t *testing.T) {
	timestamps := []time.Time{time.Now()}

	peak := PeakActivity(timestamps, 0)

	if peak.Count != 0 {
		t.Error("Нулевое окно должно возвращать 0")
	}
}

func TestEmptyMaxIndex(t *testing.T) {
	if MaxIndex(nil) != -1 {
		t.Error("Для пустого слайса ожидался индекс -1")
	}
}

func TestInvalidStreakDate(t *testing.T) {
	daily := map[string]int{
		"2026-01-01": 10,
		"2026-01-02": 20,
		"invalid":    30,
	}

	streak := LongestStreak(daily)

	if streak.Days != 2 {
		t.Errorf("Получен стрик %d, ожидалось 2", streak.Days)
	}
}

func TestCardActivities(t *testing.T) {
	chat := model.Chat{Messages: []model.Message{
		{Type: "message", FromID: "a", Date: "2024-03-01T10:15:00"},
		{Type: "message", FromID: "b", Date: "2024-03-01T12:15:00"},
		{Type: "message", FromID: "a", Date: "2024-02-29T23:59:59"},
		{Type: "service", FromID: "a", Date: "2024-03-02T00:00:00"},
		{Type: "message", FromID: "a", Date: "без даты"},
		{Type: "message", Date: "2024-01-01T00:00:00"},
	}}
	activity := CalculateActivity(chat)
	users := CountMessages(chat).Users
	cards := activity.CardActivities(chat, []*UserStats{users["a"], users[""]})
	got := cards["a"]
	want := CalculateUserActivity(chat, "a")
	if len(cards) != 1 || got == nil || got.Messages != want.Messages || got.Hourly != want.Hourly || got.Weekday != want.Weekday ||
		got.FirstMessage != want.FirstMessage || got.LastMessage != want.LastMessage || !slices.Equal(got.Timestamps, want.Timestamps) ||
		!maps.Equal(got.Daily, want.Daily) {
		t.Fatalf("Неверная активность карточек: %+v", got)
	}
}
