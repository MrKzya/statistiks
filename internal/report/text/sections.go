package text

import (
	"fmt"
	"strings"
)

func (out textOutput) sections() {
	r := out.data
	c, t, reactions, _ := r.Selected()
	if out.Text {
		out.printTextStats(t)
		if r.User != nil {
			out.signatures(r.User, r.Stats)
		}
	}
	if out.Media {
		fmt.Fprintln(out.w, "\nМедиа и вложения")
		out.printCounters(c)
	}
	if out.Links {
		out.printLinkStats(t.Links, t.Messages)
	}
	if out.Emoji {
		out.printEmojiStats(t)
	}
	if out.Reactions {
		out.printReactionStats(reactions, c.Messages)
		if r.User != nil {
			out.printSentReactions(r.Stats.SentReactions[r.User.ID], r.Stats.Users)
		} else {
			for _, u := range out.participants() {
				fmt.Fprintln(out.w, "\nУчастник:", u.Name)
				out.printReactionStats(u.Reactions, u.Messages)
				out.printSentReactions(r.Stats.SentReactions[u.ID], r.Stats.Users)
			}
		}
	}
}

func (out textOutput) info() {
	r := out.data
	if r.User != nil {
		fmt.Fprintln(out.w, "Участник:", r.User.Name)
	}
	if out.Mode == "summary" {
		fmt.Fprintln(out.w, r.ModeTitle())
	}
	for _, t := range r.InfoTables(func(s string) string { return s }) {
		fmt.Fprintln(out.w, t.Title)
		for _, row := range t.Rows {
			switch len(row) {
			case 4:
				fmt.Fprintf(out.w, "%s. %s — %s (%s)\n", row[0], row[1], row[2], row[3])
			case 3:
				fmt.Fprintf(out.w, "%s. %s — %s\n", row[0], row[1], row[2])
			default:
				sep := ": "
				if strings.HasPrefix(out.Mode, "list-") {
					sep = " — "
				}
				fmt.Fprintln(out.w, strings.Join(row, sep))
			}
		}
		if total := r.ListTotal(len(t.Rows)); total != "" {
			fmt.Fprintln(out.w, total)
		}
	}
}
