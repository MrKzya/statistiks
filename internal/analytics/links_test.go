package analytics

import (
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
)

func TestLinkDomain(t *testing.T) {
	tests := []struct {
		link string
		want string
	}{
		{"https://github.com/user/repo", "github.com"},
		{"https://www.google.com", "google.com"},
		{"https://youtu.be/123", "youtube.com"},
		{"typst.app", "typst.app"},
		{"https://EXAMPLE.COM:8080/test", "example.com"},
		{"ftp://example.com", ""},
		{"https://", ""},
		{"", ""},
		{"ApplicationFilterChain.java", ""},
		{"FilterChainProxy.java:123", ""},
		{"config.json", ""},
		{"debug.log", ""},
		{"docs.rs", "docs.rs"},
		{"github.com/user/Main.java", "github.com"},
		{"https://example.com/Main.java", "example.com"},
		{"кубыпобеда.рф", "кубыпобеда.рф"},
		{"example.org/?next=https://github.com", "example.org"},
		{"Main.java?x=1", ""},
		{"https://example.org/file.java?x=1", "example.org"},
		{"https://user:pass@example.org", ""},
		{"HTTPS://GITHUB.COM/test", "github.com"},
	}

	for _, test := range tests {
		got := linkDomain(test.link)

		if got != test.want {
			t.Errorf(
				"linkDomain(%q) = %q, want %q",
				test.link, got, test.want,
			)
		}
	}
}

func TestAddLinks(t *testing.T) {
	entities := []model.TextEntity{
		{Type: "link", Text: "https://github.com"},
		{Type: "link", Text: "https://github.com"},
		{Type: "text_link", Text: "Видео", Href: "https://youtu.be/123"},
		{Type: "plain", Text: "Привет"},
	}

	var total, user LinkStats

	addLinks(entities, &total, &user)

	for _, stats := range []LinkStats{total, user} {
		if stats.Count != 3 {
			t.Errorf("Ссылок: %d, ожидалось 3", stats.Count)
		}

		if stats.Messages != 1 {
			t.Errorf("Сообщений: %d, ожидалось 1", stats.Messages)
		}

		if len(stats.URLs) != 2 {
			t.Error("Ожидалось 2 уникальные ссылки")
		}

		if stats.Domains["github.com"] != 2 {
			t.Error("Ожидалось 2 ссылки на GitHub")
		}

		if stats.Domains["youtube.com"] != 1 {
			t.Error("Ожидалась 1 ссылка на YouTube")
		}
	}
}
