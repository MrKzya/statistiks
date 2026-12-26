package analytics

import (
	"cmp"
	"slices"
)

// Подсчет частоты слов
func (s *TextStats) addWords(words []string) {
	if len(words) == 0 {
		return
	}

	if s.WordFrequency == nil {
		s.WordFrequency = make(map[string]int)
	}

	for _, word := range words {
		s.WordFrequency[word]++
	}
}

// Получаем самые популярные элементы
func TopFrequency(frequency map[string]int, limit int) []Frequency {
	if limit <= 0 {
		return nil
	}

	items := make([]Frequency, 0, len(frequency))

	// Преобразуем словарь в слайс
	for value, count := range frequency {
		items = append(items, Frequency{
			Value: value,
			Count: count,
		})
	}

	// Сортируем по убыванию частоты
	slices.SortFunc(items, func(a, b Frequency) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}

		return cmp.Compare(a.Value, b.Value)
	})

	// Ограничиваем количество результатов
	if len(items) > limit {
		items = items[:limit]
	}

	return items
}

// Количество элементов, встретившихся один раз
func CountSingles(frequency map[string]int) int {
	singles := 0

	for _, count := range frequency {
		if count == 1 {
			singles++
		}
	}

	return singles
}
