package cli

import (
	"os"
	"strings"
	"testing"
)

const calendarChat = `{"name":"Тест","messages":[
 {"type":"message","from":"Аня","from_id":"first","date":"2024-02-29T23:59:59","date_unixtime":"1709251199","text":"Привет"},
 {"type":"message","from":"Борис","from_id":"second","date":"2024-12-31T23:59:59","date_unixtime":"1735689599","photo":"x"},
 {"type":"message","from":"Борис","from_id":"second","date":"2025-01-01T00:00:00","date_unixtime":"1735689600","text":"Ответ"},
 {"type":"service","date":"2026-01-01T00:00:00"},
 {"type":"message","from":"Аня","from_id":"first","date":"нет даты"}]}`

func syntheticChat(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../report/testdata/chat.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func containsAll(t *testing.T, out string, want ...string) {
	t.Helper()
	checkTestOutput(t, out)
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("Нет %q в %.160s", s, out)
		}
	}
}

func containsNone(t *testing.T, out string, forbidden ...string) {
	t.Helper()
	for _, s := range forbidden {
		if strings.Contains(out, s) {
			t.Errorf("Лишний фрагмент %q в %.160s", s, out)
		}
	}
}

func TestAdvancedPeriodsCLI(t *testing.T) {
	for _, format := range []string{"text", "md"} {
		run := func(args ...string) string {
			out := runCLI(t, calendarChat, 0, append([]string{"-format", format}, args...)...)
			if format == "md" {
				checkMarkdown(t, out)
			}
			return out
		}
		containsAll(t, run("-year", "2024", "-compare", "2025"), "Итоги переписки за 2024 год", "2025 | 2024", "Сообщений | 1 | 2 | +1 | +100,00%", "Фотографий | 0 | 1 | +1 | Новое")
		containsAll(t, run("-month", "02.2024", "-compare", "12.2024"), "Итоги переписки за февраль 2024 года", "12.2024 | 02.2024", "Фотографий | 1 | 0 | −1 | −100,00%")
		containsAll(t, run("-from", "31.12.2024", "-to", "01.01.2025", "-compare", "28.02.2024", "-media"), "28.02.2024 — 29.02.2024", "Сообщений | 1 | 2")
		containsAll(t, run("-summary", "-year", "2025", "-compare", "2024", "-user", "Борис", "-anonymous"), "Яблоко_2", "Доля сообщений | 50,00% | 100,00% | +50,00 п. п.", "Среднее время ответа | — | — | — | —")
		containsAll(t, run("-year", "2025", "-compare", "2024", "-user", "Аня", "-media"), "Аня", "Нет сообщений", "Сообщений | 1 | 0 | −1 | −100,00%")
		containsAll(t, run("-year", "2020", "-info"), "Нет сообщений")
		containsAll(t, run("-last", "1", "-list-users", "-anonymous"), "Яблоко_2", "1 сообщение", "100,00%")
		containsAll(t, run("-last", "2", "-list-users"), "2 сообщения", "100,00%")
		containsAll(t, run("-list-years"), "2024", "2025", "Всего лет: 2")
		months := run("-list-months", "-year", "2024")
		containsAll(t, months, "Февраль 2024", "Декабрь 2024", "Всего месяцев: 2")
		if strings.Index(months, "Февраль") > strings.Index(months, "Декабрь") {
			t.Error("Неверный порядок месяцев")
		}
		containsNone(t, months, "Январь", "2025")
	}
	containsAll(t, runCLI(t, `{"messages":[{"type":"message"}]}`, 0, "-last", "1"), "Нет сообщений")
}

func TestAdvancedPrivacyAndSections(t *testing.T) {
	chat := syntheticChat(t)
	chat = strings.NewReplacer(`"a"`, `"secretID"`, `"c"`, `"secretReactor"`, `"42"`, `"99999999"`, `"id": 42`, `"id": 99999999`).Replace(chat)
	for _, format := range []string{"text", "md"} {
		run := func(args ...string) string {
			args = append([]string{"-format", format}, args...)
			out := runCLI(t, chat, 0, args...)
			if format == "md" && !strings.Contains(strings.Join(args, " "), "-no-") {
				checkMarkdown(t, out)
			}
			return out
		}
		out := run("-anonymous")
		containsAll(t, out, "Голубика_1", "Яблоко_2", "Клубника_3", "Источник")
		containsNone(t, out, "Ира", "Олег", "План поездки", "secretID", "secretReactor", "99999999", "Клуб\n", "@map")
		if out != run("-anonymous") {
			t.Fatal("Отчёты различаются")
		}
		for _, args := range [][]string{nil, {"-user", "Ира"}, {"-summary", "-top", "1"}, {"-links", "-text", "-emoji", "-reactions", "-interactions", "-media", "-behavior", "-awards"}, {"-year", "2026", "-compare", "2025"}, {"-list-users"}} {
			out := run(append([]string{"-private"}, args...)...)
			containsAll(t, out, "Голубика_1")
			containsNone(t, strings.ToLower(out), "ира ", "олег", "план поездки", "secretid", "secretreactor", "99999999", "палатк", "рюкзак", "доброе", "example", "@map", "pic.jpg", "клуб\n", "источник_", "бот_")
		}
		containsAll(t, run("-private"), "Уникальных словоформ", "Уникальных источников", "Всего ссылок", "Сообщений через ботов")
		out = run("-text", "-media", "-emoji", "-reactions", "-links", "-interactions", "-no-emoji", "-no-toc")
		containsAll(t, out, "Текстовая статистика", "Медиа и вложения", "Всего ссылок", "Всего эмодзи", "😄", "Получено реакций", "Поставленные реакции", "Взаимодействия")
		containsNone(t, out, "Содержание", "<a id=", "](#", "Номинации", "Поведенческая статистика", "📷", "📊", "🤝")
		containsNone(t, run("-awards", "-no-emoji"), "🏆", "🥇", "🥈", "🥉", "🤝")
		containsNone(t, run("-text", "-user", "Ира"), "Всего ссылок", "Всего эмодзи", "Взаимодействия", "Медиа и вложения")
		containsAll(t, run("-user", "b", "-reactions", "-emoji", "-anonymous", "-top", "1"), "Яблоко_2", "Поставленные реакции", "Всего эмодзи")
		containsAll(t, run("-list-users"), "Олег №1", "Олег №2", "Всего участников: 3", "71,43%")
		containsAll(t, run("-info", "-user", "Ира"), "Частная группа", "Начало", "Конец", "Продолжительность", "Активных дней")
		containsAll(t, run("-summary", "-top", "1"), "Самый активный час", "Медианное время ответа", "Рейтинг по количеству наград", "00:00:15")
		containsNone(t, run("-min-messages", "99"), "Олег", "Ира")
		containsAll(t, run("-list-users", "-min-messages", "99"), "Всего участников: 0")
		out = run("-min-messages", "2")
		containsNone(t, out, "Олег")
		containsAll(t, out, "Ира", "Количество отправителей")
	}
}

func TestAdvancedFilters(t *testing.T) {
	chat := syntheticChat(t)
	containsAll(t, runCLI(t, chat, 0, "-exclude-user", "b", "-exclude-user", "d", "-exclude-forwards"), "Сообщений: 4", "Получено реакций: 1", "Количество отправителей: 1")
	containsAll(t, runCLI(t, chat, 0, "-exclude-forwards", "-summary"), "Сообщений: 6", "Ответов на сообщения: 1")
	containsAll(t, runCLI(t, chat, 0, "-exclude-user", "Ира", "-anonymous", "-list-users"), "Яблоко_2", "Клубника_3")
	containsAll(t, runCLI(t, chat, 0, "-min-messages", "2", "-list-users"), "71,43%", "Всего участников: 1")
	containsAll(t, runCLI(t, chat, 0, "-min-messages", "3", "-last", "2", "-list-users", "-user", "Ира"), "5 сообщений")
	containsAll(t, runCLI(t, chat, 1, "-user", "Ира", "-min-messages", "4", "-last", "1"), "порог")
	containsAll(t, runCLI(t, chat, 1, "-exclude-user", "Олег"), "несколько")
	containsAll(t, runCLI(t, chat, 1, "-exclude-user", "Некто"), "не найден")
	containsAll(t, runCLI(t, chat, 2, "-exclude-user", "Ира", "-user", "a"), "исключить")
	containsAll(t, runCLI(t, chat, 1, "-user", "Некто", "-year", "2026", "-compare", "2025"), "не найден")
	containsAll(t, runCLI(t, chat, 0, "-user", "Ира", "-summary", "-year", "2026", "-compare", "2025"), "Диалогов | 0 | 2", "Среднее время ответа: 00:00:20")
	for _, test := range []struct {
		code int
		args string
	}{{1, "-private -user Секрет"}, {2, "-anonymous -year Секрет"}, {1, "-private -output Секрет/x"}, {1, "-private -input Секрет"}} {
		out := runCLI(t, chat, test.code, strings.Fields(test.args)...)
		containsNone(t, out, "Секрет", "Ира", "Олег")
	}
}

func TestAdvancedHelp(t *testing.T) {
	out := runCLI(t, "", 0, "-help")
	containsAll(t, out, "-year 2026 -compare 2025", "-month 12.2026 -compare 11.2026", "-compare 01.09.2025", "-last 30", "-exclude-user", "-no-toc", "-private")
}

func TestPrivateUntrustedFields(t *testing.T) {
	const chat = `{"name":"секрет","type":"секрет","id":123456789,"messages":[
 {"type":"message","from":"секрет","from_id":"секретныйID","text":"секрет секрет секрет","date":"секрет","via_bot":"@секрет","forwarded_from":"секрет","file":"секрет.pdf",
 "reactions":[{"emoji":"секрет","count":1,"recent":[{"from_id":"секретныйРеактор"}]}],
 "text_entities":[{"type":"text_link","text":"секрет","href":"https://hidden.example/секрет"}]}]}`
	for _, format := range []string{"text", "md"} {
		for _, flags := range [][]string{nil, {"-info"}, {"-summary"}, {"-reactions", "-emoji", "-links", "-text"}, {"-user", "секретныйID"}} {
			out := runCLI(t, chat, 0, append([]string{"-format", format, "-private"}, flags...)...)
			checkTestOutput(t, out)
			containsNone(t, strings.ToLower(out), "секрет", "123456789", "hidden", "example")
		}
	}
}

func TestEmptySections(t *testing.T) {
	containsAll(t, runCLI(t, "{}", 0, "-interactions", "-awards"), "Взаимодействия отсутствуют", "Нет номинаций")
	containsAll(t, runCLI(t, calendarChat, 0, "-info", "-info=false", "-list-users"), "Участники переписки")
	containsAll(t, runCLI(t, `{"messages":[{"type":"message","from":"Без ID"}]}`, 1, "-user", "Без ID", "-year", "2026", "-compare", "2025"), "нет ID")
}
