package main

import (
	"encoding/json"
	"os"
	"strings"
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

func splitSentences(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case '.', '!', '?', '…', '\n', '\r', ';':
			return true
		}

		return false
	})
}
