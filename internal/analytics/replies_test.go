package analytics

import (
	"testing"
	"time"
)

func TestReplies(t *testing.T) {
	start := time.Unix(0, 0)

	messages := []behaviorMessage{
		{
			ID:        1,
			FromID:    "a",
			Timestamp: start,
		},
		{
			ID:        2,
			FromID:    "b",
			ReplyToID: 1,
			Timestamp: start.Add(10 * time.Second),
		},
		{
			ID:        3,
			FromID:    "a",
			ReplyToID: 2,
			Timestamp: start.Add(30 * time.Second),
		},
		{
			ID:        4,
			FromID:    "a",
			ReplyToID: 1,
			Timestamp: start.Add(time.Minute),
		},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeReplies(messages)

	a := stats.Users["a"]
	b := stats.Users["b"]

	if a == nil || b == nil {
		t.Fatal("Нет статистики участников")
	}

	if a.Replies.Sent != 2 || a.Replies.Self != 1 {
		t.Errorf("Ответы a: %+v", a.Replies)
	}

	if b.Replies.Sent != 1 || b.Replies.Received != 1 {
		t.Errorf("Ответы b: %+v", b.Replies)
	}

	if a.Replies.Received != 1 {
		t.Error("Неверное количество полученных ответов")
	}

	if a.Replies.Recipients["b"] != 1 {
		t.Error("Неверный получатель ответа")
	}

	if a.Replies.Times.Median != 20 {
		t.Error("Неверное время ответа a")
	}

	if b.Replies.Times.Median != 10 {
		t.Error("Неверное время ответа b")
	}
}

func TestNegativeReplyID(t *testing.T) {
	messages := []behaviorMessage{
		{ID: -100, FromID: "a"},
		{ID: -99, FromID: "b", ReplyToID: -100},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeReplies(messages)

	if stats.Users["a"] == nil ||
		stats.Users["a"].Replies.Received != 1 {
		t.Error("Не обработан отрицательный ID")
	}
}

func TestMissingReply(t *testing.T) {
	messages := []behaviorMessage{
		{ID: 1, FromID: "a", ReplyToID: 999},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeReplies(messages)

	if stats.Users["a"].Replies.Missing != 1 {
		t.Error("Не учтено отсутствующее сообщение")
	}
}

func TestDelayedReply(t *testing.T) {
	start := time.Unix(0, 0)

	messages := []behaviorMessage{
		{
			ID:        1,
			FromID:    "a",
			Timestamp: start,
		},
		{
			ID:        2,
			FromID:    "b",
			ReplyToID: 1,
			Timestamp: start.Add(24 * time.Hour),
		},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeReplies(messages)

	if stats.Users["b"].Replies.Times.Median != 86400 {
		t.Error("Потерян ответ через сутки")
	}
}
