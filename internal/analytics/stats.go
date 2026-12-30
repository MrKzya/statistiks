package analytics

import (
	"cmp"
	"slices"

	"github.com/MrKzya/statistiks/internal/model"
)

// обновление счетчиков на основе одного сообщения
func (c *Counters) add(msg model.Message) {
	c.Messages++
	c.Bytes += msg.PhotoFileSize + msg.FileSize

	switch msg.MediaType {
	case "sticker":
		c.Stickers++

	case "video_file":
		c.Videos++

	case "video_message":
		c.Circles++
		c.CircleSeconds += msg.Duration

	case "voice_message":
		c.Voice++
		c.VoiceSeconds += msg.Duration

	case "audio_file":
		c.Audio++

	case "animation":
		c.Animations++

	case "":
		if msg.Photo != "" {
			c.Photos++
		} else if msg.File != "" {
			c.Documents++
		}

	default:
		c.Other++
	}
}

// Функция подсчета статистики
func CalculateStats(chat model.Chat) Stats {
	return calculateStats(chat, true)
}

// Для списков и краткой информации разбор текста не нужен
func CountMessages(chat model.Chat) Stats { return calculateStats(chat, false) }

func calculateStats(chat model.Chat, details bool) Stats {
	var stats Stats

	// Словарь участников
	stats.Users = make(map[string]*UserStats)

	// перебор сообщений
	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}

		user, exists := stats.Users[msg.FromID]

		// Если чатерса нет, то создаем его
		if !exists {
			user = &UserStats{
				ID:   msg.FromID,
				Name: msg.From,
			}

			stats.Users[msg.FromID] = user
		}

		stats.add(msg)
		user.add(msg)
		if !details {
			continue
		}
		stats.Meta.add(msg)
		stats.Reactions.add(msg.Reactions)
		stats.addSentReactions(msg)

		user.Meta.add(msg)
		user.Reactions.add(msg.Reactions)

		// Анализ текста сообщения
		text := extractText(msg.Text)
		entities := messageEntities(msg)
		clean := cleanText(text, entities)

		textStats, words := analyzeText(text, clean)

		textStats.LongestDate = msg.Date

		// Базовая статистика
		stats.Text.add(textStats)
		user.Text.add(textStats)

		// Частотные словари
		for i := range words {
			words[i] = normalizeText(words[i])
		}

		stats.Text.addWords(words)
		user.Text.addWords(words)
		addEmojis(text, &stats.Text, &user.Text)
		addLinks(entities, &stats.Text.Links, &user.Text.Links)

		// Анализируем стиль сообщения один раз
		style := analyzeStyle(clean, words)

		stats.Text.Style.add(style)
		user.Text.Style.add(style)

		for _, sentence := range splitSentences(clean) {
			sentenceWords := splitWords(normalizeText(sentence))

			addPhrases(sentenceWords, &stats.Text, &user.Text)
		}
	}

	return stats
}

// сортировка участников по кол-ву сообщений
func SortedUsers(stats Stats) []*UserStats {
	return SortedUsersWithMinimum(stats, 0)
}

func SortedUsersWithMinimum(stats Stats, minimum int) []*UserStats {
	// пустой срез с запасом под всех участников
	users := make([]*UserStats, 0, len(stats.Users))

	// Из словаря в срез
	for _, user := range stats.Users {
		if user.Messages >= minimum {
			users = append(users, user)
		}
	}

	// Сортировка по убыванию сообщений
	slices.SortFunc(users, func(a, b *UserStats) int {
		// Сортировка по количеству сообщений
		if a.Messages != b.Messages {
			return cmp.Compare(b.Messages, a.Messages)
		}

		// При равенстве сортируем по ID
		return cmp.Compare(a.ID, b.ID)
	})

	return users
}

// Процент от общего количества
func Percentage(value, total int) float64 {
	if total == 0 {
		return 0
	}

	return float64(value) / float64(total) * 100
}
