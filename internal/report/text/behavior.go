package text

import (
	"fmt"
	"math"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

func (out textOutput) printParticipantBehavior(id string, behavior analytics.BehaviorStats, users map[string]*analytics.UserStats) {
	user := behavior.Users[id]
	if user == nil {
		if out.User != "" {
			fmt.Fprintln(out.w, "Нет данных о поведении")
		}
		return
	}
	out.printUserBehavior(user, len(behavior.Dialogues))
	out.printReplyStats(user.Replies, users)
}

// Выводим статистику диалогов
func (out textOutput) printBehavior(stats analytics.BehaviorStats) {
	fmt.Fprintln(out.w, "\nПоведенческая статистика")

	count := len(stats.Dialogues)

	if count == 0 {
		fmt.Fprintln(out.w, "Нет данных")
		return
	}

	fmt.Fprintf(out.w, "Всего диалогов: %d\n", count)

	fmt.Fprintf(out.w, "Порог разделения диалогов: %s\n",
		report.FormatDuration(int(analytics.DialogueGap.Seconds())))

	fmt.Fprintf(out.w, "Диалогов без ответа: %d (%.2f%%)\n",
		stats.Unanswered,
		analytics.Percentage(stats.Unanswered, count))

	fmt.Fprintf(out.w, "Диалогов с ответом: %d\n",
		count-stats.Unanswered)

	fmt.Fprintf(out.w, "\nСреднее количество сообщений: %.2f\n",
		stats.AverageLength)

	fmt.Fprintf(out.w, "Медианное количество сообщений: %.2f\n",
		stats.MedianLength)

	fmt.Fprintln(out.w, "Средняя продолжительность:",
		report.FormatDuration(int(stats.AverageDuration.Seconds())))

	fmt.Fprintln(out.w, "Медианная продолжительность:",
		report.FormatDuration(int(stats.MedianDuration.Seconds())))

	out.printDialogue("Самый продолжительный диалог", stats.Longest)
	out.printDialogue("Самый активный диалог", stats.MostActive)
}

// Выводим информацию о конкретном диалоге
func (out textOutput) printDialogue(title string, dialogue analytics.Dialogue) {
	const layout = "02.01.2006 15:04:05"

	fmt.Fprintln(out.w, "\n"+title)

	fmt.Fprintln(out.w, "Начало:", dialogue.Start.Local().Format(layout))
	fmt.Fprintln(out.w, "Конец:", dialogue.End.Local().Format(layout))

	fmt.Fprintln(out.w, "Продолжительность:",
		report.FormatDuration(int(dialogue.Duration().Seconds())))

	fmt.Fprintln(out.w, "Сообщений:", dialogue.Messages)
}

// Инициативность участника
func (out textOutput) printUserBehavior(user *analytics.UserBehavior, total int) {
	if user == nil {
		return
	}

	fmt.Fprintln(out.w, "\nИнициативность")

	fmt.Fprintf(out.w, "Начато диалогов: %d (%.2f%%)\n",
		user.Started,
		analytics.Percentage(user.Started, total))

	fmt.Fprintf(out.w, "Завершено диалогов: %d (%.2f%%)\n",
		user.Finished,
		analytics.Percentage(user.Finished, total))

	fmt.Fprintf(out.w, "Начато диалогов с ответом: %d\n",
		user.Started-user.Unanswered)

	fmt.Fprintf(out.w, "Начато диалогов без ответа: %d (%.2f%%)\n",
		user.Unanswered,
		analytics.Percentage(user.Unanswered, user.Started))

	out.printResponseStats(user.Responses)
	out.printRunStats(user.Runs)
}

// Выводим статистику скорости ответа
func (out textOutput) printResponseStats(stats analytics.ResponseStats) {
	count := len(stats.Times)

	if count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСкорость ответа")
	fmt.Fprintf(out.w, "Количество ответов: %d\n", count)

	fmt.Fprintf(out.w, "Среднее время ответа: %s\n",
		report.FormatDuration(int(math.Round(stats.Average))))

	fmt.Fprintf(out.w, "Медианное время ответа: %s\n",
		report.FormatDuration(int(math.Round(stats.Median))))

	fmt.Fprintf(out.w, "Самый быстрый ответ: %s\n",
		report.FormatDuration(stats.Fastest))

	fmt.Fprintf(out.w, "Самый медленный ответ: %s\n",
		report.FormatDuration(stats.Slowest))

	labels := []string{
		"До 10 секунд",
		"10–29 секунд",
		"30–59 секунд",
		"1–4 минуты",
		"5–29 минут",
		"От 30 минут",
	}

	fmt.Fprintln(out.w, "\nРаспределение времени ответа")

	for i, label := range labels {
		value := stats.Buckets[i]

		fmt.Fprintf(out.w, "%-20s — %d (%.2f%%)\n",
			label, value, analytics.Percentage(value, count))
	}
}

// Статистика серий сообщений
func (out textOutput) printRunStats(stats analytics.MessageRunStats) {
	count := len(stats.Lengths)

	if count == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nСерии сообщений")

	fmt.Fprintf(out.w, "Всего серий: %d\n", count)
	fmt.Fprintf(out.w, "Средняя длина серии: %.2f\n", stats.Average)
	fmt.Fprintf(out.w, "Медианная длина серии: %.2f\n", stats.Median)

	fmt.Fprintf(out.w, "Одиночных сообщений: %d (%.2f%%)\n",
		stats.Singles, analytics.Percentage(stats.Singles, count))

	fmt.Fprintf(out.w, "Серий из 5 и более сообщений: %d (%.2f%%)\n",
		stats.FivePlus, analytics.Percentage(stats.FivePlus, count))

	fmt.Fprintf(out.w, "Максимум сообщений подряд: %d\n",
		stats.Longest)

	fmt.Fprintf(out.w, "Начало самой длинной серии: %s\n",
		stats.LongestAt.Local().Format("02.01.2006 15:04:05"))
}

// Выводим статистику явных ответов
func (out textOutput) printReplyStats(stats analytics.ReplyStats, users map[string]*analytics.UserStats) {
	if stats.Sent == 0 && stats.Received == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nОтветы Telegram")

	fmt.Fprintf(out.w, "Отправлено ответов: %d\n", stats.Sent)
	fmt.Fprintf(out.w, "Получено от других участников: %d\n", stats.Received)

	fmt.Fprintf(out.w, "Ответов самому себе: %d (%.2f%%)\n",
		stats.Self,
		analytics.Percentage(stats.Self, stats.Sent))

	fmt.Fprintf(out.w, "Исходное сообщение не найдено: %d\n",
		stats.Missing)

	if len(stats.Times.Times) > 0 {
		fmt.Fprintf(out.w, "Среднее время ответа: %s\n",
			report.FormatDuration(int(math.Round(stats.Times.Average))))

		fmt.Fprintf(out.w, "Медианное время ответа: %s\n",
			report.FormatDuration(int(math.Round(stats.Times.Median))))
	}

	if len(stats.Recipients) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nКому чаще отвечает")

	for i, item := range analytics.TopFrequency(stats.Recipients, out.Top) {
		name := item.Value

		if user := users[item.Value]; user != nil && user.Name != "" {
			name = user.Name
		}

		fmt.Fprintf(out.w, "%2d. %-24s — %d\n", i+1, name, item.Count)
	}
}

// Выводим рейтинг пар участников
func (out textOutput) printInteractions(items []analytics.Interaction, users map[string]*analytics.UserStats) {
	if len(items) == 0 {
		return
	}

	fmt.Fprintln(out.w, "\nВзаимодействия между участниками")

	name := func(id string) string {
		if user := users[id]; user != nil && user.Name != "" {
			return user.Name
		}

		return id
	}

	totalReplies, totalReactions := analytics.InteractionTotals(items)

	fmt.Fprintf(out.w, "Уникальных пар: %d\n", len(items))
	fmt.Fprintf(out.w, "Всего взаимодействий: %d\n",
		totalReplies+totalReactions)

	fmt.Fprintf(out.w, "Взаимных ответов между участниками: %d\n",
		totalReplies)

	fmt.Fprintf(out.w, "Реакций между участниками: %d\n",
		totalReactions)

	fmt.Fprintf(out.w, "\nТоп-%d пар участников\n", out.Top)

	for i, item := range items[:min(out.Top, len(items))] {
		fmt.Fprintf(out.w, "\n%d. %s ↔ %s\n",
			i+1,
			name(item.Pair.First),
			name(item.Pair.Second))

		fmt.Fprintf(out.w, "   Всего взаимодействий: %d\n", item.Total())
		fmt.Fprintf(out.w, "   Ответов: %d\n", item.Replies)
		fmt.Fprintf(out.w, "   Реакций: %d\n", item.Reactions)
	}
}
