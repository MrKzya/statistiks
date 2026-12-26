package analytics

import (
	"slices"
	"testing"
	"time"
)

func TestMessageRuns(t *testing.T) {
	start := time.Unix(0, 0)

	authors := []string{
		"a", "a", "a",
		"b", "b",
		"a",
		"c", "c", "c", "c",
	}

	var messages []behaviorMessage

	for i, author := range authors {
		messages = append(messages, behaviorMessage{
			FromID:    author,
			Timestamp: start.Add(time.Duration(i) * time.Second),
		})
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeRuns(messages)

	if !slices.Equal(stats.Users["a"].Runs.Lengths, []int{3, 1}) {
		t.Error("Неверные серии участника a")
	}

	if !slices.Equal(stats.Users["b"].Runs.Lengths, []int{2}) {
		t.Error("Неверные серии участника b")
	}

	if !slices.Equal(stats.Users["c"].Runs.Lengths, []int{4}) {
		t.Error("Потеряна последняя серия")
	}
}

func TestRunStats(t *testing.T) {
	var stats MessageRunStats

	start := time.Unix(0, 0)

	for _, length := range []int{1, 2, 3, 5, 9} {
		stats.add(length, start)
	}

	stats.calculate()

	if stats.Average != 4 {
		t.Errorf("Среднее: %f", stats.Average)
	}

	if stats.Median != 3 {
		t.Errorf("Медиана: %f", stats.Median)
	}

	if stats.Longest != 9 {
		t.Errorf("Максимум: %d", stats.Longest)
	}

	if stats.Singles != 1 {
		t.Errorf("Одиночных: %d", stats.Singles)
	}

	if stats.FivePlus != 2 {
		t.Errorf("Длинных серий: %d", stats.FivePlus)
	}
}

func TestRunGap(t *testing.T) {
	start := time.Unix(0, 0)

	messages := []behaviorMessage{
		{FromID: "a", Timestamp: start},
		{FromID: "a", Timestamp: start.Add(DialogueGap)},
	}

	stats := BehaviorStats{
		Users: make(map[string]*UserBehavior),
	}

	stats.analyzeRuns(messages)

	if !slices.Equal(stats.Users["a"].Runs.Lengths, []int{1, 1}) {
		t.Error("Серия пересекла границу диалога")
	}
}

func TestEmptyRuns(t *testing.T) {
	var stats BehaviorStats
	stats.analyzeRuns(nil)

	var runs MessageRunStats
	runs.calculate()

	if runs.Average != 0 || runs.Median != 0 {
		t.Error("Неверная статистика пустой серии")
	}
}
