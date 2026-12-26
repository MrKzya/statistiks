package model

import "encoding/json"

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

// Отдельный элемент текста сообщения
type TextEntity struct {
	Type string `json:"type"`
	Text string `json:"text"`
	Href string `json:"href"`
}
