package report

import (
	"fmt"
	"strconv"
	"time"
)

// преобразуем дату в дд.мм.гггг
func FormatDate(date string) string {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}

	return parsed.Format("02.01.2006")
}

func FormatDuration(seconds int) string {
	hours := seconds / 3600
	minutes := seconds % 3600 / 60
	seconds = seconds % 60

	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// Форматируем продолжительные интервалы времени
func FormatGap(duration time.Duration) string {
	return FormatGapDays(duration, strconv.Itoa)
}

func FormatGapDays(duration time.Duration, digits func(int) string) string {
	seconds := int(duration.Seconds())

	days := seconds / 86400
	remaining := seconds % 86400

	if days > 0 {
		return fmt.Sprintf("%s %s %s", digits(days), DayWord(days),
			FormatDuration(remaining))
	}

	return FormatDuration(remaining)
}

// Выбор правильной формы слова
func Plural(n int, one, few, many string) string {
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

// Правильные склонения
func MessageWord(n int) string {
	return Plural(n, "сообщение", "сообщения", "сообщений")
}

func DayWord(n int) string {
	return Plural(n, "день", "дня", "дней")
}
