package analytics

import (
	"strings"
	"unicode"
)

var stopWords = map[string]bool{
	"а": true, "и": true, "но": true,
	"или": true, "да": true, "нет": true,
	"не": true, "ни": true, "же": true,
	"бы": true, "ли": true, "ну": true,
	"в": true, "во": true, "на": true,
	"с": true, "со": true, "к": true,
	"у": true, "о": true, "об": true,
	"от": true, "до": true, "из": true,
	"за": true, "для": true, "по": true,
	"под": true, "про": true, "без": true,
	"я": true, "ты": true, "он": true,
	"она": true, "оно": true, "мы": true,
	"вы": true, "они": true, "мне": true,
	"меня": true, "мной": true, "тебя": true,
	"тебе": true, "его": true, "ее": true,
	"её": true, "их": true, "нас": true,
	"вам": true, "нам": true, "ему": true,
	"это": true, "этот": true, "эта": true,
	"эти": true, "того": true, "то": true,
	"что": true, "чтобы": true, "как": true,
	"когда": true, "где": true, "кто": true,
	"если": true, "так": true, "там": true,
	"тут": true, "вот": true, "уже": true,
	"еще": true, "ещё": true, "тоже": true,
	"все": true, "всё": true, "только": true,
	"был": true, "была": true, "были": true,
	"было": true, "есть": true, "будет": true,
	"http": true, "https": true, "www": true,
	"com": true, "ru": true, "org": true,
}

func FilterWords(frequency map[string]int) map[string]int {
	result := make(map[string]int)

	for word, count := range frequency {
		// Пропускаем стоп-слова
		if stopWords[word] {
			continue
		}

		// Пропускаем слова без букв
		if strings.IndexFunc(word, unicode.IsLetter) == -1 {
			continue
		}

		result[word] = count
	}

	return result
}
