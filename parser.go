package main

import (
	"encoding/json"
	"os"
)

// Переписка из Json файлика
func loadChat(path string) (Chat, error) {
	var chat Chat

	// читаем файл
	data, err := os.ReadFile(path)
	if err != nil {
		return chat, err
	}

	// преобразуем json в структуру
	err = json.Unmarshal(data, &chat)
	if err != nil {
		return Chat{}, err
	}

	return chat, nil
}
