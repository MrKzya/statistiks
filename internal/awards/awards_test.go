package awards

import (
	"slices"
	"testing"

	"github.com/MrKzya/statistiks/internal/analytics"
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
	stats := analytics.Stats{
		Users: map[string]*analytics.UserStats{
			"a": {
				ID: "a",
				Counters: analytics.Counters{
					Messages: 200,
					Photos:   10,
				},
			},
			"b": {
				ID: "b",
				Counters: analytics.Counters{
					Messages: 150,
					Photos:   20,
				},
			},
		},
	}

	awards := Calculate(stats, analytics.Activity{}, analytics.BehaviorStats{})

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
	stats := analytics.Stats{
		Users: map[string]*analytics.UserStats{
			"a": {ID: "a"},
			"b": {ID: "b"},
		},
	}

	behavior := analytics.BehaviorStats{
		Users: map[string]*analytics.UserBehavior{
			"a": {
				Responses: analytics.ResponseStats{
					Times:  make([]int, 3),
					Median: 0,
				},
			},
			"b": {
				Responses: analytics.ResponseStats{
					Times:  make([]int, 100),
					Median: 15,
				},
			},
		},
	}

	awards := Calculate(stats, analytics.Activity{}, behavior)

	if len(awards) != 1 {
		t.Fatalf("Количество номинаций: %d", len(awards))
	}

	if awards[0].Title != "⚡ Молния" ||
		awards[0].Value != 15 {
		t.Error("Не работает минимальная выборка")
	}
}

func TestEmptyAwards(t *testing.T) {
	awards := Calculate(analytics.Stats{}, analytics.Activity{}, analytics.BehaviorStats{})

	if len(awards) != 0 {
		t.Error("Выданы номинации для пустого чата")
	}
}

func TestBestPairs(t *testing.T) {
	items := []analytics.Interaction{
		{Pair: analytics.UserPair{First: "a", Second: "b"}, Replies: 10},
		{Pair: analytics.UserPair{First: "a", Second: "c"}, Reactions: 20},
		{Pair: analytics.UserPair{First: "b", Second: "c"}, Replies: 15, Reactions: 5},
		{Pair: analytics.UserPair{First: "a", Second: "d"}},
	}

	winners := BestPairs(items)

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
	if len(BestPairs(nil)) != 0 {
		t.Error("Найдены пары в пустом чате")
	}
}

func TestAwardRanking(t *testing.T) {
	awards := []Award{
		{Winners: []string{"a"}},
		{Winners: []string{"a", "b"}},
		{Winners: []string{"c"}},
	}

	pairs := []analytics.Interaction{
		{Pair: analytics.UserPair{First: "a", Second: "b"}, Replies: 10},
		{Pair: analytics.UserPair{First: "a", Second: "c"}, Replies: 10},
	}

	ranking := Ranking(awards, pairs)

	want := []analytics.Frequency{
		{Value: "a", Count: 3},
		{Value: "b", Count: 2},
		{Value: "c", Count: 2},
	}

	if !slices.Equal(ranking, want) {
		t.Errorf("Рейтинг: %+v", ranking)
	}
}

func TestEmptyAwardRanking(t *testing.T) {
	if len(Ranking(nil, nil)) != 0 {
		t.Error("Найден рейтинг в пустом чате")
	}
}

func TestPersonalAwardTie(t *testing.T) {
	stats := analytics.Stats{
		Users: map[string]*analytics.UserStats{
			"a": {ID: "a", Text: analytics.TextStats{Messages: 100, Characters: 1500}},
			"b": {ID: "b", Text: analytics.TextStats{Messages: 120, Characters: 1800}},
			"":  {},
		},
		SentReactions: map[string]*analytics.SentReactionStats{"b": {Count: 3}},
	}
	all := Calculate(stats, analytics.Activity{}, analytics.BehaviorStats{})
	personal := ForUser(all, "a")
	if len(personal) != 1 || personal[0].Title != "📚 Философ" || personal[0].Value != 15 ||
		!slices.Equal(personal[0].Winners, []string{"a"}) {
		t.Fatalf("Неверный результат при ничьей: %+v", personal)
	}
	if len(all) != 2 || !slices.Equal(all[0].Winners, []string{"a", "b"}) {
		t.Fatal("Отбор изменил общий список победителей")
	}
}
