package analytics

import (
	"cmp"
	"slices"
)

// Упорядочиваем ID участников
func makePair(a, b string) UserPair {
	if a > b {
		a, b = b, a
	}

	return UserPair{
		First:  a,
		Second: b,
	}
}

// Общее количество взаимодействий
func (i Interaction) Total() int {
	return i.Replies + i.Reactions
}

// Собираем взаимодействия между участниками
func CalculateInteractions(stats Stats, behavior BehaviorStats) []Interaction {
	pairs := make(map[UserPair]*Interaction)

	// Получаем или создаём пару
	getPair := func(a, b string) *Interaction {
		key := makePair(a, b)

		if pairs[key] == nil {
			pairs[key] = &Interaction{Pair: key}
		}

		return pairs[key]
	}

	// Ответы на сообщения
	for sender, user := range behavior.Users {
		for recipient, count := range user.Replies.Recipients {
			if sender == recipient || sender == "" || recipient == "" {
				continue
			}

			getPair(sender, recipient).Replies += count
		}
	}

	// Реакции на сообщения
	for sender, reactions := range stats.SentReactions {
		for recipient, count := range reactions.Recipients {
			if sender == recipient || sender == "" || recipient == "" {
				continue
			}

			getPair(sender, recipient).Reactions += count
		}
	}

	result := make([]Interaction, 0, len(pairs))

	for _, interaction := range pairs {
		result = append(result, *interaction)
	}

	// Сначала самые активные пары
	slices.SortFunc(result, func(a, b Interaction) int {
		if c := cmp.Compare(b.Total(), a.Total()); c != 0 {
			return c
		}

		if c := cmp.Compare(a.Pair.First, b.Pair.First); c != 0 {
			return c
		}

		return cmp.Compare(a.Pair.Second, b.Pair.Second)
	})

	return result
}

// Оставляем пары с выбранным участником
func UserInteractions(items []Interaction, id string) []Interaction {
	var result []Interaction
	for _, item := range items {
		if item.Pair.First == id || item.Pair.Second == id {
			result = append(result, item)
		}
	}
	return result
}

// Суммы ответов и реакций по всем выбранным парам
func InteractionTotals(items []Interaction) (int, int) {
	replies, reactions := 0, 0
	for _, item := range items {
		replies += item.Replies
		reactions += item.Reactions
	}
	return replies, reactions
}
