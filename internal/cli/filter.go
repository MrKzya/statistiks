package cli

import (
	"errors"
	"slices"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

type argumentError string

func (e argumentError) Error() string { return string(e) }

const errExcluded argumentError = "нельзя одновременно выбрать и исключить участника"

func (c config) exclude(chat model.Chat) (model.Chat, error) {
	if len(c.Exclude) == 0 && !c.ExcludeForwards {
		return chat, nil
	}
	ids := make(map[string]bool)
	if len(c.Exclude) > 0 {
		stats := analytics.CountMessages(chat)
		for _, q := range c.Exclude {
			u, err := report.FindUser(stats, q)
			if err != nil {
				return chat, err
			}
			ids[u.ID] = true
		}
		if c.User != "" {
			if u, err := report.FindUser(stats, c.User); err == nil && ids[u.ID] {
				return chat, errExcluded
			}
		}
	}
	result := chat
	result.Messages = nil
	for _, msg := range chat.Messages {
		if ids[msg.FromID] || c.ExcludeForwards && msg.ForwardedFrom != "" {
			continue
		}
		if len(ids) > 0 && len(msg.Reactions) > 0 {
			msg.Reactions = slices.Clone(msg.Reactions)
			for i, r := range msg.Reactions {
				recent := slices.DeleteFunc(slices.Clone(r.Recent), func(a model.RecentReaction) bool { return ids[a.FromID] })
				msg.Reactions[i].Count = max(0, r.Count-(len(r.Recent)-len(recent)))
				msg.Reactions[i].Recent = recent
			}
		}
		result.Messages = append(result.Messages, msg)
	}
	return result, nil
}

func (c config) analyze(chat model.Chat) (*report.Data, error) {
	var aliases *report.Aliases
	if c.Anonymous {
		aliases = report.NewAliases(chat)
	}
	primary, base, err := c.periods()
	if err != nil {
		return nil, err
	}
	if c.Last > 0 {
		primary = lastDays(chat, c.Last)
	}
	chat, err = c.exclude(chat)
	if err != nil {
		return nil, err
	}
	if c.Last > 0 && primary.from == "" {
		chat.Messages = nil
	}
	selected, err := analytics.FilterByDate(chat, primary.from, primary.to)
	if err != nil {
		return nil, err
	}
	opts := c.Options
	if c.Compare != "" {
		// Для сравнения нужны все метрики, даже если выбран один раздел
		opts = report.Options{Top: c.Top}
	}
	r, err := report.Prepare(selected, opts)
	if err != nil {
		return nil, err
	}
	if c.Compare != "" {
		other, err := analytics.FilterByDate(chat, base.from, base.to)
		if err != nil {
			return nil, err
		}
		prev, err := report.Prepare(other, report.Options{Behavior: true})
		if err != nil {
			return nil, err
		}
		if c.User != "" {
			stats := analytics.CountMessages(chat)
			user, err := report.FindUser(stats, c.User)
			if err != nil {
				return nil, err
			}
			if user.ID == "" {
				return nil, errors.New("у участника нет ID")
			}
			selectUser := func(d *report.Data) *report.Data {
				u := d.Stats.Users[user.ID]
				if u == nil {
					u = &analytics.UserStats{ID: user.ID, Name: user.Name}
				}
				return d.ForUser(u)
			}
			r, prev = selectUser(r), selectUser(prev)
		}
		r.Options = c.Options
		r.Full = !c.Sections() && c.Mode == ""
		r.Comparison = report.Compare(prev, r, base.label, primary.label)
	}
	if r.User != nil && r.User.Messages < c.MinMessages {
		return nil, errors.New("участник не достиг порога -min-messages")
	}
	if c.Wrapped {
		r.Title = "Итоги " + c.Year + " года"
	} else if r.Full {
		r.Title = primary.title
	}
	filtered := primary.from != "" || primary.to != "" || c.Last > 0 || len(c.Exclude) > 0 || c.ExcludeForwards
	r.Empty = (filtered || !r.Full) && (r.Stats.Messages == 0 || r.User != nil && r.User.Messages == 0)
	r.Display(aliases)
	return r, nil
}
