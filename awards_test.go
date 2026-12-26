package main

import (
	"slices"
	"testing"
)

func TestAwardMaximum(t *testing.T) {
	var award Award

	award.consider("a", 10)
	award.consider("b", 30)
	award.consider("c", 20)

	if award.Value != 30 {
		t.Errorf("Результат: %f", award.Value)
	}

	if !slices.Equal(award.Winners, []string{"b"}) {
		t.Errorf("Победители: %v", award.Winners)
	}
}

func TestAwardMinimum(t *testing.T) {
	award := Award{Lower: true}

	award.consider("a", 15)
	award.consider("b", 5)
	award.consider("c", 10)

	if award.Value != 5 {
		t.Errorf("Результат: %f", award.Value)
	}

	if !slices.Equal(award.Winners, []string{"b"}) {
		t.Errorf("Победители: %v", award.Winners)
	}
}

func TestAwardTie(t *testing.T) {
	var award Award

	award.consider("a", 10)
	award.consider("b", 10)
	award.consider("c", 5)

	if !slices.Equal(award.Winners, []string{"a", "b"}) {
		t.Errorf("Победители: %v", award.Winners)
	}
}

func TestAwardNewRecord(t *testing.T) {
	var award Award

	award.consider("a", 10)
	award.consider("b", 10)
	award.consider("c", 20)

	if !slices.Equal(award.Winners, []string{"c"}) {
		t.Error("Предыдущие победители не сброшены")
	}
}

func TestAwardInvalidValues(t *testing.T) {
	var award Award

	award.consider("a", 0)
	award.consider("b", -1)
	award.consider("", 100)

	if len(award.Winners) != 0 {
		t.Error("Учтены некорректные результаты")
	}
}

func TestAwardZeroMinimum(t *testing.T) {
	award := Award{Lower: true}

	award.consider("a", 10)
	award.consider("b", 0)

	if award.Value != 0 ||
		!slices.Equal(award.Winners, []string{"b"}) {
		t.Error("Не учтён нулевой результат")
	}
}

func TestCalculateAwards(t *testing.T) {
	stats := Stats{
		Users: map[string]*UserStats{
			"a": {
				ID: "a",
				Counters: Counters{
					Messages: 200,
					Photos:   10,
				},
			},
			"b": {
				ID: "b",
				Counters: Counters{
					Messages: 150,
					Photos:   20,
				},
			},
		},
	}

	awards := calculateAwards(stats, Activity{}, BehaviorStats{})

	if len(awards) != 2 {
		t.Fatalf("Количество номинаций: %d", len(awards))
	}

	if awards[0].Title != "💬 Болтун" ||
		awards[0].Value != 200 {
		t.Error("Ошибка номинации Болтун")
	}

	if awards[1].Title != "📸 Фотограф" ||
		awards[1].Value != 20 {
		t.Error("Ошибка номинации Фотограф")
	}
}

func TestAwardMinimumSample(t *testing.T) {
	stats := Stats{
		Users: map[string]*UserStats{
			"a": {ID: "a"},
			"b": {ID: "b"},
		},
	}

	behavior := BehaviorStats{
		Users: map[string]*UserBehavior{
			"a": {
				Responses: ResponseStats{
					Times:  make([]int, 3),
					Median: 0,
				},
			},
			"b": {
				Responses: ResponseStats{
					Times:  make([]int, 100),
					Median: 15,
				},
			},
		},
	}

	awards := calculateAwards(stats, Activity{}, behavior)

	if len(awards) != 1 {
		t.Fatalf("Количество номинаций: %d", len(awards))
	}

	if awards[0].Title != "⚡ Молния" ||
		awards[0].Value != 15 {
		t.Error("Не работает минимальная выборка")
	}
}

func TestEmptyAwards(t *testing.T) {
	awards := calculateAwards(Stats{}, Activity{}, BehaviorStats{})

	if len(awards) != 0 {
		t.Error("Выданы номинации для пустого чата")
	}
}

func TestBestPairs(t *testing.T) {
	items := []Interaction{
		{Pair: UserPair{"a", "b"}, Replies: 10},
		{Pair: UserPair{"a", "c"}, Reactions: 20},
		{Pair: UserPair{"b", "c"}, Replies: 15, Reactions: 5},
		{Pair: UserPair{"a", "d"}},
	}

	winners := bestPairs(items)

	if len(winners) != 2 {
		t.Fatalf("Количество победителей: %d", len(winners))
	}

	for _, item := range winners {
		if item.Total() != 20 {
			t.Error("Неверный результат пары")
		}
	}
}

func TestEmptyBestPairs(t *testing.T) {
	if len(bestPairs(nil)) != 0 {
		t.Error("Найдены пары в пустом чате")
	}
}

func TestAwardRanking(t *testing.T) {
	awards := []Award{
		{Winners: []string{"a"}},
		{Winners: []string{"a", "b"}},
		{Winners: []string{"c"}},
	}

	pairs := []Interaction{
		{Pair: UserPair{"a", "b"}, Replies: 10},
		{Pair: UserPair{"a", "c"}, Replies: 10},
	}

	ranking := awardRanking(awards, pairs)

	want := []Frequency{
		{Value: "a", Count: 3},
		{Value: "b", Count: 2},
		{Value: "c", Count: 2},
	}

	if !slices.Equal(ranking, want) {
		t.Errorf("Рейтинг: %+v", ranking)
	}
}

func TestEmptyAwardRanking(t *testing.T) {
	if len(awardRanking(nil, nil)) != 0 {
		t.Error("Найден рейтинг в пустом чате")
	}
}
