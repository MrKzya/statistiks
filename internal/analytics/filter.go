package analytics

import (
	"fmt"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

// Конечная граница указывает на начало следующего дня
func DateBounds(from, to string) (time.Time, time.Time, error) {
	var start, end time.Time
	var err error
	if from != "" {
		start, err = time.Parse("02.01.2006", from)
		if err != nil || start.Year() < 1 {
			return time.Time{}, time.Time{}, fmt.Errorf("неверная начальная дата, ожидается ДД.ММ.ГГГГ")
		}
	}
	if to != "" {
		end, err = time.Parse("02.01.2006", to)
		if err != nil || end.Year() < 1 {
			return time.Time{}, time.Time{}, fmt.Errorf("неверная конечная дата, ожидается ДД.ММ.ГГГГ")
		}
		if from != "" && start.After(end) {
			return time.Time{}, time.Time{}, fmt.Errorf("начальная дата позже конечной")
		}
		// Включаем последний день целиком
		end = end.AddDate(0, 0, 1)
	}

	return start, end, nil
}

// Фильтрация переписки по датам включительно
func FilterByDate(chat model.Chat, from, to string) (model.Chat, error) {
	if from == "" && to == "" {
		return chat, nil
	}
	start, end, err := DateBounds(from, to)
	if err != nil {
		return model.Chat{}, err
	}
	filtered := chat
	filtered.Messages = nil

	for _, msg := range chat.Messages {
		date, err := ParseDate(msg.Date)
		if err != nil {
			continue
		}

		if (from == "" || !date.Before(start)) && (to == "" || date.Before(end)) {
			filtered.Messages = append(filtered.Messages, msg)
		}
	}

	return filtered, nil
}
