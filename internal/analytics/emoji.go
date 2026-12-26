package analytics

import "github.com/forPelevin/gomoji"

func addEmojis(text string, total, user *TextStats) {
	emojis := gomoji.CollectAll(text)

	if len(emojis) == 0 {
		return
	}

	if total.EmojiFrequency == nil {
		total.EmojiFrequency = make(map[string]int)
	}

	if user.EmojiFrequency == nil {
		user.EmojiFrequency = make(map[string]int)
	}

	total.EmojiMessages++
	user.EmojiMessages++

	total.EmojiCount += len(emojis)
	user.EmojiCount += len(emojis)

	for _, emoji := range emojis {
		total.EmojiFrequency[emoji.Character]++
		user.EmojiFrequency[emoji.Character]++
	}
}
