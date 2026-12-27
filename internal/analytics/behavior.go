package analytics

import (
	"slices"
	"strconv"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

// После трёх часов молчания начинается новый диалог
const DialogueGap = 3 * time.Hour

// Подготавливаем сообщения в хронологическом порядке
func behaviorMessages(chat model.Chat) []behaviorMessage {
	messages := make([]behaviorMessage, 0, len(chat.Messages))

	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}

		// Telegram хранит Unix-время в виде строки
		seconds, err := strconv.ParseInt(msg.DateUnix, 10, 64)
		if err != nil {
			continue
		}

		messages = append(messages, behaviorMessage{
			ID:        msg.ID,
			FromID:    msg.FromID,
			ReplyToID: msg.ReplyToID,
			Timestamp: time.Unix(seconds, 0).UTC(),
		})
	}

	// Сохраняем исходный порядок сообщений
	// с одинаковым временем отправки
	slices.SortStableFunc(messages, func(a, b behaviorMessage) int {
		return a.Timestamp.Compare(b.Timestamp)
	})

	return messages
}

// Разделяем переписку на отдельные диалоги
func splitDialogues(messages []behaviorMessage) []Dialogue {
	var dialogues []Dialogue

	for _, msg := range messages {
		// Первый диалог или длительный перерыв
		if len(dialogues) == 0 ||
			msg.Timestamp.Sub(dialogues[len(dialogues)-1].End) >= DialogueGap {

			dialogues = append(dialogues, Dialogue{
				Start:    msg.Timestamp,
				End:      msg.Timestamp,
				FirstID:  msg.FromID,
				LastID:   msg.FromID,
				Messages: 1,
			})

			continue
		}

		// Продолжаем текущий диалог
		current := &dialogues[len(dialogues)-1]
		// В разговор вступил другой участник
		if msg.FromID != current.FirstID {
			current.HasReply = true
		}

		current.End = msg.Timestamp
		current.LastID = msg.FromID
		current.Messages++
	}

	return dialogues
}

// Продолжительность диалога
func (d Dialogue) Duration() time.Duration {
	return d.End.Sub(d.Start)
}

// Вычисляем показатели диалогов
func (s *BehaviorStats) analyzeDialogues() {
	count := len(s.Dialogues)
	s.Users = make(map[string]*UserBehavior)

	if count == 0 {
		return
	}

	lengths := make([]int, 0, count)
	durations := make([]int, 0, count)

	totalMessages := 0
	var totalDuration time.Duration

	s.Unanswered = 0
	s.Longest = s.Dialogues[0]
	s.MostActive = s.Dialogues[0]

	for _, dialogue := range s.Dialogues {
		// Кто начал и закончил диалог
		starter := s.user(dialogue.FirstID)
		finisher := s.user(dialogue.LastID)

		starter.Started++
		finisher.Finished++
		duration := dialogue.Duration()

		totalMessages += dialogue.Messages
		totalDuration += duration

		lengths = append(lengths, dialogue.Messages)
		durations = append(durations, int(duration/time.Second))

		if !dialogue.HasReply {
			s.Unanswered++
			starter.Unanswered++
		}

		// Самый продолжительный диалог
		if duration > s.Longest.Duration() {
			s.Longest = dialogue
		}

		// Самый активный диалог
		if dialogue.Messages > s.MostActive.Messages {
			s.MostActive = dialogue
		}
	}

	s.AverageLength = float64(totalMessages) / float64(count)
	s.MedianLength = Median(lengths)

	s.AverageDuration = totalDuration / time.Duration(count)
	s.MedianDuration = time.Duration(
		Median(durations) * float64(time.Second),
	)
}

// Собираем поведенческую статистику переписки
func CalculateBehavior(chat model.Chat) BehaviorStats {
	var stats BehaviorStats

	messages := behaviorMessages(chat)

	stats.Dialogues = splitDialogues(messages)
	stats.analyzeDialogues()
	stats.analyzeResponses(messages)
	stats.analyzeRuns(messages)
	stats.analyzeReplies(messages)

	return stats
}

// Получаем статистику участника
func (s *BehaviorStats) user(id string) *UserBehavior {
	user, ok := s.Users[id]

	if !ok {
		user = &UserBehavior{}
		s.Users[id] = user
	}

	return user
}

// Считаем диалоги, в которых участник написал хотя бы одно сообщение
func (s BehaviorStats) DialogueCount(chat model.Chat, id string) int {
	if id == "" {
		return len(s.Dialogues)
	}
	count, index := 0, 0
	for _, msg := range behaviorMessages(chat) {
		if msg.FromID != id {
			continue
		}
		for index < len(s.Dialogues) && msg.Timestamp.After(s.Dialogues[index].End) {
			index++
		}
		if index < len(s.Dialogues) && !msg.Timestamp.Before(s.Dialogues[index].Start) {
			count++
			index++
		}
	}
	return count
}
