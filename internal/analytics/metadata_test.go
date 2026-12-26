package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestMessageMetaStats(t *testing.T) {
	var stats MessageMetaStats

	messages := []model.Message{
		{Edited: "2026-01-01T10:00:00"},
		{ForwardedFrom: "Channel A"},
		{ForwardedFrom: "Channel A"},
		{ForwardedFrom: "Channel B"},
		{ViaBot: "@examplebot"},
		{ViaBot: "@examplebot"},
		{ViaBot: "@anotherbot"},
		{},
	}

	for _, msg := range messages {
		stats.add(msg)
	}

	if stats.Edited != 1 {
		t.Errorf("Редактирований: %d", stats.Edited)
	}

	if stats.Forwarded != 3 {
		t.Errorf("Пересылок: %d", stats.Forwarded)
	}

	if stats.ViaBot != 3 {
		t.Errorf("Через ботов: %d", stats.ViaBot)
	}

	if len(stats.Sources) != 2 {
		t.Error("Неверное количество источников")
	}

	if stats.Sources["Channel A"] != 2 {
		t.Error("Неверная частота источника")
	}

	if len(stats.Bots) != 2 {
		t.Error("Неверное количество ботов")
	}

	if stats.Bots["@examplebot"] != 2 {
		t.Error("Неверная частота использования бота")
	}
}

func TestEmptyMessageMeta(t *testing.T) {
	var stats MessageMetaStats

	stats.add(model.Message{})

	if stats.Edited != 0 ||
		stats.Forwarded != 0 ||
		stats.ViaBot != 0 {
		t.Error("Пустое сообщение изменило счётчики")
	}

	if stats.Sources != nil || stats.Bots != nil {
		t.Error("Созданы ненужные словари")
	}
}

func TestCombinedMessageMeta(t *testing.T) {
	var stats MessageMetaStats

	stats.add(model.Message{
		Edited:        "2026-01-01T10:00:00",
		ForwardedFrom: "Channel",
		ViaBot:        "@examplebot",
	})

	if stats.Edited != 1 ||
		stats.Forwarded != 1 ||
		stats.ViaBot != 1 {
		t.Error("Не все признаки сообщения учтены")
	}
}

func TestCalculateMetaStats(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{
				Type:          "message",
				FromID:        "a",
				From:          "Alice",
				ForwardedFrom: "Channel",
			},
			{
				Type:   "message",
				FromID: "b",
				From:   "Bob",
				ViaBot: "@examplebot",
			},
			{
				Type:          "service",
				ForwardedFrom: "Ignored",
			},
		},
	}

	stats := CalculateStats(chat)

	if stats.Meta.Forwarded != 1 {
		t.Error("Неверное количество пересылок")
	}

	if stats.Meta.ViaBot != 1 {
		t.Error("Неверное количество сообщений через ботов")
	}

	if stats.Users["a"].Meta.Forwarded != 1 {
		t.Error("Не учтена пересылка участника a")
	}

	if stats.Users["b"].Meta.ViaBot != 1 {
		t.Error("Не учтено использование бота участником b")
	}
}
