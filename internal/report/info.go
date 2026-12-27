package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/awards"
)

func MonthName(month time.Month) string {
	return [...]string{"", "январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"}[month]
}

func ChatType(kind string) string {
	switch kind {
	case "personal_chat":
		return "Личная переписка"
	case "private_group", "private_supergroup":
		return "Частная группа"
	case "public_group", "public_supergroup":
		return "Публичная группа"
	case "private_channel", "public_channel":
		return "Канал"
	case "saved_messages":
		return "Избранное"
	case "bot_chat":
		return "Чат с ботом"
	}
	return "Переписка"
}

func (r *Data) ModeTitle() string {
	return map[string]string{"list-years": "Годы переписки", "list-months": "Месяцы переписки", "list-users": "Участники переписки", "summary": "Краткий отчёт", "info": "О переписке"}[r.Options.Mode]
}

func (r *Data) names() map[string]string {
	result := make(map[string]string)
	users := analytics.SortedUsers(r.Stats)
	counts := map[string]int{}
	for _, u := range users {
		name := strings.Join(strings.Fields(u.Name), " ")
		if name == "" {
			name = "Без имени"
		}
		result[u.ID] = name
		counts[name]++
	}
	seen := map[string]int{}
	for _, u := range users {
		name := result[u.ID]
		if counts[name] > 1 {
			seen[name]++
			result[u.ID] = name + " №" + Number(seen[name])
		}
	}
	return result
}

func (r *Data) participants(escape func(string) string) Table {
	t := Table{Title: "Участники переписки", Columns: []string{":Место", "Участник", ":Сообщения", ":Доля"}}
	names := r.names()
	users := r.Users()
	if r.User != nil {
		users = []*analytics.UserStats{r.User}
		if names[r.User.ID] == "" {
			names[r.User.ID] = r.User.Name
		}
	}
	if r.Options.Mode == "summary" {
		users = users[:min(r.Options.Top, len(users))]
	}
	for i, u := range users {
		t.add(Number(i+1), escape(names[u.ID]), Number(u.Messages)+" "+MessageWord(u.Messages), Decimal(analytics.Percentage(u.Messages, r.Stats.Messages))+"%")
	}
	return t
}

func (r *Data) InfoTables(escape func(string) string) []Table {
	if r.Options.Anonymous {
		escape = func(s string) string { return s }
	}
	a := r.Activity
	mode := r.Options.Mode
	if mode == "list-users" {
		return []Table{r.participants(escape)}
	}
	if mode == "list-years" || mode == "list-months" {
		t := Table{Title: r.ModeTitle(), Columns: []string{"Период", ":Сообщения"}}
		periods := analytics.YearlyActivity(a.Daily)
		if mode == "list-months" {
			periods = analytics.MonthlyActivity(a.Daily)
		}
		for _, key := range analytics.SortedPeriods(periods) {
			name := key
			if mode == "list-months" {
				d, _ := time.Parse("2006-01", key)
				letters := []rune(MonthName(d.Month()))
				name = strings.ToUpper(string(letters[0])) + string(letters[1:]) + " " + key[:4]
			}
			n := periods[key]
			t.add(name, Number(n)+" "+MessageWord(n))
		}
		return []Table{t}
	}
	table := func(title string) Table {
		return Table{Title: title, Columns: []string{"Показатель", ":Значение"}}
	}
	info := table("О переписке")
	kind := ChatType(r.Chat.Type)
	if r.Options.Anonymous {
		kind = r.Chat.Type
	}
	info.add("Название", escape(r.Chat.Name))
	info.add("Тип", kind)
	if a.Messages > 0 {
		info.add("Начало", a.FirstMessage.Format("02.01.2006 15:04:05"))
		info.add("Конец", a.LastMessage.Format("02.01.2006 15:04:05"))
		info.add("Продолжительность", FormatGap(a.LastMessage.Sub(a.FirstMessage)))
	}
	c, t, reactions, _ := r.Selected()
	info.add("Сообщений", Number(c.Messages))
	info.add("Участников", Number(len(r.Stats.Users)))
	info.add("Активных дней", Number(len(a.Daily)))
	if mode == "info" {
		return []Table{info}
	}
	info.add("Текстовых сообщений", Number(t.Messages))
	info.add("Слов", Number(t.Words))
	info.add("Получено реакций", Number(reactions.Count))
	if a.Messages > 0 {
		day, n := analytics.BusiestPeriod(a.Daily)
		hour := analytics.MaxIndex(a.Hourly[:])
		info.add("Самый активный день", FormatDate(day)+" — "+Number(n))
		info.add("Самый активный час", fmt.Sprintf("%02d:00 — %s", hour, Number(a.Hourly[hour])))
	}
	media := table("Мультимедиа")
	media.add("Фотографий", Number(c.Photos))
	media.add("Видео", Number(c.Videos))
	media.add("Голосовых", Number(c.Voice)+" · "+FormatDuration(c.VoiceSeconds))
	media.add("Кружочков", Number(c.Circles)+" · "+FormatDuration(c.CircleSeconds))
	media.add("Стикеров", Number(c.Stickers))
	media.add("GIF", Number(c.Animations))
	media.add("Аудио", Number(c.Audio))
	media.add("Документов", Number(c.Documents))
	media.add("Размер вложений", Decimal(float64(c.Bytes)/(1024*1024))+" МиБ")
	behavior := table("Диалоги")
	for _, m := range r.metrics() {
		if m.group == "Диалоги и взаимодействия" {
			behavior.add(m.label, m.format())
		}
	}
	ranking := Table{Title: "Рейтинг по количеству наград", Columns: []string{":Место", "Участник", ":Награды"}}
	names := r.names()
	place, last := 0, 0
	for _, item := range awards.Ranking(r.Awards, r.Pairs) {
		if r.User != nil && r.User.ID != item.Value {
			continue
		}
		if len(ranking.Rows) >= r.Options.Top {
			break
		}
		if last != item.Count {
			place = len(ranking.Rows) + 1
			last = item.Count
		}
		name := names[item.Value]
		if name == "" {
			name = r.Aliases[item.Value]
		}
		if name == "" {
			name = "Неизвестный участник"
		}
		ranking.add(Number(place), escape(name), Number(item.Count))
	}
	return []Table{info, r.participants(escape), media, behavior, ranking}
}

func (r *Data) ListTotal(n int) string {
	switch r.Options.Mode {
	case "list-years":
		return "Всего лет: " + Number(n)
	case "list-months":
		return "Всего месяцев: " + Number(n)
	case "list-users":
		return "Всего участников: " + Number(n)
	}
	return ""
}
