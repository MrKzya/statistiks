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
	DateUnix      string          `json:"date_unixtime"`
	ReplyToID     int             `json:"reply_to_message_id"`
	Edited        string          `json:"edited"`
	ForwardedFrom string          `json:"forwarded_from"`
	ViaBot        string          `json:"via_bot"`
}

// статистика переписки
type Stats struct {
	Counters
	Users         map[string]*UserStats
	Text          TextStats
	Reactions     ReactionStats
	SentReactions map[string]*SentReactionStats
	Meta          MessageMetaStats
}

// Статистика одного чатерса
type UserStats struct {
	Counters
	ID        string
	Name      string
	Text      TextStats
	Reactions ReactionStats
	Meta      MessageMetaStats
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

// Сообщение для анализа поведения
type BehaviorMessage struct {
	ID        int
	FromID    string
	Timestamp time.Time
	ReplyToID int
}

// Отдельный диалог
type Dialogue struct {
	Start    time.Time
	End      time.Time
	FirstID  string
	LastID   string
	Messages int
	HasReply bool
}

// Поведенческая статистика
type BehaviorStats struct {
	Dialogues       []Dialogue
	Unanswered      int
	AverageLength   float64
	MedianLength    float64
	AverageDuration time.Duration
	MedianDuration  time.Duration
	Longest         Dialogue
	MostActive      Dialogue
	Users           map[string]*UserBehavior
}

// Поведенческая статистика участника
type UserBehavior struct {
	Started    int
	Finished   int
	Unanswered int
	Responses  ResponseStats
	Runs       MessageRunStats
	Replies    ReplyStats
}

// Статистика скорости ответа
type ResponseStats struct {
	Times   []int
	Average float64
	Median  float64
	Fastest int
	Slowest int
	Buckets [6]int
}

// Статистика последовательных сообщений
type MessageRunStats struct {
	Lengths   []int
	Average   float64
	Median    float64
	Longest   int
	LongestAt time.Time
	Singles   int
	FivePlus  int
}

// Статистика явных ответов Telegram
type ReplyStats struct {
	Sent       int
	Received   int
	Self       int
	Missing    int
	Recipients map[string]int
	Times      ResponseStats
}

// Редактирования, пересылки и использование ботов
type MessageMetaStats struct {
	Edited    int
	Forwarded int
	ViaBot    int
	Sources   map[string]int
	Bots      map[string]int
}

// Пара участников
type UserPair struct {
	First  string
	Second string
}

// Взаимодействия между двумя участниками
type Interaction struct {
	Pair      UserPair
	Replies   int
	Reactions int
}

// Результат номинации
type Award struct {
	Title   string
	Unit    string
	Winners []string
	Value   float64
	Lower   bool
}
