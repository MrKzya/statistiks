package cli

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"

	"github.com/MrKzya/statistiks/internal/report"
)

func TestWrappedInvalidFlags(t *testing.T) {
	for _, arg := range []string{"-month 01.2026", "-from 01.01.2026", "-to 01.01.2026", "-last 2", "-info", "-list-users", "-list-years", "-list-months"} {
		out := runCLI(t, "{}", 2, strings.Fields("-wrapped "+arg)...)
		containsAll(t, out, "-wrapped", "несовместим")
	}
	for _, value := range []string{"-1", "1.5", "abc", "0x10", "", "999999999999999999999"} {
		containsAll(t, runCLI(t, "{}", 2, "-max-users", value), "-max-users")
	}
	containsAll(t, runCLI(t, "{}", 0, "-help"), "-wrapped", "-max-users", "-wrapped -year 2025")
}

func TestWrappedReports(t *testing.T) {
	for _, format := range []string{"text", "md"} {
		run := func(args ...string) string {
			return runCLI(t, calendarChat, 0, append([]string{"-format", format, "-wrapped"}, args...)...)
		}
		prefix := ""
		if format == "md" {
			prefix = "# "
		}
		for _, extra := range [][]string{nil, {"-summary"}, {"-media", "-links", "-no-emoji"}, {"-user", "Аня", "-max-users", "0"}, {"-compare", "2025", "-anonymous", "-max-users", "1"}} {
			args := append([]string{"-year", "2024"}, extra...)
			out := run(args...)
			if !strings.HasPrefix(out, prefix+"Итоги 2024 года\n") {
				t.Fatalf("%v: %.80s", args, out)
			}
			checkTestOutput(t, out)
		}
		containsAll(t, run("-year", "2024"), "29.02.2024", "31.12.2024", "Номинации")
		containsAll(t, run("-year", "2024", "-summary", "-compare", "2025"), "2025 | 2024", "Сообщений | 1 | 2 | +1 | +100,00%", "Самый активный день")
		containsAll(t, run("-year", "2023"), "Итоги 2023 года", "Нет сообщений")
	}
}

func TestMaxUsersReports(t *testing.T) {
	chat := syntheticChat(t)
	for _, format := range []string{"text", "md"} {
		run := func(args ...string) string {
			out := runCLI(t, chat, 0, append([]string{"-format", format}, args...)...)
			if format == "md" {
				checkMarkdown(t, out)
			}
			return out
		}
		marker := "\nУчастник: "
		if format == "md" {
			marker = "<details>"
		}
		full := run()
		if full != run("-max-users", "10") || strings.Count(full, marker) != 3 {
			t.Fatal("Лишнее ограничение участников")
		}
		for _, limit := range []string{"0", "1", "2"} {
			out := run("-max-users", limit, "-top", "1")
			containsAll(t, out, "Показано участников: "+limit+" из 3", "Всего номинаций: 18", "Ира ↔ Олег", "Всего взаимодействий", "Количество отправителей")
			if fmt.Sprint(strings.Count(out, marker)) != limit {
				t.Fatalf("%s, лимит %s: неверное количество карточек", format, limit)
			}
			if limit == "0" {
				containsNone(t, out, "(#users)", "(#compare)", "Скорость ответа")
			}
			if limit == "1" && format == "md" {
				containsAll(t, out, "(#users)", "<summary>👤 Ира")
				containsNone(t, out, "(#compare)")
			}
			if limit == "2" && format == "md" {
				containsAll(t, out, "(#compare)", "Олег №1 — 1 сообщение")
				containsNone(t, out, "Олег №2 — 1 сообщение")
			}
		}
		for _, flag := range []string{"-list-users", "-list-years", "-list-months", "-summary", "-info", "-awards", "-interactions", "-text", "-links", "-media", "-emoji"} {
			if run(flag) != run(flag, "-max-users", "0") {
				t.Error("Лимит изменил", flag)
			}
		}
		if run("-user", "b") != run("-user", "b", "-max-users", "0") {
			t.Error("Лимит изменил личный отчёт")
		}
		if run("-min-messages", "2") != run("-min-messages", "2", "-max-users", "1") {
			t.Error("Порог должен применяться до лимита")
		}
		excluded := run("-year", "2026", "-exclude-user", "a", "-max-users", "1")
		containsAll(t, excluded, "Олег")
		containsNone(t, excluded, "Показано участников", "Ира")
		limited := run("-exclude-user", "Ира", "-anonymous", "-max-users", "1")
		containsAll(t, limited, "Показано участников: 1 из 2", "Яблоко_2")
		containsNone(t, limited, "Олег", "Ира")
		if limited != run("-exclude-user", "Ира", "-anonymous", "-max-users", "1") {
			t.Error("Недетерминированный порядок")
		}
		for _, flag := range []string{"-reactions", "-behavior", "-activity"} {
			out := run(flag, "-max-users", "0")
			containsNone(t, out, marker, "Личные стрики", "Скорость ответа")
		}
		sep := "\nСравнение периодов\n"
		if format == "md" {
			sep = "## 📊 Сравнение периодов\n"
		}
		_, want, _ := strings.Cut(run("-year", "2026", "-compare", "2025"), sep)
		for _, n := range []string{"0", "1"} {
			out := run("-max-users", n, "-year", "2026", "-compare", "2025")
			_, actual, found := strings.Cut(out, sep)
			if !found || actual != want {
				t.Error("Лимит изменил сравнение периодов")
			}
		}
		private := runCLI(t, chat, 0, "-format", format, "-wrapped", "-year", "2026", "-private", "-max-users", "1", "-no-toc")
		containsAll(t, private, "Голубика_1", "Яблоко_2", "Показано участников: 1 из 2")
		containsNone(t, private, "Ира", "Олег", "План поездки", "example", "палатку", "@map", "Доброе", "Содержание", "](#")
	}
}

// Контрольные суммы полных отчётов 0.9.0. Исключаем зависимость от часового пояса.
func TestLegacyReports(t *testing.T) {
	chat := strings.ReplaceAll(syntheticChat(t), "date_unixtime", "unused")
	for format, want := range map[string]string{
		"text": "117732ac36fea4053427cc96da448f5acb2c5e92b93a2ad15d52d9ebd8551182",
		"md":   "eeb4fc1215f3dbafcf93ebe05c644a0389fe314e6da601c6e9ca044d7d19b430",
	} {
		out := runCLI(t, chat, 0, "-format", format)
		out = strings.Replace(out, " v"+report.Version+"*", " v0.9.0*", 1)
		if fmt.Sprintf("%x", sha256.Sum256([]byte(out))) != want {
			t.Errorf("Изменился формат %s", format)
		}
	}
}

func TestMaxUsersPeriodOrder(t *testing.T) {
	const chat = `{"messages":[
 {"type":"message","from":"Яна","from_id":"z","date":"2025-01-02T10:00:00"},
 {"type":"message","from":"Яна","from_id":"z","date":"2025-01-02T11:00:00"},
 {"type":"message","from":"Аня","from_id":"a","date":"2025-01-02T12:00:00"},
 {"type":"message","from":"Аня","from_id":"a","date":"2024-01-02T13:00:00"},
 {"type":"message","from":"Аня","from_id":"a","date":"2024-01-02T14:00:00"}]}`
	for _, format := range []string{"text", "md"} {
		out := runCLI(t, chat, 0, "-wrapped", "-year", "2025", "-max-users", "1", "-format", format)
		if format == "md" {
			containsAll(t, out, "<summary>👤 Яна")
			containsNone(t, out, "<summary>👤 Аня")
		} else {
			containsAll(t, out, "Участник: Яна")
			containsNone(t, out, "Участник: Аня")
		}
	}
}
