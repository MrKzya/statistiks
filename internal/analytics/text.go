package analytics

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/MrKzya/statistiks/internal/model"
)

// Извлекаем текст сообщения Telegram
func extractText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}

	// Обычное текстовое сообщение
	if raw[0] == '"' {
		var text string

		if err := json.Unmarshal(raw, &text); err != nil {
			return ""
		}

		return text
	}

	// Сообщение с форматированием
	var parts []json.RawMessage

	if err := json.Unmarshal(raw, &parts); err != nil {
		return ""
	}

	var result strings.Builder

	for _, part := range parts {
		// Обычная часть текста
		if part[0] == '"' {
			var text string

			if err := json.Unmarshal(part, &text); err == nil {
				result.WriteString(text)
			}

			continue
		}

		// Форматированная часть текста
		var entity struct {
			Text string `json:"text"`
		}

		if err := json.Unmarshal(part, &entity); err == nil {
			result.WriteString(entity.Text)
		}
	}

	return result.String()
}

// Разбиваем текст на слова
var wordPattern = regexp.MustCompile(
	`[\p{L}\p{N}]+(?:[-‐‑][\p{L}\p{N}]+)*`,
)

func splitWords(text string) []string {
	return wordPattern.FindAllString(text, -1)
}

// Анализ одного текстового сообщения
func analyzeText(text, clean string) (TextStats, []string) {
	var stats TextStats

	if strings.TrimSpace(text) == "" {
		return stats, nil
	}

	stats.Messages = 1
	// Слова считаем только в очищенном тексте
	words := splitWords(clean)
	stats.Words = len(words)

	if len(words) == 1 {
		stats.SingleWord = 1
	}

	// Подсчет символов Unicode
	for _, r := range text {
		stats.Characters++

		if !unicode.IsSpace(r) {
			stats.CharactersNoSpace++
		}
	}

	stats.LongestMessage = stats.Characters

	return stats, words
}

// Добавляем результаты анализа одного сообщения
func (s *TextStats) add(other TextStats) {
	if other.Messages == 0 {
		return
	}

	s.Messages += other.Messages
	s.Words += other.Words
	s.Characters += other.Characters
	s.CharactersNoSpace += other.CharactersNoSpace
	s.SingleWord += other.SingleWord
	// Сохраняем длину для вычисления медианы
	s.Lengths = append(s.Lengths, other.Characters)

	// Обновляем рекорд длины
	if other.LongestMessage > s.LongestMessage {
		s.LongestMessage = other.LongestMessage
		s.LongestDate = other.LongestDate
	}
}

// Медианная длина сообщения
func Median(values []int) float64 {
	if len(values) == 0 {
		return 0
	}

	// Копируем слайс перед сортировкой
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	middle := len(sorted) / 2

	// Нечетное количество элементов
	if len(sorted)%2 != 0 {
		return float64(sorted[middle])
	}

	// Четное количество элементов
	return (float64(sorted[middle-1]) +
		float64(sorted[middle])) / 2
}

func normalizeText(text string) string {
	text = strings.ToLower(text)
	text = strings.ReplaceAll(text, "ё", "е")

	return text
}

// Берём разметку из text, если отдельного списка нет
func messageEntities(msg model.Message) []model.TextEntity {
	if len(msg.TextEntities) > 0 {
		return msg.TextEntities
	}

	var parts []json.RawMessage

	if len(msg.Text) == 0 || msg.Text[0] != '[' ||
		json.Unmarshal(msg.Text, &parts) != nil {
		return nil
	}

	entities := make([]model.TextEntity, 0, len(parts))

	for _, part := range parts {
		var e model.TextEntity

		if part[0] == '"' {
			e.Type = "plain"

			if json.Unmarshal(part, &e.Text) != nil {
				return nil
			}
		} else if json.Unmarshal(part, &e) != nil {
			return nil
		}

		entities = append(entities, e)
	}

	return entities
}
