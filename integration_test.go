package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// Запускаем CLI в отдельной директории и проверяем оба потока
func runCLI(t *testing.T, data string, wantCode int, args ...string) string {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir("data", 0755); err != nil {
		t.Fatal(err)
	}
	path := "data/result.json"
	if slices.Contains(args, "-input") {
		path = "chat.json"
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	stdout, err := os.Create("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer stdout.Close()
	stderr, err := os.Create("stderr.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer stderr.Close()

	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout, stderr
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()

	code := run(args)
	out, err := os.ReadFile(stdout.Name())
	if err != nil {
		t.Fatal(err)
	}
	diagnostic, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}

	if code != wantCode {
		t.Fatalf("%v: код %d вместо %d, stderr: %s", args, code, wantCode, diagnostic)
	}
	if code != 0 {
		if len(out) != 0 {
			t.Errorf("Вывод при ошибке: %s", out)
		}
		return string(diagnostic)
	}
	if len(diagnostic) != 0 {
		t.Errorf("Неожиданная ошибка: %s", diagnostic)
	}
	return string(out)
}

func runTestChat(t *testing.T, data string) string {
	t.Helper()
	return runCLI(t, data, 0)
}

// Проверяем вывод на наличие ошибок
func checkTestOutput(t *testing.T, output string) {
	t.Helper()

	if strings.TrimSpace(output) == "" {
		t.Fatal("Программа ничего не вывела")
	}

	forbidden := []string{
		"NaN",
		"+Inf",
		"-Inf",
		"panic:",
		"Ошибка загрузки переписки",
		"%!",
	}

	for _, value := range forbidden {
		if strings.Contains(output, value) {
			t.Errorf("В выводе обнаружено %q", value)
		}
	}
}

func TestIntegrationEmptyChat(t *testing.T) {
	output := runTestChat(t, `{
        "name": "Пустая переписка",
        "type": "personal_chat",
        "id": 1,
        "messages": []
    }`)

	checkTestOutput(t, output)

	if !strings.Contains(output, "Количество отправителей: 0") {
		t.Error("Ожидалось отсутствие отправителей")
	}
}

func TestIntegrationServiceMessages(t *testing.T) {
	output := runTestChat(t, `{
        "name": "Служебные сообщения",
        "type": "private_group",
        "id": 1,
        "messages": [
            {
                "id": 1,
                "type": "service",
                "date": "2026-01-01T10:00:00",
                "date_unixtime": "1767261600",
                "actor": "Влад",
                "actor_id": "user1",
                "action": "create_group"
            }
        ]
    }`)

	checkTestOutput(t, output)

	if !strings.Contains(output, "Количество отправителей: 0") {
		t.Error("Служебное сообщение попало в статистику")
	}
}

func TestIntegrationSingleUser(t *testing.T) {
	output := runTestChat(t, `{
        "name": "Тест",
        "type": "personal_chat",
        "id": 1,
        "messages": [
            {
                "id": 1,
                "type": "message",
                "date": "2026-01-01T10:00:00",
                "date_unixtime": "1767261600",
                "from": "Влад",
                "from_id": "user1",
                "text": "Привет мир"
            }
        ]
    }`)

	checkTestOutput(t, output)

	expected := []string{
		"Количество отправителей: 1",
		"Участник: Влад",
		"Текстовых сообщений: 1",
		"Слов: 2",
		"Всего диалогов: 1",
		"Диалогов без ответа: 1",
		"Болтун",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("Не найдено %q", value)
		}
	}

	if strings.Contains(output, "Неразлучные") {
		t.Error("Парная номинация выдана одному участнику")
	}
}

const groupChat = `{
        "name": "Тестовая группа",
        "type": "private_group",
        "id": 123,
        "messages": [
            {
                "id": 1,
                "type": "message",
                "date": "2026-01-01T10:00:00",
                "date_unixtime": "1767261600",
                "from": "Влад",
                "from_id": "user1",
                "text": "Привет! Как дела? 😂",
                "reactions": [
                    {
                        "type": "emoji",
                        "count": 1,
                        "emoji": "👍",
                        "recent": [
                            {
                                "from": "Миша",
                                "from_id": "user2",
                                "date": "2026-01-01T10:00:05"
                            }
                        ]
                    }
                ]
            },
            {
                "id": 2,
                "type": "message",
                "date": "2026-01-01T10:00:10",
                "date_unixtime": "1767261610",
                "from": "Миша",
                "from_id": "user2",
                "reply_to_message_id": 1,
                "text": "ВСЁ ОТЛИЧНО!!! 🔥"
            },
            {
                "id": 3,
                "type": "message",
                "date": "2026-01-01T10:01:00",
                "date_unixtime": "1767261660",
                "from": "Влад",
                "from_id": "user1",
                "reply_to_message_id": 2,
                "text": [
                    "Посмотри ",
                    {
                        "type": "link",
                        "text": "https://github.com/MrKzya"
                    }
                ],
                "text_entities": [
                    {
                        "type": "plain",
                        "text": "Посмотри "
                    },
                    {
                        "type": "link",
                        "text": "https://github.com/MrKzya"
                    }
                ]
            },
            {
                "id": 4,
                "type": "message",
                "date": "2026-01-01T10:02:00",
                "date_unixtime": "1767261720",
                "from": "Миша",
                "from_id": "user2",
                "photo": "photos/photo_1.jpg",
                "photo_file_size": 1024,
                "text": ""
            },
            {
                "id": 5,
                "type": "message",
                "date": "2026-01-01T10:03:00",
                "date_unixtime": "1767261780",
                "from": "Влад",
                "from_id": "user1",
                "forwarded_from": "Тестовый канал",
                "text": "Интересная новость"
            },
            {
                "id": 6,
                "type": "message",
                "date": "2026-01-01T10:04:00",
                "date_unixtime": "1767261840",
                "from": "Миша",
                "from_id": "user2",
                "via_bot": "@testbot",
                "text": "Результат поиска"
            },
            {
                "id": 7,
                "type": "message",
                "date": "2026-01-02T10:00:00",
                "date_unixtime": "1767348000",
                "from": "Влад",
                "from_id": "user1",
                "edited": "2026-01-02T10:01:00",
                "text": "Доброе утро!"
            }
        ]
    }`

func TestIntegrationGroupChat(t *testing.T) {
	output := runTestChat(t, groupChat)
	checkTestOutput(t, output)

	expected := []string{
		"Количество отправителей: 2",
		"Участник: Влад",
		"Участник: Миша",
		"Фотографий: 1",
		"Получено реакций: 1",
		"Пересланных сообщений: 1",
		"Уникальных источников пересылок: 1",
		"Сообщений через ботов: 1",
		"Уникальных ботов: 1",
		"С отметкой редактирования: 1",
		"Активных дней: 2",
		"Всего диалогов: 2",
		"Диалогов без ответа: 1",
		"Уникальных пар: 1",
		"Всего взаимодействий: 3",
		"Неразлучные",
		"Номинации",
		"Рейтинг по количеству наград",
	}

	for _, value := range expected {
		if !strings.Contains(output, value) {
			t.Errorf("Не найдено %q", value)
		}
	}
}

func TestIntegrationInvalidJSON(t *testing.T) {
	output := runCLI(t, `{"messages": [`, 1)

	if !strings.Contains(output, "Ошибка загрузки переписки") {
		t.Error("Ожидалась ошибка загрузки переписки")
	}

	if strings.Contains(output, "Статистика переписки") {
		t.Error("Статистика рассчитана для повреждённого JSON")
	}
}

func TestIntegrationSections(t *testing.T) {
	// Все сочетания разделов для общего и личного отчётов
	for _, personal := range []bool{false, true} {
		for mask := range 8 {
			args := []string{"-input", "chat.json", "-top", "1", "-from", "01.01.2026", "-to", "01.01.2026"}
			if personal {
				args = append(args, "-user", "  мИША ")
			}
			for i, flag := range []string{"-activity", "-behavior", "-awards"} {
				if mask&(1<<i) != 0 {
					args = append(args, flag)
				}
			}
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				out := runCLI(t, groupChat, 0, args...)
				checkTestOutput(t, out)
				full := mask == 0
				activity := full || mask&1 != 0
				behavior := full || mask&2 != 0
				awards := full || mask&4 != 0
				for value, want := range map[string]bool{
					"Статистика переписки":         full && !personal,
					"Фотографий: 1":                full,
					"Топ-1 слов без стоп-слов":     full,
					"Участник: Миша":               personal || full,
					"Участник: Влад":               full && !personal,
					"Активность переписки":         activity && !personal,
					"Активность участника":         activity && personal,
					"10:00 — 3\n":                  activity && personal,
					"10:00 — 6\n":                  activity && !personal,
					"Всего диалогов: 1":            behavior && !personal,
					"Начато диалогов: 0 (0.00%)":   behavior && (personal || full),
					"Топ-1 пар участников":         behavior,
					"Неразлучные":                  awards,
					"Болтун":                       awards,
					"Фотограф\n":                   awards,
					"Инициатор":                    awards && !personal,
					"Рейтинг по количеству наград": awards && !personal,
					"Выиграно номинаций":           awards && personal,
					"02.01.2026":                   false,
				} {
					if strings.Contains(out, value) != want {
						t.Errorf("Ожидалось наличие %q: %t", value, want)
					}
				}
			})
		}
	}
}

func TestIntegrationPersonal(t *testing.T) {
	out := runCLI(t, groupChat, 0, "-user", "user2", "-top", "1")
	checkTestOutput(t, out)
	for _, value := range []string{
		"Участник: Миша", "Активность: 42.86%", "Сообщений: 3", "Активных дней: 1",
		"Всего поставлено: 1", "Получено от других участников: 1", "Отправлено ответов: 1",
		"Самый быстрый ответ: 00:00:10", "Максимум сообщений подряд: 1",
		"Завершено диалогов: 1 (50.00%)", "Всего взаимодействий: 3", "Фотограф\n",
	} {
		if !strings.Contains(out, value) {
			t.Errorf("Не найдено %q", value)
		}
	}
	for _, value := range []string{"Болтун", "Инициатор", "Участник: Влад", "Совместный стрик", " 2. ", "Статистика переписки"} {
		if strings.Contains(out, value) {
			t.Errorf("Лишний вывод %q", value)
		}
	}
}

func TestIntegrationDates(t *testing.T) {
	for _, test := range []struct{ flag, date, want string }{
		{"-from", "02.01.2026", "Сообщений с корректной датой: 1\n"},
		{"-to", "01.01.2026", "Сообщений с корректной датой: 3\n"},
		{"-from", "01.01.2026", "Сообщений с корректной датой: 4\n"},
	} {
		t.Run(test.flag+test.date, func(t *testing.T) {
			out := runCLI(t, groupChat, 0, test.flag, test.date, "-user", "Влад", "-activity")
			if !strings.Contains(out, test.want) {
				t.Errorf("Не найдено %q", test.want)
			}
		})
	}
}

func TestIntegrationHelpAndVersion(t *testing.T) {
	for _, flag := range []string{"-h", "-help", "--help", "-version"} {
		t.Run(flag, func(t *testing.T) {
			out := runCLI(t, "", 0, "-input", "missing.json", flag)
			if flag == "-version" {
				if out != "statistiks 0.7.0\n" {
					t.Error(out)
				}
				return
			}
			for _, name := range []string{"-format", "-output", "-input", "-user", "-top", "-from", "-to", "-activity", "-behavior", "-awards", "-version"} {
				if !strings.Contains(out, name) {
					t.Errorf("В справке нет %s", name)
				}
			}
		})
	}
}

func TestIntegrationErrors(t *testing.T) {
	const chat = `{"messages":[
 {"type":"message","from":"Иван","from_id":"1"},
 {"type":"message","from":"Иван","from_id":"2"},
 {"type":"message","from":"Анна"}
 ]}`
	for _, test := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"-unknown"}, 2, "unknown"},
		{[]string{"extra"}, 2, "неизвестный аргумент"},
		{[]string{"-top", "0"}, 2, "больше нуля"},
		{[]string{"-top", "abc"}, 2, "invalid value"},
		{[]string{"-user"}, 2, "needs an argument"},
		{[]string{"-user="}, 2, "не указано"},
		{[]string{"-user", "  "}, 2, "не указано"},
		{[]string{"-input="}, 2, "не указано"},
		{[]string{"-from="}, 2, "не указано"},
		{[]string{"-to="}, 2, "не указано"},
		{[]string{"-input", "missing.json", "-from", "31.02.2026"}, 2, "неверная начальная дата"},
		{[]string{"-to", "2026"}, 2, "неверная конечная дата"},
		{[]string{"-from", "02.01.2026", "-to", "01.01.2026"}, 2, "позже конечной"},
		{[]string{"-input", "missing.json"}, 1, "Ошибка загрузки"},
		{[]string{"-user", "Иван"}, 1, "несколько участников"},
		{[]string{"-user", "Анна"}, 1, "нет ID"},
		{[]string{"-user", "Илья"}, 1, "не найден"},
		{[]string{"-user", "1", "-from", "01.01.2026"}, 1, "не найден"},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			diagnostic := runCLI(t, chat, test.code, test.args...)
			if strings.Count(diagnostic, test.want) != 1 {
				t.Errorf("Ошибка: %q, ожидалось %q один раз", diagnostic, test.want)
			}
		})
	}
}

func TestIntegrationPairs(t *testing.T) {
	const chat = `{"messages":[
 {"type":"message","id":1,"from":"Аня","from_id":"a","date_unixtime":"10","text":"Привет мир"},
 {"type":"message","id":2,"from":"Борис","from_id":"b","date_unixtime":"20","reply_to_message_id":1},
 {"type":"message","id":3,"from":"Аня","from_id":"a","date_unixtime":"30","reply_to_message_id":2},
 {"type":"message","id":4,"from":"Вера","from_id":"c","date_unixtime":"40","reply_to_message_id":1},
 {"type":"message","id":5,"from":"Борис","from_id":"b","date_unixtime":"50","reply_to_message_id":4},
 {"type":"message","id":6,"from":"Борис","from_id":"b","date_unixtime":"60","reply_to_message_id":1}
 ]}`
	t.Run("пары до ограничения", func(t *testing.T) {
		out := runCLI(t, chat, 0, "-user", "c", "-behavior", "-top", "1")
		if !strings.Contains(out, "Уникальных пар: 2") || !strings.Contains(out, "1. Аня ↔ Вера") ||
			strings.Count(out, "↔") != 1 || !strings.Contains(out, "Всего взаимодействий: 2") {
			t.Error(out)
		}
	})
	t.Run("без побед", func(t *testing.T) {
		out := runCLI(t, chat, 0, "-user", "c", "-awards")
		if strings.TrimSpace(out) != "Участник: Вера\n\nВыиграно номинаций: 0" {
			t.Error(out)
		}
	})
	t.Run("общий рейтинг", func(t *testing.T) {
		out := runCLI(t, chat, 0, "-awards", "-top", "1")
		_, ranking, ok := strings.Cut(out, "Рейтинг по количеству наград")
		if !ok || strings.Count(ranking, " — ") != 1 || !strings.Contains(out, "Аня и Борис") {
			t.Error(out)
		}
	})
}

func TestIntegrationTiedAwards(t *testing.T) {
	out := runCLI(t, groupChat, 0, "-user", "user2", "-awards", "-to", "01.01.2026")
	if !strings.Contains(out, "Болтун\n   Миша") || strings.Contains(out, "   Влад —") ||
		!strings.Contains(out, "Влад и Миша") {
		t.Error(out)
	}
}

func TestIntegrationMissingTime(t *testing.T) {
	const chat = `{"messages":[{"type":"message","from_id":"a"}]}`
	out := runCLI(t, chat, 0, "-user", "a")
	for _, value := range []string{"Участник: a", "Нет данных о поведении", "Нет сообщений с корректной датой"} {
		if !strings.Contains(out, value) {
			t.Errorf("Не найдено %q", value)
		}
	}
}
