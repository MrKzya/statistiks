package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Структура переписки
type Chat struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	ID       int64     `json:"id"`
	Messages []Message `json:"messages"`
}

// Структура отдельного сообщения
type Message struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Date string `json:"date"`
	From string `json:"from"`
	FromID string `json:"from_id"`
	Photo string `json:"photo"`
}

// статистика переписки
type Stats struct {
	TotalMessages int
	TotalPhotos int
	Users map[string]*UserStats
}

// Статистика одного чатерса
type UserStats struct {
	Name string
	Messages int
	Photos int
}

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

// Функция подсчета статистики
func calculateStats(chat Chat) Stats {
	var stats Stats 

	// Словарь участников
	stats.Users = make(map[string]*UserStats)

	// перебор сообщений
	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}

		user, exists := stats.Users[msg.FromID]

		// Если чатерса нет, то создаем его
		if !exists {
			user = &UserStats {
				Name: msg.From,
			}

			stats.Users[msg.FromID] = user
		}

		stats.TotalMessages++
		user.Messages++

		if msg.Photo != "" {
			stats.TotalPhotos++
			user.Photos++
		}
	}

	return stats
}

// функция статистики переписки 
func printStats(stats Stats) {
	fmt.Println("\nСтатистика переписки")
    fmt.Println("Всего сообщений:", stats.TotalMessages)
    fmt.Println("Всего фотографий:", stats.TotalPhotos)
    fmt.Println("Количество отправителей:", len(stats.Users))

	//кол-во сообщений каждого участника 
	for _, user := range stats.Users {
        fmt.Println("\nУчастник:", user.Name)
        fmt.Println("  Сообщений:", user.Messages)
        fmt.Println("  Фотографий:", user.Photos)
    }
}

// функция вывода информации о чате 
func printChatInfo(chat Chat) {
	count := len(chat.Messages)

	fmt.Println("Название:", chat.Name)
    fmt.Println("Тип:", chat.Type)
    fmt.Println("ID:", chat.ID)
    fmt.Println("Количество записей:", count)

	if count > 0 {
		first := chat.Messages[0]
        last := chat.Messages[count-1]

        fmt.Println("Первое сообщение:", first.Date)
        fmt.Println("Последнее сообщение:", last.Date)
	}
}


func main() {
	// загрузка переписки 
	chat, err := loadChat("data/result.json")
	if err != nil {
		fmt.Println("Ошибка загрузки переписки:", err)
		return
	}

	// инфа о переписке
	printChatInfo(chat)

	// Подсчет статистики 
	stats := calculateStats(chat)

	// вывод статистики 
	printStats(stats)
}
