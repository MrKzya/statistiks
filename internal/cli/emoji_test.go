package cli

import (
	"strings"
	"testing"
)

const emojiChat = `{"messages":[
	{"type":"message","from":"Ира","from_id":"a",
	 "text":"❤ ❤️ ☀ ☺ ✈ ❄ ⚠ ☕ ✔ ❤️‍🔥 ❤️‍🩹 👍🏽 🇯🇵 👩🏿‍💻",
	 "reactions":[
		{"emoji":"\u2764","count":3,"recent":[{"from_id":"b"}]},
		{"emoji":"\u2764\ufe0f","count":2},
		{"emoji":"☕","count":1},
		{"emoji":"❤️‍🔥","count":1},
		{"emoji":"❤️‍🩹","count":1},
		{"emoji":"👍🏽","count":1},
		{"emoji":"🇯🇵","count":1},
		{"emoji":"👩🏿‍💻","count":1}]},
	{"type":"message","from":"Олег","from_id":"b"}
]}`

func TestEmojiReports(t *testing.T) {
	for _, format := range []string{"text", "md"} {
		t.Run(format, func(t *testing.T) {
			run := func(flags ...string) string {
				args := append([]string{"-format", format, "-top", "20"}, flags...)
				return runCLI(t, emojiChat, 0, args...)
			}
			sep := " — "
			if format == "md" {
				sep = " | "
			}
			emoji := run("-emoji", "-no-emoji")
			containsNone(t, emoji, "📊", "😄", "\uFE0F\uFE0F")
			for _, r := range "❤☀☺✈❄⚠☕✔" {
				containsAll(t, emoji, string(r)+"\uFE0F"+sep+"1")
				containsNone(t, emoji, string(r)+sep)
			}
			reactions := run("-reactions", "-no-emoji", "-anonymous")
			containsAll(t, reactions, "Голубика_1", "Яблоко_2", "❤️"+sep+"3", "❤️"+sep+"2", "☕️"+sep+"1")
			containsNone(t, reactions, "Ира", "Олег", "❤"+sep, "\uFE0F\uFE0F")
			for _, symbol := range []string{"❤️‍🔥", "❤️‍🩹", "👍🏽", "🇯🇵", "👩🏿‍💻"} {
				containsAll(t, emoji, symbol+sep+"1")
				containsAll(t, reactions, symbol+sep+"1")
			}
			sent := run("-user", "Олег", "-reactions")
			containsAll(t, sent, "Любимые реакции", "❤️"+sep+"1")
			containsNone(t, sent, "❤"+sep)
			full := run()
			containsAll(t, full, "❤️"+sep+"3", "❤️"+sep+"2")
			containsNone(t, full, "❤"+sep, "\uFE0F\uFE0F")
			if format == "md" {
				checkMarkdown(t, full)
			}
			private := run("-emoji", "-reactions", "-private", "-no-emoji")
			containsAll(t, private, "Всего эмодзи", "Получено реакций", "Голубика_1")
			containsNone(t, private, "❤", "☕", "👍", "Ира", "Олег")
			if strings.Count(emoji, "❤️"+sep+"1") != 2 {
				t.Error("Объединились разные варианты сердца")
			}
		})
	}
}
