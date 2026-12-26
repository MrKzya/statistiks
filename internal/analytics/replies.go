package analytics

import "time"

// Считаем явные ответы на сообщения
func (s *BehaviorStats) analyzeReplies(messages []behaviorMessage) {
	index := make(map[int]behaviorMessage, len(messages))

	// Индексируем сообщения по ID
	for _, msg := range messages {
		index[msg.ID] = msg
	}

	for _, msg := range messages {
		if msg.ReplyToID == 0 || msg.FromID == "" {
			continue
		}

		sender := s.user(msg.FromID)
		sender.Replies.Sent++

		original, ok := index[msg.ReplyToID]

		// Исходное сообщение отсутствует в выборке
		if !ok || original.FromID == "" {
			sender.Replies.Missing++
			continue
		}

		// Ответ на собственное сообщение
		if original.FromID == msg.FromID {
			sender.Replies.Self++
			continue
		}

		recipient := s.user(original.FromID)
		recipient.Replies.Received++

		if sender.Replies.Recipients == nil {
			sender.Replies.Recipients = make(map[string]int)
		}

		sender.Replies.Recipients[original.FromID]++

		// Время с момента отправки исходного сообщения
		gap := msg.Timestamp.Sub(original.Timestamp)

		if gap >= 0 {
			sender.Replies.Times.add(int(gap / time.Second))
		}
	}

	for _, user := range s.Users {
		user.Replies.Times.calculate()
	}
}
