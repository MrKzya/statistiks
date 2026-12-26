package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

// Проверяем подсчет сообщений и фотографий
func TestCalculateStats(t *testing.T) {
	// Создаем тестовую переписку
	chat := model.Chat{
		Messages: []model.Message{
			{Type: "message", FromID: "user1", From: "Владик"},
			{Type: "message", FromID: "user2", From: "Миша"},
			{Type: "message", FromID: "user1", From: "Владик", Photo: "test.jpg"},
			{Type: "service"},
		},
	}

	stats := CalculateStats(chat)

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

// проверка подсчета вложений
func TestMedia(t *testing.T) {
	var c Counters

	// текстовые сообщения
	messages := []model.Message{
		{Photo: "photo.jpg", PhotoFileSize: 100},
		{MediaType: "sticker", FileSize: 200},
		{MediaType: "video_file"},
		{MediaType: "video_message", Duration: 15},
		{MediaType: "voice_message", Duration: 10},
		{MediaType: "voice_message", Duration: 25},
		{MediaType: "audio_file"},
		{MediaType: "animation"},
		{File: "test.pdf"},
	}

	for _, msg := range messages {
		c.add(msg)
	}

	// Ожидаемые результаты
	expected := Counters{
		Messages:      9,
		Photos:        1,
		Stickers:      1,
		Videos:        1,
		Circles:       1,
		Voice:         2,
		Audio:         1,
		Animations:    1,
		Documents:     1,
		VoiceSeconds:  35,
		CircleSeconds: 15,
		Bytes:         300,
	}

	// Сравнение результаты с ожидаемыми
	if c != expected {
		t.Errorf("Получено: %+v\nОжидалось: %+v", c, expected)
	}
}

// Проверка вычислений процентов
func TestPercentage(t *testing.T) {
	if Percentage(25, 100) != 25 {
		t.Error("Неверный расчет процентов")
	}
	if Percentage(1, 8) != 12.5 {
		t.Error("Неверный расчет дробного процента")
	}
	if Percentage(0, 0) != 0 {
		t.Error("Ошибка при нулевом количестве сообщений")
	}
}

// Проверка сортировки по количеству сообщений
func TestSortedUsers(t *testing.T) {
	stats := Stats{
		Users: map[string]*UserStats{
			"user1": {Counters: Counters{Messages: 10}},
			"user2": {Counters: Counters{Messages: 50}},
			"user3": {Counters: Counters{Messages: 25}},
		},
	}

	users := SortedUsers(stats)

	if len(users) != 3 {
		t.Fatal("Неверное количество участников")
	}

	if users[0].Messages != 50 ||
		users[1].Messages != 25 ||
		users[2].Messages != 10 {
		t.Error("Неверный порядок сортировки")
	}
}

func TestSortedUsersEqualMessages(t *testing.T) {
	stats := Stats{
		Users: map[string]*UserStats{
			"user2": {ID: "user2", Name: "Bob"},
			"user1": {ID: "user1", Name: "Alice"},
		},
	}

	stats.Users["user1"].Messages = 100
	stats.Users["user2"].Messages = 100

	users := SortedUsers(stats)

	if len(users) != 2 {
		t.Fatal("Ожидалось два участника")
	}

	if users[0].ID != "user1" {
		t.Error("Неверная сортировка при равном количестве сообщений")
	}
}

func TestStatsWithMixedMessages(t *testing.T) {
	chat := model.Chat{Messages: []model.Message{
		{Type: "message", FromID: "a", Text: []byte(`"Ёжик в тумане"`), MediaType: "unknown"},
		{Type: "message", FromID: "a", Text: []byte(`"Ёжик в тумане"`)},
	}}
	filtered, err := FilterByDate(chat, "", "")
	if err != nil {
		t.Fatal(err)
	}
	stats := CalculateStats(filtered)
	if stats.Messages != 2 || stats.Other != 1 || stats.Text.WordFrequency["ежик"] != 2 ||
		stats.Users["a"].Text.PhraseFrequency["ежик в тумане"] != 2 {
		t.Fatalf("Потеряны сообщения или частоты: %+v", stats)
	}
}
