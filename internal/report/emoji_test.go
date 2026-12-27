package report

import (
	"maps"
	"testing"
)

func TestFormatEmoji(t *testing.T) {
	for _, r := range "❤☀☺✈❄⚠☕✔" {
		want := string(r) + "\uFE0F"
		for _, input := range []string{string(r), want} {
			if got := formatEmoji(input); got != want {
				t.Errorf("%+q: получили %+q, ожидали %+q", input, got, want)
			}
		}
	}
	for _, input := range []string{
		"", "А", "7", "Привет ❤", "❤\uFE0E", "❤❤", "😀", "👍🏽", "👩🏿‍💻",
		"🇷🇺", "🇯🇵", "👨‍👩‍👧‍👦", "❤️‍🔥", "❤️‍🩹", "🏳️‍🌈", "1️⃣", "👩‍❤️‍👩",
	} {
		if got := formatEmoji(input); got != input {
			t.Errorf("Изменена последовательность %+q → %+q", input, got)
		}
	}
}

func TestEmojiRankingPreservesCounts(t *testing.T) {
	counts := map[string]int{"❤": 3, "❤️": 2, "☀": 1}
	before := maps.Clone(counts)
	items := EmojiRanking(counts, 2)
	if !maps.Equal(counts, before) || len(items) != 2 ||
		items[0].Value != "❤️" || items[0].Count != 3 ||
		items[1].Value != "❤️" || items[1].Count != 2 {
		t.Fatalf("Изменились частоты, порядок или ограничение рейтинга: %v, %v", counts, items)
	}
}
