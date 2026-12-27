package analytics

import (
	"slices"
	"time"
)

// Добавляем время ответа в секундах
func (s *ResponseStats) add(seconds int) {
	s.Times = append(s.Times, seconds)

	switch {
	case seconds < 10:
		s.Buckets[0]++
	case seconds < 30:
		s.Buckets[1]++
	case seconds < 60:
		s.Buckets[2]++
	case seconds < 300:
		s.Buckets[3]++
	case seconds < 1800:
		s.Buckets[4]++
	default:
		s.Buckets[5]++
	}
}

// Вычисляем показатели скорости ответа
func (s *ResponseStats) calculate() {
	if len(s.Times) == 0 {
		return
	}

	total := int64(0)

	for _, seconds := range s.Times {
		total += int64(seconds)
	}

	s.Average = float64(total) / float64(len(s.Times))
	s.Median = Median(s.Times)
	s.Fastest = slices.Min(s.Times)
	s.Slowest = slices.Max(s.Times)
}

// Считаем время между сообщениями разных участников
func (s *BehaviorStats) analyzeResponses(messages []behaviorMessage) {
	for i := 1; i < len(messages); i++ {
		prev := messages[i-1]
		curr := messages[i]

		if prev.FromID == curr.FromID {
			continue
		}

		if prev.FromID == "" || curr.FromID == "" {
			continue
		}

		gap := curr.Timestamp.Sub(prev.Timestamp)

		if gap < 0 || gap >= DialogueGap {
			continue
		}

		seconds := int(gap / time.Second)

		s.user(curr.FromID).Responses.add(seconds)
	}

	for _, user := range s.Users {
		user.Responses.calculate()
	}
}

// Для всего чата считаем медиану по ответам, а не по медианам участников
func (s BehaviorStats) Totals(id string) (int, ResponseStats) {
	var replies int
	var responses ResponseStats
	for key, user := range s.Users {
		if id != "" && key != id {
			continue
		}
		replies += user.Replies.Sent
		responses.Times = append(responses.Times, user.Responses.Times...)
	}
	responses.calculate()
	return replies, responses
}
