package analytics

import "github.com/MrKzya/statistiks/internal/model"

func (s *ReactionStats) add(reactions []model.Reaction) {
	count := 0

	for _, reaction := range reactions {
		if reaction.Emoji == "" || reaction.Count <= 0 {
			continue
		}

		if s.Frequency == nil {
			s.Frequency = make(map[string]int)
		}

		s.Frequency[reaction.Emoji] += reaction.Count

		count += reaction.Count
	}

	if count == 0 {
		return
	}

	s.Count += count
	s.Messages++

	s.Max = max(s.Max, count)
}

func (s *Stats) addSentReactions(msg model.Message) {
	for _, reaction := range msg.Reactions {
		if reaction.Emoji == "" || reaction.Count <= 0 {
			continue
		}

		for _, recent := range reaction.Recent {
			if recent.FromID == "" {
				continue
			}

			if s.SentReactions == nil {
				s.SentReactions = make(map[string]*SentReactionStats)
			}

			user := s.SentReactions[recent.FromID]

			if user == nil {
				user = &SentReactionStats{
					Frequency:  make(map[string]int),
					Recipients: make(map[string]int),
				}

				s.SentReactions[recent.FromID] = user
			}

			user.Count++
			user.Frequency[reaction.Emoji]++

			if msg.FromID != "" {
				user.Recipients[msg.FromID]++
			}
		}
	}
}

func CountSentReactions(stats Stats) int {
	total := 0

	for _, user := range stats.SentReactions {
		total += user.Count
	}

	return total
}
