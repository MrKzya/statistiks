package cli

import (
	"fmt"
	"io"
	"strconv"
	"testing"
	"time"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
	"github.com/MrKzya/statistiks/internal/report/markdown"
)

func benchmarkChat(n int) model.Chat {
	chat := model.Chat{Messages: make([]model.Message, n)}
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	text := []byte(`"Доброе утро!"`)
	for i := range chat.Messages {
		d := start.Add(time.Duration(i) * (731 * 24 * time.Hour / time.Duration(n)))
		id := []string{"a", "b", "c", "d"}[i%4]
		m := model.Message{ID: i + 1, Type: "message", FromID: id, From: id, Date: d.Format("2006-01-02T15:04:05"), DateUnix: strconv.FormatInt(d.Unix(), 10)}
		if i%5 == 0 {
			m.Text = text
		} else {
			m.Photo = "pic"
		}
		chat.Messages[i] = m
	}
	return chat
}

func BenchmarkChat(b *testing.B) {
	for _, n := range []int{10000, 100000, 1000000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			chat := benchmarkChat(n)
			opts := report.Options{Top: 10}
			b.Run("Analysis", func(b *testing.B) {
				for b.Loop() {
					if _, err := report.Prepare(chat, opts); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Year", func(b *testing.B) {
				for b.Loop() {
					if _, err := analytics.FilterByDate(chat, "01.01.2024", "31.12.2024"); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Anonymous", func(b *testing.B) {
				cfg := config{Options: report.Options{Top: 10, Anonymous: true}}
				for b.Loop() {
					if _, err := cfg.analyze(chat); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Compare", func(b *testing.B) {
				cfg := config{Year: "2025", Compare: "2024", Options: opts}
				for b.Loop() {
					if _, err := cfg.analyze(chat); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Markdown", func(b *testing.B) {
				r, err := report.Prepare(chat, opts)
				if err != nil {
					b.Fatal(err)
				}
				for b.Loop() {
					markdown.Write(io.Discard, r)
				}
			})
		})
	}
}
