package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestCalendarPeriods(t *testing.T) {
	for _, tc := range []struct{ args, from, to, base, end string }{
		{"-year 2026 -compare 2024", "01.01.2026", "31.12.2026", "01.01.2024", "31.12.2024"},
		{"-month 02.2024 -compare 02.2023", "01.02.2024", "29.02.2024", "01.02.2023", "28.02.2023"},
		{"-month 12.2026 -compare 11.2026", "01.12.2026", "31.12.2026", "01.11.2026", "30.11.2026"},
		{"-from 31.12.2025 -to 01.01.2026 -compare 28.02.2024", "31.12.2025", "01.01.2026", "28.02.2024", "29.02.2024"},
		{"-from 29.02.2024 -to 29.02.2024 -compare 01.01.2025", "29.02.2024", "29.02.2024", "01.01.2025", "01.01.2025"},
	} {
		cfg, err := parseFlags(strings.Fields(tc.args))
		if err != nil {
			t.Fatal(err)
		}
		p, b, err := cfg.periods()
		if err != nil || p.from != tc.from || p.to != tc.to || b.from != tc.base || b.to != tc.end {
			t.Errorf("%s: %+v %+v %v", tc.args, p, b, err)
		}
	}
	for i, name := range strings.Fields("январь февраль март апрель май июнь июль август сентябрь октябрь ноябрь декабрь") {
		p, _, err := (config{Month: fmt.Sprintf("%02d.2026", i+1)}).periods()
		if err != nil || p.title != "Итоги переписки за "+name+" 2026 года" {
			t.Error(p, err)
		}
	}
}

func TestInvalidAdvancedFlags(t *testing.T) {
	for _, args := range []string{
		"-year 0000", "-year 26", "-year 01.01.2026", "-year 2026-01", "-month 2026", "-month 2.2026", "-month 13.2026", "-month 00.2026", "-month 2026-12", "-month 01.12.2026",
		"-last -1", "-last 0", "-last +1", "-last 1.5", "-last 0x10", "-min-messages 0", "-exclude-user=", "-year=", "-month=", "-compare=",
		"-from 2025-01-01", "-to 02.2025", "-from 29.02.2025", "-to 31.04.2025", "-to 1.02.2025", "-year 2024 -month 01.2024", "-year 2024 -last 1", "-month 01.2024 -last 1", "-year 2024 -from 01.01.2024", "-month 01.2024 -to 01.01.2024", "-last 1 -to 01.01.2024",
		"-compare 2024", "-last 1 -compare 2025", "-from 01.01.2024 -compare 01.01.2023", "-to 31.12.2024 -compare 01.01.2023", "-year 2024 -compare 2024", "-month 01.2024 -compare 01.2024", "-year 2024 -compare 01.2023", "-month 12.2024 -compare 2023", "-month 12.2024 -compare 01.01.2024",
		"-from 01.01.2025 -to 10.01.2025 -compare 01.01.2025", "-from 01.01.2025 -to 10.01.2025 -compare 2024", "-from 01.01.2025 -to 10.01.2025 -compare 31.12.9999",
		"-info -list-users", "-summary -activity", "-info -compare 2024 -year 2025", "-info=bad",
	} {
		out := runCLI(t, "{}", 2, strings.Fields(args)...)
		if strings.Count(out, "\n") != 1 || strings.TrimSpace(out) == "" {
			t.Errorf("%s: %q", args, out)
		}
	}
}

func TestLastDays(t *testing.T) {
	chat := model.Chat{Messages: []model.Message{{Type: "message", Date: "2025-01-01T23:59:59"}, {Type: "message", Date: "wrong"}, {Type: "service", Date: "2027-01-01T00:00:00"}, {Type: "message", Date: "2024-12-31T23:59:59"}}}
	for n, from := range map[int]string{1: "01.01.2025", 2: "31.12.2024", 367: "01.01.2024", 999999999: "01.01.0001"} {
		if p := lastDays(chat, n); p.from != from || p.to != "01.01.2025" {
			t.Error(n, p)
		}
	}
}

func TestWrappedYear(t *testing.T) {
	zone := time.FixedZone("UTC+3", 3*60*60)
	for _, tc := range []struct {
		date string
		want int
	}{
		{"2026-01-01 00:00", 2025}, {"2026-11-30 23:59", 2025}, {"2026-12-01 00:00", 2026},
		{"2026-12-31 23:59", 2026}, {"2027-01-01 00:00", 2026}, {"2024-02-29 12:00", 2023},
	} {
		now, err := time.ParseInLocation("2006-01-02 15:04", tc.date, zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := wrappedYear(now); got != tc.want {
			t.Errorf("%s: получили %d вместо %d", tc.date, got, tc.want)
		}
		cfg, err := parseFlagsAt([]string{"-wrapped", "-compare", "2020"}, now)
		if err != nil || cfg.Year != fmt.Sprint(tc.want) {
			t.Errorf("%s: %s %v", tc.date, cfg.Year, err)
		}
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, zone)
	cfg, err := parseFlagsAt([]string{"-wrapped", "-year", "2024"}, now)
	if err != nil || cfg.Year != "2024" {
		t.Fatal(cfg, err)
	}
	if _, err := parseFlagsAt([]string{"-wrapped", "-compare", "2026"}, now); err == nil {
		t.Error("Не отклонено сравнение одинаковых лет")
	}
}
