package analytics

import (
	"regexp"
	"strings"
	"unicode"
)

// Распространённые варианты смеха
var laughPattern = regexp.MustCompile(
	`^(?:а?х[ао]){2,}х?$|^(?:ах){2,}а?$|^(?:хе){2,}$|^(?:хи){2,}$|^(?:ha){2,}h?$`,
)

// Проверяем, содержит ли сообщение смех
func hasLaugh(words []string) bool {
	for _, word := range words {
		switch word {
		case "лол", "кек", "хд", "xd", "lol", "lmao", "rofl":
			return true
		}

		if laughPattern.MatchString(word) {
			return true
		}
	}

	return false
}

// Минимальное количество букв для определения капса
const minCapsLetters = 5

// Сообщение считается капсом, если не менее 80%
// букв с регистром написаны заглавными
func isCaps(text string) bool {
	letters := 0
	upper := 0

	for _, r := range text {
		if unicode.IsUpper(r) {
			upper++
			letters++
		} else if unicode.IsLower(r) {
			letters++
		}
	}

	if letters < minCapsLetters {
		return false
	}

	return upper*100 >= letters*80
}

// Анализируем стиль одного сообщения
func analyzeStyle(text string, words []string) StyleStats {
	var stats StyleStats

	if hasLaugh(words) {
		stats.LaughMessages++
	}

	if isCaps(text) {
		stats.CapsMessages++
	}

	// Считаем количество знаков
	stats.QuestionMarks = strings.Count(text, "?")
	stats.ExclamationMarks = strings.Count(text, "!")

	// Учитываем оба варианта многоточия
	stats.Ellipses = strings.Count(text, "...") +
		strings.Count(text, "…")

	// Несколько знаков в одном сообщении
	// считаются одним сообщением с вопросом
	if stats.QuestionMarks > 0 {
		stats.QuestionMessages++
	}

	if stats.ExclamationMarks > 0 {
		stats.ExclamationMessages++
	}

	return stats
}

// Добавляем показатели сообщения к общей статистике
func (s *StyleStats) add(other StyleStats) {
	s.LaughMessages += other.LaughMessages
	s.CapsMessages += other.CapsMessages
	s.QuestionMessages += other.QuestionMessages
	s.ExclamationMessages += other.ExclamationMessages

	s.QuestionMarks += other.QuestionMarks
	s.ExclamationMarks += other.ExclamationMarks
	s.Ellipses += other.Ellipses
}
