package analytics

import "testing"

func TestHasLaugh(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"АХАХАХАХ", true},
		{"хахаха", true},
		{"ахах", true},
		{"хехехе", true},
		{"хихихи", true},
		{"лол", true},
		{"XD", true},
		{"ну это кек", true},
		{"хорошо", false},
		{"сахар", false},
		{"Хабаровск", false},
		{"", false},
	}

	for _, tt := range tests {
		words := splitWords(normalizeText(tt.text))

		if got := hasLaugh(words); got != tt.want {
			t.Errorf("hasLaugh(%q) = %v, want %v",
				tt.text, got, tt.want)
		}
	}
}

func TestIsCaps(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"ПРИВЕТ", true},
		{"ТЫ СЕРЬЁЗНО???", true},
		{"HELLO", true},
		{"ПРИВЕт", true},
		{"Привет", false},
		{"ОК", false},
		{"123456", false},
		{"😂😂😂", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := isCaps(tt.text); got != tt.want {
			t.Errorf("isCaps(%q) = %v, want %v",
				tt.text, got, tt.want)
		}
	}
}

func TestAnalyzeStyle(t *testing.T) {
	text := "АХАХАХАХ???!!!...…"

	stats := analyzeStyle(text, splitWords(normalizeText(text)))

	if stats.LaughMessages != 1 {
		t.Error("expected laughter")
	}

	if stats.CapsMessages != 1 {
		t.Error("expected caps")
	}

	if stats.QuestionMarks != 3 {
		t.Error("incorrect question mark count")
	}

	if stats.ExclamationMarks != 3 {
		t.Error("incorrect exclamation mark count")
	}

	if stats.Ellipses != 2 {
		t.Error("incorrect ellipsis count")
	}
}

func TestStyleAdd(t *testing.T) {
	var stats StyleStats

	stats.add(StyleStats{
		LaughMessages: 1,
		QuestionMarks: 3,
	})

	stats.add(StyleStats{
		LaughMessages: 1,
		QuestionMarks: 2,
	})

	if stats.LaughMessages != 2 || stats.QuestionMarks != 5 {
		t.Error("incorrect accumulated statistics")
	}
}
