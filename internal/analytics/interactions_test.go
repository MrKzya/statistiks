package analytics

import "testing"

func TestMakePair(t *testing.T) {
	a := makePair("a", "b")
	b := makePair("b", "a")

	if a != b {
		t.Error("Порядок участников изменяет пару")
	}

	if a.First != "a" || a.Second != "b" {
		t.Error("Неверный порядок ID")
	}
}

func TestInteractionTotal(t *testing.T) {
	item := Interaction{
		Replies:   15,
		Reactions: 8,
	}

	if item.Total() != 23 {
		t.Errorf("Всего взаимодействий: %d", item.Total())
	}
}

func TestCalculateInteractions(t *testing.T) {
	stats := Stats{
		SentReactions: map[string]*SentReactionStats{
			"a": {
				Recipients: map[string]int{
					"b": 5,
					"a": 20,
				},
			},
			"b": {
				Recipients: map[string]int{
					"a": 3,
				},
			},
		},
	}

	behavior := BehaviorStats{
		Users: map[string]*UserBehavior{
			"a": {
				Replies: ReplyStats{
					Recipients: map[string]int{
						"b": 10,
						"a": 50,
					},
				},
			},
			"b": {
				Replies: ReplyStats{
					Recipients: map[string]int{
						"a": 7,
					},
				},
			},
		},
	}

	items := CalculateInteractions(stats, behavior)

	if len(items) != 1 {
		t.Fatalf("Количество пар: %d", len(items))
	}

	item := items[0]

	if item.Replies != 17 {
		t.Errorf("Ответов: %d", item.Replies)
	}

	if item.Reactions != 8 {
		t.Errorf("Реакций: %d", item.Reactions)
	}

	if item.Total() != 25 {
		t.Errorf("Всего: %d", item.Total())
	}
}

func TestInteractionSorting(t *testing.T) {
	stats := Stats{
		SentReactions: map[string]*SentReactionStats{
			"a": {
				Recipients: map[string]int{
					"b": 5,
					"c": 5,
					"d": 10,
				},
			},
			"b": {
				Recipients: map[string]int{
					"c": 5,
				},
			},
		},
	}

	items := CalculateInteractions(stats, BehaviorStats{})

	want := []UserPair{
		{"a", "d"},
		{"a", "b"},
		{"a", "c"},
		{"b", "c"},
	}

	if len(items) != len(want) {
		t.Fatalf("Количество пар: %d", len(items))
	}

	for i, pair := range want {
		if items[i].Pair != pair {
			t.Errorf("Позиция %d: %+v", i, items[i].Pair)
		}
	}
}

func TestEmptyInteractions(t *testing.T) {
	items := CalculateInteractions(Stats{}, BehaviorStats{})

	if len(items) != 0 {
		t.Error("Обнаружены взаимодействия в пустом чате")
	}
}

func TestUserInteractions(t *testing.T) {
	items := []Interaction{
		{Pair: makePair("a", "b"), Replies: 4},
		{Pair: makePair("b", "c"), Reactions: 3},
		{Pair: makePair("a", "d"), Replies: 2},
	}
	got := UserInteractions(items, "b")
	if len(got) != 2 || got[0] != items[0] || got[1] != items[1] {
		t.Fatalf("Неверные пары или порядок: %+v", got)
	}
	replies, reactions := InteractionTotals(got)
	if replies != 4 || reactions != 3 {
		t.Errorf("Суммы по выбранным парам: %d и %d", replies, reactions)
	}
}
