package main

import "testing"

// Проверяем подсчет сообщений и фотографий
func TestCalculateStats(t *testing.T) {
	// Создаем тестовую переписку
	chat := Chat{
		Messages: []Message{
			{Type: "message", FromID: "user1", From: "Владик"},
			{Type: "message", FromID: "user2", From: "Миша"},
			{Type: "message", FromID: "user1", From: "Владик", Photo: "test.jpg"},
			{Type: "service"},
		},
	}

	stats := calculateStats(chat)

	// Проверяем количество сообщений
	if stats.Messages != 3 {
		t.Errorf("Ожидалось 3 сообщения, получено %d", stats.Messages)
	}

	// Проверяем количество фотографий
	if stats.Photos != 1 {
		t.Errorf("Ожидалась 1 фотография, получено %d", stats.Photos)
	}

	// Проверяем количество отправителей
	if len(stats.Users) != 2 {
		t.Errorf("Ожидалось 2 отправителя")
	}

	// Проверяем персональную статистику
	user := stats.Users["user1"]
	if user == nil {
		t.Fatal("Первый участник не найден")
	}

	if user.Messages != 2 || user.Photos != 1 {
		t.Error("Неверная статистика первого участника")
	}
}
