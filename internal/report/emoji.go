package report

import (
	"unicode/utf8"

	"github.com/forPelevin/gomoji"

	"github.com/MrKzya/statistiks/internal/analytics"
)

// Форматируем только подписи готового рейтинга, сохраняя частоты и порядок.
func EmojiRanking(counts map[string]int, limit int) []analytics.Frequency {
	items := analytics.TopFrequency(counts, limit)
	for i, item := range items {
		items[i].Value = formatEmoji(item.Value)
	}
	return items
}

func formatEmoji(value string) string {
	// Составные эмодзи и символы с селектором оставляем как есть.
	if utf8.RuneCountInString(value) != 1 {
		return value
	}

	// Для чашки в gomoji есть только запись без селектора.
	variant := value + "\uFE0F"
	if _, err := gomoji.GetInfo(variant); err == nil || value == "☕" {
		return variant
	}
	return value
}
