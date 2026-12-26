package analytics

import (
	"net/url"
	"strings"

	"github.com/MrKzya/statistiks/internal/model"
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

	// Проверяем протокол только в начале адреса
	lower := strings.ToLower(link)

	explicit := strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "http://")

	if !explicit {
		link = "https://" + link
	}

	parsed, err := url.Parse(link)
	if err != nil || parsed.User != nil {
		return ""
	}

	domain := strings.ToLower(parsed.Hostname())

	// Отсеиваем возможные имена файлов
	if !explicit {
		dot := strings.LastIndex(domain, ".")

		if dot <= 0 || fileExtensions[domain[dot+1:]] {
			return ""
		}
	}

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
func addLinks(entities []model.TextEntity, total, user *LinkStats) {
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
