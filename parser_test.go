package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadChat(t *testing.T) {
	// Создаем временную директорию
	dir := t.TempDir()

	path := filepath.Join(dir, "result.json")

	// Тестовая переписка
	data := `{
        "name": "Test Chat",
        "type": "private_supergroup",
        "id": 123456,
        "messages": [
            {
                "id": 1,
                "type": "message",
                "from": "Vlad",
                "from_id": "user1",
                "date": "2026-01-01T12:00:00"
            }
        ]
    }`

	err := os.WriteFile(path, []byte(data), 0600)
	if err != nil {
		t.Fatal(err)
	}

	chat, err := loadChat(path)
	if err != nil {
		t.Fatal(err)
	}

	if chat.Name != "Test Chat" {
		t.Error("Неверное название чата")
	}

	if chat.ID != 123456 {
		t.Error("Неверный ID чата")
	}

	if len(chat.Messages) != 1 {
		t.Fatal("Неверное количество сообщений")
	}

	if chat.Messages[0].From != "Vlad" {
		t.Error("Неверное имя отправителя")
	}

	if chat.Messages[0].FromID != "user1" {
		t.Error("Неверный ID отправителя")
	}
}

func TestLoadChatMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	_, err := loadChat(path)

	if err == nil {
		t.Error("Ожидалась ошибка отсутствующего файла")
	}
}

func TestLoadChatInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")

	err := os.WriteFile(path, []byte(`{"name":`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = loadChat(path)

	if err == nil {
		t.Error("Ожидалась ошибка поврежденного JSON")
	}
}
