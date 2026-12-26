package report

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/parser"
)

func TestFindUser(t *testing.T) {
	stats := analytics.Stats{
		Users: map[string]*analytics.UserStats{
			"user1": {ID: "user1", Name: "Влад"},
			"user2": {ID: "user2", Name: "Мишаня"},
			"user3": {ID: "user3", Name: "Егор"},
			"user4": {ID: "user4", Name: "Егор"},
		},
	}

	tests := []struct {
		query string
		id    string
	}{
		{"Влад", "user1"},
		{"влад", "user1"},
		{"ВЛАД", "user1"},
		{"  Влад  ", "user1"},
		{"МИШАНЯ", "user2"},
		{"user2", "user2"},
		{"user3", "user3"},
	}

	for _, test := range tests {
		user, err := findUser(stats, test.query)
		if err != nil {
			t.Fatal(err)
		}

		if user.ID != test.id {
			t.Errorf("Для %q получен ID %s, ожидался %s",
				test.query, user.ID, test.id)
		}
	}

	invalid := []string{
		"",
		"   ",
		"Неизвестный",
		"Егор",
	}

	for _, query := range invalid {
		_, err := findUser(stats, query)

		if err == nil {
			t.Errorf("Ожидалась ошибка для %q", query)
		}
	}
}

func TestPreparePersonal(t *testing.T) {
	chat, err := parser.Load("testdata/chat.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := Prepare(chat, Options{User: "b", Top: 1})
	if err != nil {
		t.Fatal(err)
	}
	if r.User.ID != "b" || r.Stats.Messages != 7 || r.Activity.Messages != 1 || len(r.Behavior.Dialogues) != 2 {
		t.Fatal("Нарушена область расчёта показателей")
	}
	replies, reactions := analytics.InteractionTotals(r.Interactions)
	if replies != 2 || reactions != 1 || len(r.Pairs) != 1 || len(r.Awards) != 7 {
		t.Fatalf("Ответы %d, реакции %d, пар %d, наград %d", replies, reactions, len(r.Pairs), len(r.Awards))
	}
	chat.Messages = append(chat.Messages, model.Message{Type: "message", From: "Без ID"})
	for _, query := range []string{"Олег", "Без ID", "Нет такого"} {
		if _, err := Prepare(chat, Options{User: query}); err == nil {
			t.Errorf("Ожидалась ошибка для %q", query)
		}
	}
}

func TestParticipantCardKeepsChat(t *testing.T) {
	chat := model.Chat{Messages: []model.Message{
		{Type: "message", From: "Иван", FromID: "a", Date: "2026-01-01T10:00:00"},
		{Type: "message", From: "Без ID", Date: "2026-01-02T10:00:00"},
	}}
	data, err := Prepare(chat, Options{Top: 10})
	if err != nil {
		t.Fatal(err)
	}
	card := data.ForUser(data.Stats.Users[""])
	if card.Activity.Messages != 0 || len(card.Awards) != 0 {
		t.Error("Участнику без ID приписаны данные всей переписки")
	}
	if data.User != nil || data.Activity.Messages != 2 || len(data.Awards) == 0 {
		t.Error("Карточка изменила данные общего отчёта")
	}
}
