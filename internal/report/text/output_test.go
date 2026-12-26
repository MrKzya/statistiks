package text

import (
	"strings"
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/parser"
	"github.com/MrKzya/statistiks/internal/report"
)

func TestWrite(t *testing.T) {
	chat, err := parser.Load("../testdata/chat.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		chat    model.Chat
		options report.Options
		want    []string
		omit    string
	}{
		{"полный", chat, report.Options{Top: 10}, []string{
			"Название: План поездки", "Сообщений: 7", "Фирменные фразы",
			"Самый быстрый ответ: 00:00:10", "Всего взаимодействий: 4",
			"Всего номинаций: 18", "Олег — 8 наград",
		}, "Выиграно номинаций"},
		{"личный", chat, report.Options{Top: 1, User: "b"}, []string{
			"Участник: Олег", "Активность: 14.29%", "Выиграно номинаций: 8",
		}, "Участник: Ира"},
		{"активность", chat, report.Options{User: "b", Activity: true, Top: 10}, []string{
			"Сообщений с корректной датой: 1", "Активность участника",
		}, "Общий стрик"},
		{"поведение", chat, report.Options{User: "a", Behavior: true, Top: 1}, []string{
			"Начато диалогов: 2 (100.00%)", "Топ-1 пар участников",
		}, "2. Ира ↔"},
		{"без даты", chat, report.Options{User: "d", Top: 10}, []string{"Нет данных о поведении", "Нет сообщений с корректной датой"}, "Общий стрик"},
		{"пустой", model.Chat{}, report.Options{Top: 10}, []string{"Количество отправителей: 0", "Нет данных"}, "Номинации"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := report.Prepare(tc.chat, tc.options)
			if err != nil {
				t.Fatal(err)
			}
			var out strings.Builder
			Write(&out, data)
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("Не найдено %q", want)
				}
			}
			if strings.Contains(out.String(), tc.omit) {
				t.Errorf("Лишний вывод %q", tc.omit)
			}
		})
	}
}
