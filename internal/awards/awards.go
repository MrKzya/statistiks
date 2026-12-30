package awards

import (
	"slices"

	"github.com/MrKzya/statistiks/internal/analytics"
)

// Результат номинации
type Award struct {
	Title   string
	Unit    string
	Winners []string
	Value   float64
	Lower   bool
}

// Обновляем результат номинации
func (a *Award) consider(id string, value float64) {
	if id == "" || value < 0 {
		return
	}

	// Для обычных номинаций пропускаем нулевые результаты
	if value == 0 && !a.Lower {
		return
	}

	better := value > a.Value

	if a.Lower {
		better = value < a.Value
	}

	// Первый участник или новый рекорд
	if len(a.Winners) == 0 || better {
		a.Value = value
		a.Winners = []string{id}
		return
	}

	// Одинаковый результат у нескольких участников
	if value == a.Value {
		a.Winners = append(a.Winners, id)
	}
}

// Рассчитываем персональные номинации
func Calculate(
	stats analytics.Stats,
	activity analytics.Activity,
	behavior analytics.BehaviorStats,
) []Award {
	awards := make(map[string]*Award)
	var order []string

	// Создаём номинацию при первом обращении
	register := func(title, unit string, lower bool) *Award {
		if awards[title] == nil {
			awards[title] = &Award{
				Title: title,
				Unit:  unit,
				Lower: lower,
			}

			order = append(order, title)
		}

		return awards[title]
	}

	// Номинации с целочисленными показателями
	add := func(title, unit, id string, value int) {
		register(title, unit, false).consider(id, float64(value))
	}

	for _, user := range analytics.SortedUsers(stats) {
		id := user.ID

		if id == "" {
			continue
		}

		b := behavior.Users[id]

		if b == nil {
			b = &analytics.UserBehavior{}
		}

		// Активность
		add("💬 Болтун", "сообщений", id, user.Messages)
		add("✍️ Писатель", "слов", id, user.Text.Words)

		philosopher := register(
			"📚 Философ",
			"символов в среднем",
			false,
		)

		if user.Text.Messages >= 100 {
			average := float64(user.Text.Characters) /
				float64(user.Text.Messages)

			philosopher.consider(id, average)
		}

		streak := analytics.LongestStreak(activity.UserDaily[id])

		add("🔥 Марафонец", "дней подряд", id, streak.Days)
		add("🚀 Инициатор", "начатых диалогов", id, b.Started)
		add("🎬 Режиссёр", "завершённых диалогов", id, b.Finished)
		add("📢 Монологист", "сообщений подряд", id, b.Runs.Longest)

		lightning := register(
			"⚡ Молния",
			"секунд",
			true,
		)

		if len(b.Responses.Times) >= 100 {
			lightning.consider(id, b.Responses.Median)
		}

		// Медиа
		add("📸 Фотограф", "фотографий", id, user.Photos)
		add("🎥 Оператор", "видеозаписей", id, user.Videos)
		add("⭕ Кружочник", "кружочков", id, user.Circles)
		add("🎙️ Подкастер", "секунд голосовых", id, user.VoiceSeconds)
		add("🎵 Меломан", "аудиозаписей", id, user.Audio)
		add("🗃️ Архивариус", "документов", id, user.Documents)
		add("🎭 Стикермен", "стикеров", id, user.Stickers)
		add("🎞️ Аниматор", "GIF", id, user.Animations)

		// Стиль общения
		style := user.Text.Style

		add("😂 Весельчак", "сообщений со смехом", id, style.LaughMessages)
		add("📣 Громкоговоритель", "сообщений капсом", id, style.CapsMessages)
		add("❓ Почемучка", "сообщений с вопросами", id, style.QuestionMessages)
		add("❗ Экспрессия", "сообщений с восклицаниями", id, style.ExclamationMessages)
		add("🤔 Загадочник", "многоточий", id, style.Ellipses)
		add("😎 Эмодзимастер", "эмодзи", id, user.Text.EmojiCount)
		add("📖 Словарный запас", "уникальных слов", id, len(user.Text.WordFrequency))

		// Взаимодействия
		add("❤️ Любимчик", "полученных реакций", id, user.Reactions.Count)

		sent := 0

		if reactions := stats.SentReactions[id]; reactions != nil {
			sent = reactions.Count
		}

		add("👍 Ценитель", "отправленных реакций", id, sent)
		add("🧲 Магнит", "полученных ответов", id, b.Replies.Received)
		add("📨 Почтальон", "пересылок", id, user.Meta.Forwarded)
		add("🔗 Источник", "ссылок", id, user.Text.Links.Count)
		add("🤖 Автоматизатор", "сообщений через ботов", id, user.Meta.ViaBot)
		add("🪞 Сам себе собеседник", "ответов самому себе", id, b.Replies.Self)
	}

	result := make([]Award, 0, len(order))

	for _, title := range order {
		award := awards[title]

		if len(award.Winners) == 0 {
			continue
		}

		slices.Sort(award.Winners)

		result = append(result, *award)
	}

	return result
}

// Находим самые активные пары
func BestPairs(items []analytics.Interaction) []analytics.Interaction {
	var winners []analytics.Interaction
	best := 0

	for _, item := range items {
		total := item.Total()

		if total == 0 {
			continue
		}

		if total > best {
			best = total
			winners = []analytics.Interaction{item}
		} else if total == best {
			winners = append(winners, item)
		}
	}

	return winners
}

// Считаем количество наград каждого участника
func Ranking(awards []Award, pairs []analytics.Interaction) []analytics.Frequency {
	counts := make(map[string]int)

	for _, award := range awards {
		for _, id := range award.Winners {
			counts[id]++
		}
	}

	// Парную номинацию учитываем один раз на участника
	paired := make(map[string]bool)

	for _, item := range pairs {
		paired[item.Pair.First] = true
		paired[item.Pair.Second] = true
	}

	for id := range paired {
		counts[id]++
	}

	return analytics.TopFrequency(counts, len(counts))
}

// При ничьей показываем только выбранного победителя
func ForUser(awards []Award, id string) []Award {
	var result []Award
	for _, award := range awards {
		// Calculate сортирует ID победителей.
		if _, ok := slices.BinarySearch(award.Winners, id); ok {
			award.Winners = []string{id}
			result = append(result, award)
		}
	}
	return result
}
