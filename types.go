package main

import "time"

// Структура переписки
type Chat struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	ID       int64     `json:"id"`
	Messages []Message `json:"messages"`
}

// Структура отдельного сообщения
type Message struct {
	ID            int    `json:"id"`
	Type          string `json:"type"`
	Date          string `json:"date"`
	From          string `json:"from"`
	FromID        string `json:"from_id"`
	Photo         string `json:"photo"`
	MediaType     string `json:"media_type"`
	File          string `json:"file"`
	FileSize      int64  `json:"file_size"`
	PhotoFileSize int64  `json:"photo_file_size"`
	Duration      int    `json:"duration_seconds"`
}

// статистика переписки
type Stats struct {
	Counters
	Users map[string]*UserStats
}

// Статистика одного чатерса
type UserStats struct {
	ID   string
	Name string
	Counters
}

// Общие счетчики статистики
type Counters struct {
	Messages, Photos, Stickers, Videos, Circles int
	Voice, Audio, Animations, Documents, Other  int
	VoiceSeconds, CircleSeconds                 int
	Bytes                                       int64
}

// Временная статистика переписки
type Activity struct {
	FirstMessage time.Time
	LastMessage  time.Time
	Messages     int

	// Количество сообщений по датам
	Daily map[string]int

	// Активность по часам и дням недели
	Hourly  [24]int
	Weekday [7]int

	// Активность каждого участника по датам
	UserDaily map[string]map[string]int

	// Количество уникальных отправителей по датам
	DailySenders map[string]int

	// Время отправки каждого сообщения
	Timestamps []time.Time
}

// серия дней общения
type Streak struct {
	Days  int
	Start time.Time
	End   time.Time
}

// Период молчания
type Gap struct {
	Start    time.Time
	End      time.Time
	Duration time.Duration
}

// Период максимальной активности
type Peak struct {
	Start time.Time
	End   time.Time
	Count int
}
