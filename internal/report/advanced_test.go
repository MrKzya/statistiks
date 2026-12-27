package report

import (
	"fmt"
	"strings"
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestAliasesByID(t *testing.T) {
	fruits := strings.Fields(fruitNames)
	seen := map[string]bool{}
	for _, f := range fruits {
		seen[f] = true
	}
	if len(seen) < 100 {
		t.Fatal(len(seen))
	}
	var chat model.Chat
	for i := 0; i <= len(fruits); i++ {
		chat.Messages = append(chat.Messages, model.Message{Type: "message", FromID: fmt.Sprint(i), From: "Тёзка"})
	}
	chat.Messages = append(chat.Messages, model.Message{Type: "service", FromID: "service"}, model.Message{Type: "message", From: "Автор", FromID: "author", ForwardedFrom: "Тёзка"}, model.Message{Type: "message", From: "Тёзка", FromID: "0", ForwardedFrom: "Автор"})
	a := NewAliases(chat)
	if a.sources["Тёзка"] != "Источник_1" || a.sources["Автор"] != a.users["author"] || a.users["service"] != "" {
		t.Fatal(a.sources)
	}
	for i := 0; i <= len(fruits); i++ {
		if name := a.users[fmt.Sprint(i)]; name != fmt.Sprintf("%s_%d", fruits[i%len(fruits)], i+1) {
			t.Error(i, name)
		}
	}
}

func TestComparisonChanges(t *testing.T) {
	for _, tc := range []struct {
		a, b                float64
		unit, delta, change string
	}{
		{0, 0, "", "0", "0,00%"}, {0, 2, "", "+2", "Новое"}, {3, 0, "", "−3", "−100,00%"}, {12480, 23480, "", "+11 000", "+88,14%"}, {600, 450, "", "−150", "−25,00%"}, {20, 25.5, "%", "+5,50 п. п.", "—"}, {60, 3661, "time", "+01:00:01", "+6 001,67%"}, {1.25, 1.5, "decimal", "+0,25", "+20,00%"},
	} {
		d, c := changes(metric{unit: tc.unit, value: tc.a}, metric{unit: tc.unit, value: tc.b})
		if d != tc.delta || c != tc.change {
			t.Errorf("%+v: %s %s", tc, d, c)
		}
	}
	if d, c := changes(metric{missing: true}, metric{}); d != "—" || c != "—" {
		t.Error(d, c)
	}
}

func TestChatType(t *testing.T) {
	for k, want := range map[string]string{"personal_chat": "Личная переписка", "private_group": "Частная группа", "public_supergroup": "Публичная группа", "private_channel": "Канал", "saved_messages": "Избранное", "bot_chat": "Чат с ботом", "unknown": "Переписка"} {
		if ChatType(k) != want {
			t.Error(k)
		}
	}
}
