package main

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

		stats.TotalMessages++
		user.Messages++

		if msg.Photo != "" {
			stats.TotalPhotos++
			user.Photos++
		}
	}

	return stats
}
