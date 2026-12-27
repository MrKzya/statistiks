package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
	"github.com/MrKzya/statistiks/internal/model"
)

const fruitNames = `Голубика Яблоко Клубника Манго Черника Малина Апельсин Вишня Персик Груша
Ананас Киви Ежевика Смородина Абрикос Слива Крыжовник Черешня Земляника Морошка
Брусника Клюква Мандарин Лимон Лайм Грейпфрут Помело Кумкват Бергамот Цитрон
Гранат Инжир Хурма Айва Мушмула Финик Олива Нектарин Алыча Тёрн
Рябина Калина Облепиха Ирга Жимолость Бузина Шелковица Барбарис Кизил Шиповник
Банан Папайя Маракуйя Гуава Личи Рамбутан Мангостин Дуриан Лонган Питахайя
Фейхоа Авокадо Карамбола Тамаринд Джекфрут Салак Саподилла Черимойя Гуанабана Пепино
Арбуз Дыня Виноград Кокос Арония Княженика Костяника Водяника Момордика Физалис
Актинидия Зизифус Боярышник Можжевельник Клементин Танжерин Свити Юдзу Каламондин Каффир-лайм
Ацерола Азимина Айва-японская Аннона Гранадилла Маранг Купуасу Питайя Сантол Лангсат
Сапота Кабосу Янгмей Кивано Лукума Джаботикаба Тамарилло Луло Кумкват-нагами Гак`

// Из подписей к рейтингам в приватном отчёте разрешены только псевдонимы.
// Числа, календарные даты и названия метрик формируем сами.
type Label int

const (
	Participant Label = iota
	Source
	Vocabulary
	Domain
	Reaction
	Emoji
)

func (o Options) Allows(label Label) bool {
	if o.Private {
		return label == Participant && o.Anonymous
	}
	return true
}

type Aliases struct {
	users, sources, bots map[string]string
}

// Номера закрепляем за ID в порядке появления до фильтрации
func NewAliases(chat model.Chat) *Aliases {
	a := &Aliases{map[string]string{}, map[string]string{}, map[string]string{}}
	fruits := strings.Fields(fruitNames)
	names := map[string]string{}
	add := func(id string) {
		if _, ok := a.users[id]; !ok {
			n := len(a.users)
			a.users[id] = fmt.Sprintf("%s_%d", fruits[n%len(fruits)], n+1)
		}
	}
	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}
		add(msg.FromID)
		if name, ok := names[msg.From]; ok && name != a.users[msg.FromID] {
			names[msg.From] = ""
		} else if !ok {
			names[msg.From] = a.users[msg.FromID]
		}
	}
	index := 0
	used := map[string]bool{}
	for _, msg := range chat.Messages {
		for _, r := range msg.Reactions {
			for _, recent := range r.Recent {
				if recent.FromID != "" {
					add(recent.FromID)
				}
			}
		}
		if key := msg.ForwardedFrom; key != "" && a.sources[key] == "" {
			name := names[key]
			// Разные подписи одного автора остаются разными источниками
			if name == "" || used[name] {
				index++
				name = fmt.Sprintf("Источник_%d", index)
			}
			used[name] = true
			a.sources[key] = name
		}
		if key := msg.ViaBot; key != "" && a.bots[key] == "" {
			a.bots[key] = fmt.Sprintf("Бот_%d", len(a.bots)+1)
		}
	}
	return a
}

func (r *Data) visible(id string) bool {
	u := r.Stats.Users[id]
	return r.Options.MinMessages == 0 || u != nil && u.Messages >= r.Options.MinMessages
}

func (r *Data) Users() []*analytics.UserStats {
	if !r.Options.Allows(Participant) {
		return nil
	}
	users := analytics.SortedUsers(r.Stats)
	return slices.DeleteFunc(users, func(u *analytics.UserStats) bool { return !r.visible(u.ID) })
}

func (r *Data) RankedPairs(items []analytics.Interaction) []analytics.Interaction {
	if r.Options.MinMessages > 0 {
		items = slices.DeleteFunc(slices.Clone(items), func(i analytics.Interaction) bool { return !r.visible(i.Pair.First) || !r.visible(i.Pair.Second) })
	}
	return items[:min(r.Options.Top, len(items))]
}

func (r *Data) Recipients(counts map[string]int) []analytics.Frequency {
	if r.Options.MinMessages == 0 {
		return analytics.TopFrequency(counts, r.Options.Top)
	}
	visible := map[string]int{}
	for id, n := range counts {
		if r.visible(id) {
			visible[id] = n
		}
	}
	return analytics.TopFrequency(visible, r.Options.Top)
}

// Меняем только подписи после всех расчётов
func (r *Data) Display(a *Aliases) {
	if a != nil {
		r.Aliases = a.users
		r.Chat.Name = "Переписка"
		r.Chat.ID = 0
		r.Chat.Type = ChatType(r.Chat.Type)
		replace := func(values map[string]int, labels map[string]string) map[string]int {
			result := make(map[string]int, len(values))
			for k, v := range values {
				result[labels[k]] += v
			}
			return result
		}
		rename := func(meta *analytics.MessageMetaStats) {
			meta.Sources = replace(meta.Sources, a.sources)
			meta.Bots = replace(meta.Bots, a.bots)
		}
		rename(&r.Stats.Meta)
		for id, u := range r.Stats.Users {
			u.Name = a.users[id]
			rename(&u.Meta)
		}
		if r.User != nil {
			r.User.Name = a.users[r.User.ID]
		}
	}
	if r.Options.MinMessages > 0 {
		var shown []awards.Award
		for _, award := range r.Awards {
			award.Winners = slices.DeleteFunc(slices.Clone(award.Winners), func(id string) bool { return !r.visible(id) })
			if len(award.Winners) > 0 {
				shown = append(shown, award)
			}
		}
		r.Awards = shown
		r.Pairs = slices.DeleteFunc(r.Pairs, func(i analytics.Interaction) bool { return !r.visible(i.Pair.First) || !r.visible(i.Pair.Second) })
	}
}
