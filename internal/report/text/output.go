package text

import (
	"fmt"
	"io"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

type textOutput struct {
	report.Options
	w io.Writer
}

// Write формирует текстовый отчёт.
func Write(w io.Writer, r *report.Data) {
	out := textOutput{Options: r.Options, w: w}
	user := r.User
	if user != nil {
		fmt.Fprintln(out.w, "Участник:", awardUserName(user.ID, r.Stats.Users))
	}
	if r.Full {
		if user == nil {
			out.printChatInfo(r.Chat, r.Activity)
			out.printStats(r.Stats, r.Activity, r.Behavior)
		} else {
			out.printParticipant(user, r.Stats, r.Activity, r.Behavior)
		}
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
		out.printInteractions(r.Interactions, r.Stats.Users)
	}
	if r.Full || out.Awards {
		out.printAwards(r.Awards, r.Stats.Users)
		out.printPairAward(r.Pairs, r.Stats.Users)
		out.printAwardRanking(r.Awards, r.Pairs, r.Stats.Users)
	}
}

// функция вывода информации о чате
func (out textOutput) printChatInfo(chat model.Chat, activity analytics.Activity) {
	fmt.Fprintln(out.w, "Название:", chat.Name)
	fmt.Fprintln(out.w, "Тип:", chat.Type)
	fmt.Fprintln(out.w, "ID:", chat.ID)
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
