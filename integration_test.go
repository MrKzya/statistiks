package main

import (
	"os"
	"strings"
	"testing"
)

// Запускаем программу с тестовой перепиской
func runTestChat(t *testing.T, data string) string {
	t.Helper()

	// Создаём временную директорию
	dir := t.TempDir()
	t.Chdir(dir)

	err := os.Mkdir("data", 0755)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile("data/result.json", []byte(data), 0600)
	if err != nil {
		t.Fatal(err)
	}

	// Перенаправляем вывод программы в файл
	output, err := os.Create("output.txt")
	if err != nil {
		t.Fatal(err)
	}

	original := os.Stdout
	os.Stdout = output

	defer func() {
		os.Stdout = original
		output.Close()
	}()

	main()

	result, err := os.ReadFile("output.txt")
	if err != nil {
		t.Fatal(err)
	}

	return string(result)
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

func TestIntegrationGroupChat(t *testing.T) {
	output := runTestChat(t, `{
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
    }`)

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
	output := runTestChat(t, `{"messages": [`)

	if !strings.Contains(output, "Ошибка загрузки переписки") {
		t.Error("Ожидалась ошибка загрузки переписки")
	}

	if strings.Contains(output, "Статистика переписки") {
		t.Error("Статистика рассчитана для повреждённого JSON")
	}
}
