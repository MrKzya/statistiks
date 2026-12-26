package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Данные для обоих форматов отчёта
type report struct {
	Config
	chat                Chat
	full                bool
	user                *UserStats
	stats               Stats
	activity            Activity
	behavior            BehaviorStats
	interactions, pairs []Interaction
	awards              []Award
}

func prepareReport(chat Chat, c Config) (*report, error) {
	r := &report{Config: c, chat: chat, full: !c.Activity && !c.Behavior && !c.Awards}
	r.stats = calculateStats(chat)
	if c.User != "" {
		user, err := findUser(r.stats, c.User)
		if err != nil {
			return nil, err
		}
		if user.ID == "" {
			return nil, fmt.Errorf("у участника нет ID")
		}
		r.user = user
	}

	// Сначала определяем победителей среди всех участников
	r.activity = calculateActivity(chat)
	r.behavior = calculateBehavior(chat)
	r.interactions = calculateInteractions(r.stats, r.behavior)
	r.awards = calculateAwards(r.stats, r.activity, r.behavior)
	r.pairs = bestPairs(r.interactions)
	if r.user != nil {
		id := r.user.ID
		r.interactions = userInteractions(r.interactions, id)
		r.pairs = userInteractions(r.pairs, id)
		r.awards = userAwards(r.awards, id)
		r.activity = calculateUserActivity(chat, id)
	}
	return r, nil
}

func interactionTotals(items []Interaction) (int, int) {
	replies, reactions := 0, 0
	for _, item := range items {
		replies += item.Replies
		reactions += item.Reactions
	}
	return replies, reactions
}

func (r *report) writeTo(dst io.Writer) error {
	w := bufio.NewWriter(dst)
	if r.Format == "md" {
		writeMarkdown(w, r)
	} else {
		textOutput{r.Config, w}.write(r)
	}
	return w.Flush()
}

func (r *report) export() error {
	if r.Output == "" {
		return r.writeTo(os.Stdout)
	}
	return saveReport(r.Input, r.Output, r.writeTo)
}

// Заменяем старый отчёт только после успешной записи и закрытия файла
func saveReport(input, output string, write func(io.Writer) error) error {
	src, err := os.Stat(input)
	if err != nil {
		return err
	}
	dst, err := os.Stat(output)
	if err == nil {
		if os.SameFile(src, dst) {
			return fmt.Errorf("выходной файл совпадает с входным")
		}
		if !dst.Mode().IsRegular() {
			return fmt.Errorf("ожидался обычный файл: %s", output)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(output), ".statistiks-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), output)
}
