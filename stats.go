package main

// обновление счетчиков на основе одного сообщения
func (c *Counters) add(msg Message) {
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
func calculateStats(chat Chat) Stats {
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
				Name: msg.From,
			}

			stats.Users[msg.FromID] = user
		}

		stats.add(msg)
		user.add(msg)
	}

	return stats
}
