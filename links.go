package main

import (
	"net/url"
	"strings"
)

// Расширения файлов, которые Telegram может принять за домены
var fileExtensions = map[string]bool{
	"java":  true,
	"cpp":   true,
	"hpp":   true,
	"cs":    true,
	"kt":    true,
	"swift": true,
	"json":  true,
	"yaml":  true,
	"yml":   true,
	"toml":  true,
	"log":   true,
	"exe":   true,
	"dll":   true,
	"class": true,
}

// Получаем домен из ссылки
func linkDomain(link string) string {
	link = strings.TrimSpace(link)

	if link == "" {
		return ""
	}

	// Telegram распознаёт ссылки даже без протокола
	// Проверяем ссылки без явно указанного протокола
	if !strings.Contains(link, "://") {
		host, _, _ := strings.Cut(link, "/")
		host, _, _ = strings.Cut(host, ":")

		dot := strings.LastIndex(host, ".")
		if dot == -1 {
			return ""
		}

		extension := strings.ToLower(host[dot+1:])

		if fileExtensions[extension] {
			return ""
		}

		link = "https://" + link
	}

	parsed, err := url.Parse(link)
	if err != nil {
		return ""
	}

	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return ""
	}

	domain := strings.ToLower(parsed.Hostname())
	domain = strings.TrimPrefix(domain, "www.")

	// Объединяем разные адреса YouTube
	if domain == "youtu.be" {
		return "youtube.com"
	}

	return domain
}

// Добавляем ссылку в статистику
func (s *LinkStats) add(link, domain string) {
	if s.URLs == nil {
		s.URLs = make(map[string]int)
		s.Domains = make(map[string]int)
	}

	s.Count++
	s.URLs[link]++
	s.Domains[domain]++
}

// Собираем ссылки из сообщения
func addLinks(entities []TextEntity, total, user *LinkStats) {
	found := false

	for _, entity := range entities {
		var link string

		switch entity.Type {
		case "link":
			link = entity.Text
		case "text_link":
			link = entity.Href
		default:
			continue
		}

		link = strings.TrimSpace(link)

		domain := linkDomain(link)
		if domain == "" {
			continue
		}

		total.add(link, domain)
		user.add(link, domain)

		found = true
	}

	// В одном сообщении может быть несколько ссылок
	if found {
		total.Messages++
		user.Messages++
	}
}
