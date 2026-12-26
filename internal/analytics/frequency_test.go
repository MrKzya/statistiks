package analytics

import (
	"maps"
	"slices"
	"testing"
)

// Проверяем накопление и сортировку частот
func TestWordRanking(t *testing.T) {
	var s TextStats

	s.addWords(nil)
	s.addWords([]string{"кот", "дом", "кот"})
	s.addWords([]string{"лес", "дом", "кот", "сад"})

	f := s.WordFrequency

	want := []Frequency{
		{"кот", 3},
		{"дом", 2},
		{"лес", 1},
		{"сад", 1},
	}

	for _, n := range []int{-1, 0, 3, 4, 20} {
		got := TopFrequency(f, n)

		if !slices.Equal(got, want[:min(max(n, 0), len(want))]) {
			t.Errorf("limit=%d, получили %v", n, got)
		}
	}

	if CountSingles(f) != 2 {
		t.Error("Ожидалось два слова с одним употреблением")
	}

	if CountSingles(nil) != 0 || len(TopFrequency(nil, 5)) != 0 {
		t.Error("Ошибка обработки пустого словаря")
	}
}

// Проверяем фильтрацию стоп-слов и чисел
func TestWordFiltering(t *testing.T) {
	f := map[string]int{
		"и":     7,
		"https": 3,
		"123":   2,
		"ёж":    4,
		"go2":   1,
	}

	original := maps.Clone(f)
	got := FilterWords(f)

	want := map[string]int{
		"ёж":  4,
		"go2": 1,
	}

	if !maps.Equal(got, want) {
		t.Errorf("Получили %v, ожидалось %v", got, want)
	}

	if !maps.Equal(f, original) {
		t.Error("Фильтрация изменила исходный словарь")
	}
}
