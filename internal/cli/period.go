package cli

import (
	"fmt"
	"time"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

const dateLayout = "02.01.2006"

func wrappedYear(now time.Time) int {
	if now.Month() == time.December {
		return now.Year()
	}
	return now.Year() - 1
}

type period struct {
	from, to, label, title string
}

func (c config) periods() (period, period, error) {
	var p, base period
	kinds := 0
	for _, set := range []bool{c.Year != "", c.Month != "", c.Last != 0, c.From != "" || c.To != ""} {
		if set {
			kinds++
		}
	}
	if kinds > 1 {
		return p, base, fmt.Errorf("выберите один период: -year, -month, -last или -from/-to")
	}
	if c.Year != "" || c.Month != "" {
		value, layout, pattern := c.Year, "2006", "ГГГГ"
		if c.Month != "" {
			value, layout, pattern = c.Month, "01.2006", "ММ.ГГГГ"
		}
		calendar := func(s string) (period, error) {
			start, err := time.Parse(layout, s)
			if err != nil || start.Year() < 1 || start.Format(layout) != s {
				return period{}, fmt.Errorf("неверный период, ожидается %s", pattern)
			}
			end := start.AddDate(1, 0, -1)
			title := "Итоги переписки за " + s + " год"
			if c.Month != "" {
				end = start.AddDate(0, 1, -1)
				title = fmt.Sprintf("Итоги переписки за %s %04d года", report.MonthName(start.Month()), start.Year())
			}
			return period{start.Format(dateLayout), end.Format(dateLayout), s, title}, nil
		}
		var err error
		p, err = calendar(value)
		if err != nil {
			return p, base, err
		}
		if c.Compare != "" {
			base, err = calendar(c.Compare)
			if err != nil {
				return p, base, fmt.Errorf("-compare: %w", err)
			}
		}
	} else {
		p.from, p.to = c.From, c.To
		start, end, err := analytics.DateBounds(c.From, c.To)
		if err != nil {
			return p, base, err
		}
		if c.Compare != "" {
			if c.From == "" || c.To == "" {
				return p, base, fmt.Errorf("-compare требует -year, -month или оба флага -from и -to")
			}
			other, err := time.Parse(dateLayout, c.Compare)
			if err != nil || other.Year() < 1 {
				return p, base, fmt.Errorf("-compare: ожидается дата ДД.ММ.ГГГГ")
			}
			// Верхняя граница DateBounds уже включает последний день
			days := int((end.Unix() - start.Unix()) / 86400)
			last := other.AddDate(0, 0, days-1)
			if last.Year() > 9999 {
				return p, base, fmt.Errorf("конец периода -compare выходит за пределы календаря")
			}
			p.label = p.from + " — " + p.to
			base = period{from: c.Compare, to: last.Format(dateLayout), label: c.Compare + " — " + last.Format(dateLayout)}
		}
	}
	if c.Compare != "" && base.from == p.from && base.to == p.to {
		return p, base, fmt.Errorf("периоды сравнения совпадают")
	}
	return p, base, nil
}

func lastDays(chat model.Chat, n int) period {
	var latest time.Time
	for _, msg := range chat.Messages {
		if msg.Type != "message" {
			continue
		}
		if d, err := analytics.ParseDate(msg.Date); err == nil && d.After(latest) {
			latest = d
		}
	}
	if latest.IsZero() {
		return period{}
	}
	start := latest.AddDate(0, 0, 1-min(n, 3660000))
	if start.Year() < 1 {
		start = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	return period{from: start.Format(dateLayout), to: latest.Format(dateLayout)}
}
