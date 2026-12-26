package analytics

import (
	"testing"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestSplitDialogues(t *testing.T) {
	start := time.Unix(1000000, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "b", Timestamp: start.Add(time.Minute)},
		{FromID: "a", Timestamp: start.Add(5 * time.Minute)},
		{FromID: "b", Timestamp: start.Add(4 * time.Hour)},
		{FromID: "a", Timestamp: start.Add(5 * time.Hour)},
	}

	dialogues := splitDialogues(messages)

	if len(dialogues) != 2 {
		t.Fatalf("Ожидалось 2 диалога, получено %d", len(dialogues))
	}

	first := dialogues[0]
	second := dialogues[1]

	if first.Messages != 3 || second.Messages != 2 {
		t.Error("Неверное количество сообщений в диалогах")
	}

	if first.FirstID != "a" || first.LastID != "a" {
		t.Error("Неверные участники первого диалога")
	}

	if second.FirstID != "b" || second.LastID != "a" {
		t.Error("Неверные участники второго диалога")
	}

	if first.End.Sub(first.Start) != 5*time.Minute {
		t.Error("Неверная продолжительность первого диалога")
	}
}

// Проверяем границу между диалогами
func TestDialogueGap(t *testing.T) {
	start := time.Unix(1000000, 0)

	tests := []struct {
		gap  time.Duration
		want int
	}{
		{0, 1},
		{DialogueGap - time.Second, 1},
		{DialogueGap, 2},
		{DialogueGap + time.Second, 2},
	}

	for _, test := range tests {
		messages := []behaviorMessage{
			{FromID: "a", Timestamp: start},
			{FromID: "b", Timestamp: start.Add(test.gap)},
		}

		got := splitDialogues(messages)

		if len(got) != test.want {
			t.Errorf("Перерыв %v: получили %d, ожидалось %d",
				test.gap, len(got), test.want)
		}
	}
}

func TestEmptyDialogues(t *testing.T) {
	if len(splitDialogues(nil)) != 0 {
		t.Error("В пустой переписке не должно быть диалогов")
	}
}

func TestAnalyzeDialogues(t *testing.T) {
	start := time.Unix(1000000, 0)

	stats := BehaviorStats{
		Dialogues: []Dialogue{
			{
				Start:    start,
				End:      start.Add(10 * time.Minute),
				Messages: 10,
				HasReply: true,
			},
			{
				Start:    start.Add(5 * time.Hour),
				End:      start.Add(6 * time.Hour),
				Messages: 5,
				HasReply: true,
			},
			{
				Start:    start.Add(12 * time.Hour),
				End:      start.Add(12 * time.Hour),
				Messages: 1,
			},
		},
	}

	stats.analyzeDialogues()

	if stats.Unanswered != 1 {
		t.Error("Ожидался один диалог без ответа")
	}

	if stats.AverageLength != 16.0/3.0 {
		t.Error("Неверное среднее количество сообщений")
	}

	if stats.MedianLength != 5 {
		t.Error("Неверная медиана количества сообщений")
	}

	if stats.Longest.Duration() != time.Hour {
		t.Error("Неверный самый продолжительный диалог")
	}

	if stats.MostActive.Messages != 10 {
		t.Error("Неверный самый активный диалог")
	}

	if stats.MedianDuration != 10*time.Minute {
		t.Error("Неверная медианная продолжительность")
	}

	if stats.AverageDuration != 1400*time.Second {
		t.Error("Неверная средняя продолжительность")
	}
}

// Несколько сообщений одного участника без ответа
func TestUnansweredDialogue(t *testing.T) {
	start := time.Unix(1000000, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "a", Timestamp: start.Add(time.Minute)},
		{FromID: "a", Timestamp: start.Add(2 * time.Minute)},
	}

	dialogues := splitDialogues(messages)

	if len(dialogues) != 1 || dialogues[0].HasReply {
		t.Error("Диалог должен считаться оставшимся без ответа")
	}
}

// Проверяем ответ в середине диалога
func TestDialogueHasReply(t *testing.T) {
	start := time.Unix(1000000, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "b", Timestamp: start.Add(time.Minute)},
		{FromID: "a", Timestamp: start.Add(2 * time.Minute)},
	}

	dialogues := splitDialogues(messages)

	if len(dialogues) != 1 || !dialogues[0].HasReply {
		t.Error("Ответ другого участника не обнаружен")
	}
}

func TestUserBehavior(t *testing.T) {
	stats := BehaviorStats{
		Dialogues: []Dialogue{
			{
				FirstID:  "a",
				LastID:   "b",
				Messages: 2,
				HasReply: true,
			},
			{
				FirstID:  "a",
				LastID:   "a",
				Messages: 1,
			},
			{
				FirstID:  "b",
				LastID:   "a",
				Messages: 5,
				HasReply: true,
			},
		},
	}

	stats.analyzeDialogues()

	a := stats.Users["a"]
	b := stats.Users["b"]

	if a == nil || b == nil {
		t.Fatal("Нет статистики участников")
	}

	if a.Started != 2 || a.Finished != 2 || a.Unanswered != 1 {
		t.Errorf("a: %+v", a)
	}

	if b.Started != 1 || b.Finished != 1 || b.Unanswered != 0 {
		t.Errorf("b: %+v", b)
	}
}

func TestBehaviorTotals(t *testing.T) {
	stats := BehaviorStats{
		Dialogues: []Dialogue{
			{FirstID: "a", LastID: "b", Messages: 2, HasReply: true},
			{FirstID: "b", LastID: "b", Messages: 1},
			{FirstID: "c", LastID: "a", Messages: 3, HasReply: true},
			{FirstID: "a", LastID: "a", Messages: 2},
		},
	}

	stats.analyzeDialogues()

	started := 0
	finished := 0
	unanswered := 0

	for _, user := range stats.Users {
		started += user.Started
		finished += user.Finished
		unanswered += user.Unanswered
	}

	if started != len(stats.Dialogues) {
		t.Errorf("Начато диалогов: %d", started)
	}

	if finished != len(stats.Dialogues) {
		t.Errorf("Завершено диалогов: %d", finished)
	}

	if unanswered != stats.Unanswered {
		t.Errorf("Без ответа: %d", unanswered)
	}
}

func TestBehaviorMessages(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{
				ID:       3,
				Type:     "message",
				FromID:   "a",
				DateUnix: "300",
			},
			{
				ID:       1,
				Type:     "message",
				FromID:   "b",
				DateUnix: "100",
			},
			{
				ID:       2,
				Type:     "message",
				FromID:   "a",
				DateUnix: "200",
			},
			{
				ID:       4,
				Type:     "service",
				DateUnix: "400",
			},
			{
				ID:       5,
				Type:     "message",
				DateUnix: "invalid",
			},
		},
	}

	messages := behaviorMessages(chat)

	if len(messages) != 3 {
		t.Fatalf("Получено сообщений: %d", len(messages))
	}

	for i, msg := range messages {
		if msg.ID != i+1 {
			t.Errorf("Нарушена сортировка: %d", msg.ID)
		}
	}
}

func TestBehaviorStableOrder(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{ID: 8, Type: "message", DateUnix: "100"},
			{ID: 3, Type: "message", DateUnix: "100"},
			{ID: 5, Type: "message", DateUnix: "100"},
		},
	}

	messages := behaviorMessages(chat)

	if len(messages) != 3 {
		t.Fatal("Потеряны сообщения")
	}

	if messages[0].ID != 8 ||
		messages[1].ID != 3 ||
		messages[2].ID != 5 {
		t.Error("Изменился порядок сообщений с одинаковым временем")
	}
}

func TestCalculateBehavior(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{Type: "message", FromID: "a", DateUnix: "100"},
			{Type: "message", FromID: "a", DateUnix: "105"},
			{Type: "message", FromID: "b", DateUnix: "115"},
			{Type: "message", FromID: "a", DateUnix: "135"},
			{Type: "message", FromID: "b", DateUnix: "20000"},
		},
	}

	stats := CalculateBehavior(chat)

	if len(stats.Dialogues) != 2 {
		t.Fatalf("Диалогов: %d", len(stats.Dialogues))
	}

	if stats.Unanswered != 1 {
		t.Errorf("Без ответа: %d", stats.Unanswered)
	}

	a := stats.Users["a"]
	b := stats.Users["b"]

	if a == nil || b == nil {
		t.Fatal("Нет статистики участников")
	}

	if a.Started != 1 || b.Started != 1 {
		t.Error("Ошибка подсчёта инициативности")
	}

	if a.Responses.Median != 20 {
		t.Error("Неверное время ответа a")
	}

	if b.Responses.Median != 10 {
		t.Error("Неверное время ответа b")
	}

	if a.Runs.Longest != 2 {
		t.Error("Неверная максимальная серия")
	}

	if stats.MostActive.Messages != 4 {
		t.Error("Неверный самый активный диалог")
	}
}

func TestCalculateBehaviorEmpty(t *testing.T) {
	stats := CalculateBehavior(model.Chat{})

	if len(stats.Dialogues) != 0 {
		t.Error("Обнаружены диалоги в пустом чате")
	}

	if len(stats.Users) != 0 {
		t.Error("Обнаружены участники в пустом чате")
	}
}

func TestBehaviorConsistency(t *testing.T) {
	chat := model.Chat{
		Messages: []model.Message{
			{Type: "message", FromID: "a", DateUnix: "100"},
			{Type: "message", FromID: "a", DateUnix: "101"},
			{Type: "message", FromID: "b", DateUnix: "110"},
			{Type: "message", FromID: "c", DateUnix: "120"},
			{Type: "message", FromID: "c", DateUnix: "130"},
			{Type: "message", FromID: "a", DateUnix: "20000"},
			{Type: "message", FromID: "b", DateUnix: "20010"},
		},
	}

	stats := CalculateBehavior(chat)

	runs := 0
	responses := 0
	messages := 0

	for _, user := range stats.Users {
		runs += len(user.Runs.Lengths)
		responses += len(user.Responses.Times)

		for _, length := range user.Runs.Lengths {
			messages += length
		}
	}

	if runs != len(stats.Dialogues)+responses {
		t.Error("Количество серий не сходится")
	}

	if messages != len(chat.Messages) {
		t.Error("При анализе потеряны сообщения")
	}
}
