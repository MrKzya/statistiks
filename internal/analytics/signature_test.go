package analytics

import "testing"

func TestCalculateSignature(t *testing.T) {
	user := map[string]int{
		"линукс": 90,
		"короче": 40,
		"привет": 20,
		"редкое": 2,
	}

	total := map[string]int{
		"линукс": 100,
		"короче": 50,
		"привет": 100,
		"редкое": 2,
	}

	result := calculateSignature(user, total, 500, 1000, 20)

	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}

	if result[0].Value != "линукс" {
		t.Errorf("unexpected first item: %v", result[0])
	}

	if result[0].Share != 90 {
		t.Errorf("expected 90, got %f", result[0].Share)
	}

	if result[0].Ratio != 1.8 {
		t.Errorf("expected 1.8, got %f", result[0].Ratio)
	}
}

func TestSignatureLimit(t *testing.T) {
	words := map[string]int{
		"первое": 10,
		"второе": 20,
		"третье": 30,
	}

	result := calculateSignature(words, words, 100, 500, 2)

	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}

	if result[0].Value != "третье" {
		t.Error("incorrect sorting")
	}
}

func TestSignatureEmpty(t *testing.T) {
	result := calculateSignature(nil, nil, 0, 0, 20)

	if len(result) != 0 {
		t.Error("expected empty result")
	}
}

func TestSignatureActiveUser(t *testing.T) {
	user := map[string]int{"привет": 90}
	total := map[string]int{"привет": 100}

	result := calculateSignature(user, total, 900, 1000, 20)

	if len(result) != 0 {
		t.Error("ordinary word considered signature")
	}
}

// Проверяем пограничные значения фирменных слов
func TestSignatureWordLimits(t *testing.T) {
	tests := []struct {
		count int
		total int
		words int
		want  bool
	}{
		{4, 4, 50, false},
		{5, 5, 50, true},
		{7, 10, 50, true},
		{6, 9, 50, false},
		{9, 10, 75, true},
		{9, 10, 76, false},
	}

	for _, test := range tests {
		user := TextStats{
			Words: test.words,
			WordFrequency: map[string]int{
				"кот": test.count,
				"и":   10,
			},
		}

		total := TextStats{
			Words: 100,
			WordFrequency: map[string]int{
				"кот": test.total,
				"и":   10,
			},
		}

		got := SignatureWords(user, total, 20)

		if test.want {
			if len(got) != 1 || got[0].Value != "кот" {
				t.Errorf("%+v → %v", test, got)
			}
		} else if len(got) != 0 {
			t.Errorf("%+v → %v", test, got)
		}
	}
}
