package analytics

import (
	"slices"
	"testing"
)

func TestRemoveNestedPhrases(t *testing.T) {
	frequency := map[string]int{
		"я люблю":    10,
		"люблю go":   10,
		"я люблю go": 10,
		"не знаю":    154,
		"я не знаю":  48,
		"один раз":   1,
	}

	result := removeNestedPhrases(frequency)

	if len(result) != 3 {
		t.Errorf("expected 3 phrases, got %d", len(result))
	}

	if result["я люблю go"] != 10 {
		t.Error("long phrase was removed")
	}

	if result["не знаю"] != 154 {
		t.Error("independent phrase was removed")
	}

	if result["я не знаю"] != 48 {
		t.Error("missing phrase")
	}

	if len(frequency) != 6 {
		t.Error("original frequency was modified")
	}
}

func TestValidPhrase(t *testing.T) {
	tests := []struct {
		words []string
		want  bool
	}{
		{[]string{"я", "в"}, false},
		{[]string{"я", "не", "знаю"}, true},
		{[]string{"а", "что", "если"}, true},
		{[]string{"привет"}, false},
		{[]string{"версия", "123"}, false},
		{[]string{"https", "github"}, false},
		{[]string{"ну", "ладно"}, true},
		{[]string{"ничего", "не"}, false},
		{[]string{"отправлено", "в"}, false},
		{[]string{"не", "работает"}, true},
		{[]string{"ну", "короче"}, true},
		{[]string{"потому", "что"}, true},
		{nil, false},
	}

	for _, tt := range tests {
		got := validPhrase(tt.words)

		if got != tt.want {
			t.Errorf("validPhrase(%v) = %v, want %v",
				tt.words, got, tt.want)
		}
	}
}

func TestSplitSentences(t *testing.T) {
	text := "Привет! Как дела? Всё хорошо.\nНу ладно"

	sentences := splitSentences(text)

	if len(sentences) != 4 {
		t.Errorf("expected 4 sentences, got %d", len(sentences))
	}
}

// Проверяем весь путь от подсчёта фраз до рейтинга
func TestPhrasePipeline(t *testing.T) {
	user := TextStats{Words: 15}
	total := TextStats{Words: 30}

	// Пять одинаковых сообщений
	for range 5 {
		addPhrases(
			[]string{"кот", "любит", "сыр"},
			&total,
			&user,
		)
	}

	// Проверяем общий и личный словари
	for _, f := range []map[string]int{
		user.PhraseFrequency,
		total.PhraseFrequency,
	} {
		if f["кот любит"] != 5 ||
			f["любит сыр"] != 5 ||
			f["кот любит сыр"] != 5 {
			t.Fatalf("Неверные частоты фраз: %v", f)
		}
	}

	// Вложенные фразы с одинаковой частотой должны исчезнуть
	top := TopPhrases(user.PhraseFrequency, 20)

	want := []Frequency{
		{"кот любит сыр", 5},
	}

	if !slices.Equal(top, want) {
		t.Errorf("Получили %v, ожидалось %v", top, want)
	}

	// Проверяем фирменные фразы
	got := SignaturePhrases(user, total, 20)

	if len(got) != 1 ||
		got[0].Value != "кот любит сыр" ||
		got[0].Ratio != 2 {
		t.Errorf("Неверные фирменные фразы: %v", got)
	}
}
