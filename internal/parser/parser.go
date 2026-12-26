package parser

import (
	"encoding/json"
	"os"

	"github.com/MrKzya/statistiks/internal/model"
)

// Переписка из Json файлика
func Load(path string) (model.Chat, error) {
	var chat model.Chat

	// читаем файл
	data, err := os.ReadFile(path)
	if err != nil {
		return chat, err
	}

	// преобразуем json в структуру
	err = json.Unmarshal(data, &chat)
	if err != nil {
		return model.Chat{}, err
	}

	return chat, nil
}
