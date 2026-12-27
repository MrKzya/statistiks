package text

import (
	"fmt"
	"io"
	"strings"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

type textOutput struct {
	report.Options
	data *report.Data
	w    io.Writer
}

// Write формирует текстовый отчёт.
func Write(w io.Writer, r *report.Data) {
	out := textOutput{Options: r.Options, data: r, w: w}
	if r.Title != "" {
		fmt.Fprintln(w, r.Title)
	}
	if r.Empty {
		fmt.Fprintln(w, "Нет сообщений за выбранный период")
	}
	if r.ModeTitle() != "" {
		out.info()
	} else {
		user := r.User
		if user != nil {
			name := user.Name
			if name == "" {
				name = out.awardUserName(user.ID, r.Stats.Users)
			}
			fmt.Fprintln(out.w, "Участник:", name)
		}
		if r.Full {
			if user == nil {
				out.printChatInfo(r.Chat, r.Activity)
				out.printStats(r.Stats, r.Activity, r.Behavior)
			} else {
				out.printParticipant(user, r.Stats, r.Activity, r.Behavior)
			}
		}
		if !r.Full {
			out.sections()
		}
		if r.Full || out.Activity {
			out.printActivity(r.Activity)
		}
		if r.Full || out.Behavior {
			if user == nil {
				out.printBehavior(r.Behavior)
			} else if !r.Full {
				fmt.Fprintln(out.w, "\nПоведенческая статистика")
				out.printParticipantBehavior(user.ID, r.Behavior, r.Stats.Users)
			}
		}
		if r.Full || out.Behavior || out.Interactions {
			if out.Interactions && len(r.Interactions) == 0 {
				fmt.Fprintln(w, "Взаимодействия отсутствуют")
			}
			out.printInteractions(r.Interactions, r.Stats.Users)
		}
		if r.Full || out.Awards {
			out.printAwards(r.Awards, r.Stats.Users)
			out.printPairAward(r.Pairs, r.Stats.Users)
			out.printAwardRanking(r.Awards, r.Pairs, r.Stats.Users)
			if out.Awards && len(r.Awards)+len(r.Pairs) == 0 && user == nil {
				fmt.Fprintln(w, "Нет номинаций")
			}
		}
	}
	if len(r.Comparison) > 0 {
		fmt.Fprintln(w, "\nСравнение периодов")
		for _, table := range r.Comparison {
			fmt.Fprintln(w, "\n"+table.Title)
			fmt.Fprintln(w, strings.Join(table.Columns, " | "))
			for _, row := range table.Rows {
				fmt.Fprintln(w, strings.Join(row, " | "))
			}
		}
	}
}

// функция вывода информации о чате
func (out textOutput) printChatInfo(chat model.Chat, activity analytics.Activity) {
	fmt.Fprintln(out.w, "Название:", chat.Name)
	fmt.Fprintln(out.w, "Тип:", chat.Type)
	if !out.Anonymous {
		fmt.Fprintln(out.w, "ID:", chat.ID)
	}
	fmt.Fprintln(out.w, "Количество записей:", len(chat.Messages))

	out.printMessageDates(activity)
}

func (out textOutput) printMessageDates(activity analytics.Activity) {
	if activity.Messages > 0 {
		fmt.Fprintln(out.w, "Первое сообщение:",
			activity.FirstMessage.Format("02.01.2006 15:04:05"))
		fmt.Fprintln(out.w, "Последнее сообщение:",
			activity.LastMessage.Format("02.01.2006 15:04:05"))
	}
}
