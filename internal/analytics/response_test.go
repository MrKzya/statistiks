package analytics

import (
	"testing"
	"time"
)

func TestResponseStats(t *testing.T) {
	var stats ResponseStats

	for _, seconds := range []int{5, 15, 30, 60, 300, 1800} {
		stats.add(seconds)
	}

	stats.calculate()

	if stats.Fastest != 5 {
		t.Errorf("Минимум: %d", stats.Fastest)
	}

	if stats.Slowest != 1800 {
		t.Errorf("Максимум: %d", stats.Slowest)
	}

	if stats.Median != 45 {
		t.Errorf("Медиана: %f", stats.Median)
	}

	if stats.Buckets != [6]int{1, 1, 1, 1, 1, 1} {
		t.Errorf("Интервалы: %v", stats.Buckets)
	}
}

func TestEmptyResponses(t *testing.T) {
	var stats ResponseStats

	stats.calculate()

	if stats.Average != 0 || stats.Median != 0 {
		t.Error("Ошибка обработки пустой статистики")
	}
}

func TestAnalyzeResponses(t *testing.T) {
	start := time.Unix(0, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "a", Timestamp: start.Add(5 * time.Second)},
		{FromID: "b", Timestamp: start.Add(15 * time.Second)},
		{FromID: "b", Timestamp: start.Add(18 * time.Second)},
		{FromID: "a", Timestamp: start.Add(30 * time.Second)},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeResponses(messages)

	if stats.Users["a"].Responses.Median != 12 {
		t.Error("Неверное время ответа a")
	}

	if stats.Users["b"].Responses.Median != 10 {
		t.Error("Неверное время ответа b")
	}
}

func TestResponseGap(t *testing.T) {
	start := time.Unix(0, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "b", Timestamp: start.Add(DialogueGap)},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeResponses(messages)

	if len(stats.Users) != 0 {
		t.Error("Перерыв между диалогами посчитан ответом")
	}
}
