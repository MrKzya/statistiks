package report

import (
	"fmt"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/model"
)

const Version = "1.0.0"

// Настройки, влияющие на состав отчёта
type Options struct {
	User                                               string
	Top                                                int
	Awards, Activity, Behavior                         bool
	Text, Media, Links, Emoji, Reactions, Interactions bool
	Anonymous, Private, NoEmoji, NoTOC                 bool
	Wrapped                                            bool
	MaxUsers                                           *int
	MinMessages                                        int
	Mode                                               string
}

func (o Options) Sections() bool {
	return o.Awards || o.Activity || o.Behavior || o.Text || o.Media || o.Links || o.Emoji || o.Reactions || o.Interactions
}

func (o Options) Decorate(title string) string {
	if o.NoEmoji {
		_, title, _ = strings.Cut(title, " ")
	}
	return title
}

// Данные для обоих форматов отчёта
type Data struct {
	Title               string
	Empty               bool
	Comparison          []Table
	Aliases             map[string]string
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

// Лимит применяем только к подробным разделам после отбора по числу сообщений.
func (r *Data) LimitUsers(users []*analytics.UserStats) ([]*analytics.UserStats, string) {
	limit := r.Options.MaxUsers
	if r.User != nil || r.Options.Mode != "" || limit == nil || *limit >= len(users) {
		return users, ""
	}
	return users[:*limit], fmt.Sprintf("Показано участников: %d из %d", *limit, len(users))
}

// Prepare рассчитывает показатели за выбранный период.
func Prepare(chat model.Chat, c Options) (*Data, error) {
	r := &Data{Options: c, Chat: chat, Full: !c.Sections() && c.Mode == ""}
	light := c.Mode != "" && c.Mode != "summary"
	needAwards := r.Full || c.Mode == "summary" || c.Awards
	needBehavior := needAwards || c.Behavior || c.Interactions
	if needBehavior || c.Text || c.Emoji || c.Links || c.Reactions {
		r.Stats = analytics.CalculateStats(chat)
	} else {
		r.Stats = analytics.CountMessages(chat)
	}
	if c.User != "" {
		user, err := FindUser(r.Stats, c.User)
		if err != nil {
			return nil, err
		}
		if user.ID == "" {
			return nil, fmt.Errorf("у участника нет ID")
		}
		r.User = user
	}

	if light {
		if r.User != nil {
			r.Activity = analytics.CalculateUserActivity(chat, r.User.ID)
		} else if c.Mode != "list-users" {
			r.Activity = analytics.CalculateActivity(chat)
		}
		return r, nil
	}
	if needAwards || c.Activity || c.Behavior {
		r.Activity = analytics.CalculateActivity(chat)
	}
	if needBehavior {
		r.Behavior = analytics.CalculateBehavior(chat)
		r.Interactions = analytics.CalculateInteractions(r.Stats, r.Behavior)
	}
	if needAwards {
		r.Awards = awards.Calculate(r.Stats, r.Activity, r.Behavior)
		r.Pairs = awards.BestPairs(r.Interactions)
	}
	if r.User != nil {
		return r.ForUser(r.User), nil
	}
	return r, nil
}

// ForUser оставляет общий контекст диалогов и выбирает личные показатели.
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
func FindUser(stats analytics.Stats, query string) (*analytics.UserStats, error) {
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
