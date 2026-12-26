package markdown

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/MrKzya/statistiks/internal/analytics"
	"github.com/MrKzya/statistiks/internal/report"
)

// Числовые ссылки на символы безопасны и в таблицах, и внутри summary
func mdEscape(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case unicode.IsControl(r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r):
			b.WriteByte(' ')
		case unicode.Is(unicode.Cf, r) && r != '\u200d':
			continue
		case r == '@':
			// GFM распознаёт почту даже после декодирования символа @
			b.WriteString("&#64;<!-- -->")
		case strings.ContainsRune("!#$%&()*+./:;<=>?[\\]^_`{|}~", r):
			fmt.Fprintf(&b, "&#%d;", r)
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func groupDigits(s string) string {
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

func number(n int) string { return groupDigits(strconv.Itoa(n)) }

func decimal(n float64) string {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return "—"
	}
	whole, frac, _ := strings.Cut(strconv.FormatFloat(n, 'f', 2, 64), ".")
	return groupDigits(whole) + "," + frac
}

func percent(n, total int) string   { return decimal(analytics.Percentage(n, total)) + "%" }
func withShare(n, total int) string { return number(n) + " (" + percent(n, total) + ")" }
func timestamp(t time.Time) string  { return t.Format("02.01.2006 15:04:05") }
func seconds(n float64) string      { return report.FormatDuration(int(math.Round(n))) }

func placeLabel(n int) string {
	if n <= 3 {
		return []string{"🥇", "🥈", "🥉"}[n-1]
	}
	return number(n)
}

func bar(n, maximum int) string {
	if maximum <= 0 || n <= 0 {
		return ""
	}
	size := int(math.Round(20 * float64(n) / float64(maximum)))
	if size == 0 {
		return "▏"
	}
	return strings.Repeat("█", min(20, size))
}

func (m *markdown) line(s string) { fmt.Fprintln(m.w, s) }

func (m *markdown) heading(title string) {
	m.line("\n" + strings.Repeat("#", m.level) + " " + title + "\n")
}

// Двоеточие перед названием задаёт выравнивание вправо
func (m *markdown) table(columns ...string) {
	align := make([]string, len(columns))
	for i, col := range columns {
		align[i] = "---"
		if strings.HasPrefix(col, ":") {
			columns[i] = col[1:]
			align[i] = "---:"
		}
	}
	m.line("| " + strings.Join(columns, " | ") + " |")
	m.line("|" + strings.Join(align, "|") + "|")
}

func (m *markdown) row(cells ...any) {
	for _, cell := range cells {
		if n, ok := cell.(int); ok {
			cell = number(n)
		}
		fmt.Fprint(m.w, "| ", cell, " ")
	}
	m.line("|")
}

func (m *markdown) metrics() { m.table("Показатель", ":Значение") }

func (m *markdown) ranking(title string, items []analytics.Frequency, people bool) {
	if len(items) == 0 {
		return
	}
	m.heading(title)
	m.table(":Место", "Значение", ":Количество")
	for i, item := range items {
		label := mdEscape(item.Value)
		if people {
			label = m.name(item.Value)
		}
		m.row(i+1, label, item.Count)
	}
}

func (m *markdown) chart(title, label string, labels []string, values []int, total int) {
	m.heading(title)
	if len(values) == 0 {
		m.line("Нет данных.")
		return
	}
	if total > 0 {
		m.table(label, ":Ответов", ":Доля", "Распределение")
	} else {
		m.table(label, ":Сообщений", "Распределение")
	}
	maximum := values[analytics.MaxIndex(values)]
	for i, n := range values {
		graph := bar(n, maximum)
		if graph != "" {
			graph = "`" + graph + "`"
		}
		if total > 0 {
			m.row(labels[i], n, percent(n, total), graph)
		} else {
			m.row(labels[i], n, graph)
		}
	}
}
