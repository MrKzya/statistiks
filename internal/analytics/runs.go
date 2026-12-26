package analytics

import "time"

// Добавляем завершённую серию сообщений
func (s *MessageRunStats) add(length int, start time.Time) {
	s.Lengths = append(s.Lengths, length)

	if length == 1 {
		s.Singles++
	}

	if length >= 5 {
		s.FivePlus++
	}

	if length > s.Longest {
		s.Longest = length
		s.LongestAt = start
	}
}

// Вычисляем среднюю и медианную длину серии
func (s *MessageRunStats) calculate() {
	if len(s.Lengths) == 0 {
		return
	}

	total := 0

	for _, length := range s.Lengths {
		total += length
	}

	s.Average = float64(total) / float64(len(s.Lengths))
	s.Median = Median(s.Lengths)
}

// Находим серии сообщений одного участника
func (s *BehaviorStats) analyzeRuns(messages []behaviorMessage) {
	if len(messages) == 0 {
		return
	}

	author := messages[0].FromID
	start := messages[0].Timestamp
	length := 1

	for i := 1; i < len(messages); i++ {
		prev := messages[i-1]
		curr := messages[i]

		gap := curr.Timestamp.Sub(prev.Timestamp)

		// Смена автора или начало нового диалога
		if curr.FromID != author || gap >= DialogueGap {
			if author != "" {
				s.user(author).Runs.add(length, start)
			}

			author = curr.FromID
			start = curr.Timestamp
			length = 1

			continue
		}

		length++
	}

	// Последняя серия не завершилась сменой автора
	if author != "" {
		s.user(author).Runs.add(length, start)
	}

	for _, user := range s.Users {
		user.Runs.calculate()
	}
}
