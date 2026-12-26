package main

// Структура переписки
type Chat struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	ID       int64     `json:"id"`
	Messages []Message `json:"messages"`
}

// Структура отдельного сообщения
type Message struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Date   string `json:"date"`
	From   string `json:"from"`
	FromID string `json:"from_id"`
	Photo  string `json:"photo"`
}

// статистика переписки
type Stats struct {
	TotalMessages int
	TotalPhotos   int
	Users         map[string]*UserStats
}

// Статистика одного чатерса
type UserStats struct {
	Name     string
	Messages int
	Photos   int
}
