package analytics

import (
	"strings"
	"unicode"
)

const (
	minPhraseLength = 2
	maxPhraseLength = 5
	minPhraseCount  = 2
)

var invalidPhraseEnd = map[string]bool{
	"в": true, "во": true,
	"на": true, "с": true,
	"со": true, "к": true,
	"для": true, "из": true,
	"от": true, "до": true,
	"за": true, "по": true,
	"под": true, "над": true,
	"про": true, "без": true,
	"через": true, "между": true,
	"не": true, "ни": true,
	"и": true, "а": true,
	"но": true, "или": true,
}

func validPhrase(words []string) bool {
	if len(words) < minPhraseLength || len(words) > maxPhraseLength {
		return false
	}

	lastWord := words[len(words)-1]
	if invalidPhraseEnd[lastWord] {
		return false
	}

	// Исключаем сочетания вроде "я в", "а я", "и не"
	if len(words) == 2 && stopWords[words[0]] && stopWords[words[1]] {
		return false
	}

	for _, word := range words {
		// Исключаем числа
		if strings.IndexFunc(word, unicode.IsLetter) == -1 {
			return false
		}

		// Исключаем распространённые фрагменты ссылок
		switch word {
		case "http", "https", "www", "com", "ru", "org":
			return false
		}
	}

	return true
}

func addPhrases(words []string, total, user *TextStats) {
	if len(words) < minPhraseLength {
		return
	}

	if total.PhraseFrequency == nil {
		total.PhraseFrequency = make(map[string]int)
	}

	if user.PhraseFrequency == nil {
		user.PhraseFrequency = make(map[string]int)
	}

	for i := range words {
		for size := minPhraseLength; size <= maxPhraseLength; size++ {
			if i+size > len(words) {
				break
			}

			part := words[i : i+size]

			if !validPhrase(part) {
				continue
			}

			phrase := strings.Join(part, " ")

			total.PhraseFrequency[phrase]++
			user.PhraseFrequency[phrase]++
		}
	}
}

func TopPhrases(frequency map[string]int, limit int) []Frequency {
	filtered := removeNestedPhrases(frequency)

	return TopFrequency(filtered, limit)
}

func removeNestedPhrases(frequency map[string]int) map[string]int {
	nested := make(map[string]bool)

	for phrase, count := range frequency {
		if count < minPhraseCount {
			continue
		}

		words := strings.Fields(phrase)

		if len(words) <= minPhraseLength {
			continue
		}

		// Проверяем все более короткие фрагменты
		for size := minPhraseLength; size < len(words); size++ {
			for i := 0; i+size <= len(words); i++ {
				part := strings.Join(words[i:i+size], " ")

				if frequency[part] == count {
					nested[part] = true
				}
			}
		}
	}

	result := make(map[string]int)

	for phrase, count := range frequency {
		if count >= minPhraseCount && !nested[phrase] {
			result[phrase] = count
		}
	}

	return result
}

func splitSentences(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case '.', '!', '?', '…', '\n', '\r', ';':
			return true
		}

		return false
	})
}
