package analytics

import "testing"

func TestAddEmojis(t *testing.T) {
	var total, user TextStats

	addEmojis("Привет 😂😂🔥", &total, &user)

	if total.EmojiCount != 3 {
		t.Errorf("expected 3 emojis, got %d", total.EmojiCount)
	}

	if total.EmojiMessages != 1 {
		t.Error("incorrect emoji message count")
	}

	if total.EmojiFrequency["😂"] != 2 {
		t.Error("incorrect repeated emoji count")
	}

	if user.EmojiFrequency["🔥"] != 1 {
		t.Error("incorrect user emoji count")
	}

	if len(total.EmojiFrequency) != 2 {
		t.Error("incorrect unique emoji count")
	}
}

func TestNoEmojis(t *testing.T) {
	var total, user TextStats

	addEmojis("Обычное сообщение", &total, &user)

	if total.EmojiCount != 0 || total.EmojiMessages != 0 {
		t.Error("unexpected emojis")
	}
}

func TestComplexEmojis(t *testing.T) {
	tests := []string{
		"👍🏽",
		"🇷🇺",
		"👨‍💻",
		"👨‍👩‍👧‍👦",
	}

	for _, emoji := range tests {
		var total, user TextStats

		addEmojis(emoji, &total, &user)

		if total.EmojiCount != 1 {
			t.Errorf("%s: expected 1 emoji, got %d",
				emoji, total.EmojiCount)
		}

		if total.EmojiFrequency[emoji] != 1 {
			t.Errorf("incorrect parsing of %s", emoji)
		}
	}
}

func TestMultipleEmojiMessages(t *testing.T) {
	var total, user TextStats

	addEmojis("😂😂", &total, &user)
	addEmojis("🔥", &total, &user)
	addEmojis("Привет", &total, &user)

	if total.EmojiCount != 3 || total.EmojiMessages != 2 {
		t.Error("incorrect accumulated emoji statistics")
	}
}
