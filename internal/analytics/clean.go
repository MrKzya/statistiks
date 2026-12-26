package analytics

import (
	"regexp"
	"strings"

	"github.com/MrKzya/statistiks/internal/model"
)

// Строки стека вызовов Java
var javaStackLine = regexp.MustCompile(
	`(?m)^[ \t]*at[ \t]+[\w.$/<>]+\([^()\n]*\)[ \t\r]*$`,
)

// Подготавливаем текст для лексического анализа
func cleanText(text string, entities []model.TextEntity) string {
	if len(entities) > 0 {
		var builder strings.Builder

		for _, entity := range entities {
			switch entity.Type {
			case "code", "pre", "link":
				// Временно отмечаем удалённые фрагменты
				builder.WriteByte(0)

			default:
				builder.WriteString(entity.Text)
			}
		}

		text = builder.String()
	}

	// Удаляем строки стека вызовов
	if strings.Contains(text, "at") {
		text = javaStackLine.ReplaceAllString(text, "")
	}

	// Разделяем фразы по границам удалённых фрагментов
	return strings.ReplaceAll(text, "\x00", "\n")
}
