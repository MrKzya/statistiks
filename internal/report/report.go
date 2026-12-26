package report

import (
	"fmt"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/model"
)

const Version = "0.7.0"

// Настройки, влияющие на состав отчёта
type Options struct {
	User                       string
	Top                        int
	Awards, Activity, Behavior bool
}

// Данные для обоих форматов отчёта
type Data struct {
	Options             Options
	Chat                model.Chat
	Full                bool
	User                *analytics.UserStats
	Stats               analytics.Stats
	Activity            analytics.Activity
	Behavior            analytics.BehaviorStats
	Interactions, Pairs []analytics.Interaction
	Awards              []awards.Award
}

// Prepare рассчитывает показатели за выбранный период.
func Prepare(chat model.Chat, c Options) (*Data, error) {
	r := &Data{Options: c, Chat: chat, Full: !c.Activity && !c.Behavior && !c.Awards}
	r.Stats = analytics.CalculateStats(chat)
	if c.User != "" {
		user, err := findUser(r.Stats, c.User)
		if err != nil {
			return nil, err
		}
		if user.ID == "" {
			return nil, fmt.Errorf("у участника нет ID")
		}
		r.User = user
	}

	// Сначала определяем победителей среди всех участников
	r.Activity = analytics.CalculateActivity(chat)
	r.Behavior = analytics.CalculateBehavior(chat)
	r.Interactions = analytics.CalculateInteractions(r.Stats, r.Behavior)
	r.Awards = awards.Calculate(r.Stats, r.Activity, r.Behavior)
	r.Pairs = awards.BestPairs(r.Interactions)
	if r.User != nil {
		return r.ForUser(r.User), nil
	}
	return r, nil
}

// ForUser оставляет общий контекст диалогов и выбирает личные показатели.
// Тот же отбор используется для карточек участников в полном отчёте.
func (r *Data) ForUser(user *analytics.UserStats) *Data {
	personal := *r
	personal.User = user
	personal.Options.User = user.ID
	personal.Interactions = analytics.UserInteractions(r.Interactions, user.ID)
	personal.Pairs = analytics.UserInteractions(r.Pairs, user.ID)
	personal.Awards = awards.ForUser(r.Awards, user.ID)
	if user.ID != "" {
		personal.Activity = analytics.CalculateUserActivity(r.Chat, user.ID)
	} else {
		personal.Activity = analytics.Activity{}
	}
	return &personal
}

// Ищем участника по имени или ID
func findUser(stats analytics.Stats, query string) (*analytics.UserStats, error) {
	query = strings.TrimSpace(query)

	if query == "" {
		return nil, fmt.Errorf("не указано имя участника")
	}

	// Сначала проверяем ID
	if user, ok := stats.Users[query]; ok {
		return user, nil
	}

	var found *analytics.UserStats

	for _, user := range stats.Users {
		if strings.EqualFold(user.Name, query) {
			if found != nil {
				return nil, fmt.Errorf(
					"найдено несколько участников с именем %q, укажите ID",
					query,
				)
			}

			found = user
		}
	}

	if found == nil {
		return nil, fmt.Errorf("участник %q не найден", query)
	}

	return found, nil
}
