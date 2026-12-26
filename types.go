package main

import (
	"encoding/json"
	"time"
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
	ID            int             `json:"id"`
	Type          string          `json:"type"`
	Date          string          `json:"date"`
	From          string          `json:"from"`
	FromID        string          `json:"from_id"`
	Photo         string          `json:"photo"`
	MediaType     string          `json:"media_type"`
	File          string          `json:"file"`
	FileSize      int64           `json:"file_size"`
	PhotoFileSize int64           `json:"photo_file_size"`
	Duration      int             `json:"duration_seconds"`
	Text          json.RawMessage `json:"text"`
	Reactions     []Reaction      `json:"reactions"`
	TextEntities  []TextEntity    `json:"text_entities"`
}

// статистика переписки
type Stats struct {
	Counters
	Users         map[string]*UserStats
	Text          TextStats
	Reactions     ReactionStats
	SentReactions map[string]*SentReactionStats
}

// Статистика одного чатерса
type UserStats struct {
	Counters
	ID        string
	Name      string
	Text      TextStats
	Reactions ReactionStats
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

// Текстовая статистика
type TextStats struct {
	Messages          int
	Words             int
	Characters        int
	CharactersNoSpace int
	SingleWord        int
	LongestMessage    int
	LongestDate       string
	Lengths           []int
	WordFrequency     map[string]int
	PhraseFrequency   map[string]int
	EmojiFrequency    map[string]int
	EmojiCount        int
	EmojiMessages     int
	Style             StyleStats
	Links             LinkStats
}

// Элемент частотного рейтинга
type Frequency struct {
	Value string
	Count int
}

type SignaturePhrase struct {
	Value string
	Count int
	Total int
	Share float64
	Ratio float64
}

type Reaction struct {
	Type   string           `json:"type"`
	Count  int              `json:"count"`
	Emoji  string           `json:"emoji"`
	Recent []RecentReaction `json:"recent"`
}

type RecentReaction struct {
	From   string `json:"from"`
	FromID string `json:"from_id"`
	Date   string `json:"date"`
}

type ReactionStats struct {
	Count     int
	Messages  int
	Max       int
	Frequency map[string]int
}

type SentReactionStats struct {
	Count      int
	Frequency  map[string]int
	Recipients map[string]int
}

// Статистика стиля общения
type StyleStats struct {
	LaughMessages       int
	CapsMessages        int
	QuestionMessages    int
	ExclamationMessages int

	QuestionMarks    int
	ExclamationMarks int
	Ellipses         int
}

// Отдельный элемент текста сообщения
type TextEntity struct {
	Type string `json:"type"`
	Text string `json:"text"`
	Href string `json:"href"`
}

// Статистика ссылок
type LinkStats struct {
	Count    int
	Messages int
	URLs     map[string]int
	Domains  map[string]int
}
