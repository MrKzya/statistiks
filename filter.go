package main

import (
	"fmt"
	"time"
)

// Фильтрация переписки по датам включительно
func filterByDate(chat Chat, from, to string) (Chat, error) {
	start, err := time.Parse("02.01.2006", from)
	if err != nil {
		return Chat{}, fmt.Errorf("неверная начальная дата: %w", err)
	}

	end, err := time.Parse("02.01.2006", to)
	if err != nil {
		return Chat{}, fmt.Errorf("неверная конечная дата: %w", err)
	}

	if start.After(end) {
		return Chat{}, fmt.Errorf("начальная дата позже конечной")
	}

	// Включаем последний день целиком
	end = end.AddDate(0, 0, 1)

	filtered := chat
	filtered.Messages = nil

	for _, msg := range chat.Messages {
		date, err := parseDate(msg.Date)
		if err != nil {
			continue
		}

		if !date.Before(start) && date.Before(end) {
			filtered.Messages = append(filtered.Messages, msg)
		}
	}

	return filtered, nil
}
