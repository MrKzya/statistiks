package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestCleanText(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		entities []model.TextEntity
		want     string
	}{
		{
			name: "Обычный текст",
			text: "Привет мир",
			want: "Привет мир",
		},
		{
			name: "Ссылка",
			entities: []model.TextEntity{
				{Type: "plain", Text: "Смотри "},
				{Type: "link", Text: "https://github.com"},
			},
			want: "Смотри \n",
		},
		{
			name: "Скрытая ссылка",
			entities: []model.TextEntity{
				{Type: "text_link", Text: "Тут", Href: "https://github.com"},
			},
			want: "Тут",
		},
		{
			name: "Код",
			entities: []model.TextEntity{
				{Type: "code", Text: "fmt.Println()"},
				{Type: "pre", Text: "package main"},
			},
			want: "\n\n",
		},
		{
			name: "Java Stack Trace",
			text: "Ошибка\nat java.lang.Thread.run(Thread.java:840)",
			want: "Ошибка\n",
		},
		{
			name: "Стек вызовов со ссылкой",
			entities: []model.TextEntity{
				{Type: "plain", Text: "Привет\n at org.test.run("},
				{Type: "link", Text: "Main.java"},
				{Type: "plain", Text: ":42)\n"},
				{Type: "text_link", Text: "тут"},
			},
			want: "Привет\n\nтут",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := cleanText(test.text, test.entities)

			if got != test.want {
				t.Errorf("Получили %q, ожидалось %q", got, test.want)
			}
		})
	}
}
