package report

import (
	"math"
	"strconv"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
)

type Table struct {
	Title   string
	Columns []string
	Rows    [][]string
}

func (t *Table) add(row ...string) { t.Rows = append(t.Rows, row) }

func Number(n int) string { return GroupDigits(strconv.Itoa(n)) }

type metric struct {
	group, label, unit string
	value              float64
	missing            bool
}

func (r *Data) Selected() (analytics.Counters, analytics.TextStats, analytics.ReactionStats, analytics.MessageMetaStats) {
	if r.User != nil {
		return r.User.Counters, r.User.Text, r.User.Reactions, r.User.Meta
	}
	return r.Stats.Counters, r.Stats.Text, r.Stats.Reactions, r.Stats.Meta
}

func (r *Data) metrics() []metric {
	c, t, reactions, meta := r.Selected()
	a, b := r.Activity, r.Behavior
	id := ""
	unanswered := b.Unanswered
	if r.User != nil {
		id = r.User.ID
		unanswered = 0
		if user := b.Users[id]; user != nil {
			unanswered = user.Unanswered
		}
	}
	replies, responses := b.Totals(id)
	explicit, reacted := analytics.InteractionTotals(r.Interactions)
	days := analytics.CalendarDays(a.FirstMessage, a.LastMessage)
	var result []metric
	group := "Общие показатели"
	add := func(label, unit string, value float64, missing bool) {
		result = append(result, metric{group, label, unit, value, missing})
	}
	count := func(label string, n int) { add(label, "", float64(n), false) }
	count("Сообщений", c.Messages)
	count("Текстовых сообщений", t.Messages)
	if r.User == nil {
		count("Участников", len(r.Stats.Users))
	} else {
		add("Доля сообщений", "%", analytics.Percentage(c.Messages, r.Stats.Messages), r.Stats.Messages == 0)
	}
	count("Слов", t.Words)
	count("Символов", t.Characters)
	add("Средняя длина сообщения", "decimal", analytics.AverageMessages(t.Characters, t.Messages), t.Messages == 0)
	group = "Медиа и вложения"
	count("Фотографий", c.Photos)
	count("Видеозаписей", c.Videos)
	count("Кружочков", c.Circles)
	count("Голосовых сообщений", c.Voice)
	add("Длительность голосовых", "time", float64(c.VoiceSeconds), false)
	add("Длительность кружочков", "time", float64(c.CircleSeconds), false)
	count("Аудиозаписей", c.Audio)
	count("Стикеров", c.Stickers)
	count("GIF", c.Animations)
	count("Документов", c.Documents)
	add("Размер вложений, байт", "", float64(c.Bytes), false)
	group = "Ссылки и реакции"
	count("Ссылок", t.Links.Count)
	count("Реакций", reactions.Count)
	count("Пересланных сообщений", meta.Forwarded)
	count("Отредактированных сообщений", meta.Edited)
	count("Сообщений через ботов", meta.ViaBot)
	group = "Активность"
	count("Активных дней", len(a.Daily))
	add("Дней молчания", "", float64(days-len(a.Daily)), days == 0)
	add("В среднем за день", "decimal", analytics.AverageMessages(a.Messages, days), days == 0)
	count("Максимальный стрик, дней", analytics.LongestStreak(a.Daily).Days)
	group = "Диалоги и взаимодействия"
	count("Диалогов", b.DialogueCount(r.Chat, id))
	count("Диалогов без ответа", unanswered)
	add("Среднее время ответа", "time", responses.Average, len(responses.Times) == 0)
	add("Медианное время ответа", "time", responses.Median, len(responses.Times) == 0)
	count("Ответов на сообщения", replies)
	count("Взаимодействий", explicit+reacted)
	return result
}

func (m metric) format() string {
	if m.missing {
		return "—"
	}
	switch m.unit {
	case "time":
		return FormatDuration(int(math.Round(m.value)))
	case "decimal":
		return Decimal(m.value)
	case "%":
		return Decimal(m.value) + "%"
	}
	return Number(int(m.value))
}

func signed(value float64, s string) string {
	if value < 0 {
		return "−" + s
	}
	if value > 0 {
		return "+" + s
	}
	return s
}

func changes(base, current metric) (string, string) {
	if base.missing || current.missing {
		return "—", "—"
	}
	diff := current.value - base.value
	delta := current
	delta.value = math.Abs(diff)
	if current.unit == "%" {
		return signed(diff, Decimal(delta.value)) + " п. п.", "—"
	}
	difference := signed(diff, delta.format())
	if base.value == 0 {
		if current.value == 0 {
			return difference, "0,00%"
		}
		return difference, "Новое"
	}
	return difference, signed(diff, Decimal(math.Abs(diff)/base.value*100)) + "%"
}

func Compare(base, current *Data, first, second string) []Table {
	before := base.metrics()
	var tables []Table
	for i, m := range current.metrics() {
		if len(tables) == 0 || tables[len(tables)-1].Title != m.group {
			tables = append(tables, Table{Title: m.group, Columns: []string{"Показатель", first, second, "Разница", "Изменение"}})
		}
		diff, change := changes(before[i], m)
		tables[len(tables)-1].add(m.label, before[i].format(), m.format(), diff, change)
	}
	return tables
}

func GroupDigits(s string) string {
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}
	var b strings.Builder
	b.WriteString(sign)
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func Decimal(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "—"
	}
	whole, frac, _ := strings.Cut(strconv.FormatFloat(n, 'f', 2, 64), ".")
	return GroupDigits(whole) + "," + frac
}
