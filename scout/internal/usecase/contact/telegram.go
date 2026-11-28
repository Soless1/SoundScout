package contact

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

var (
	telegramLink = regexp.MustCompile(`(?i)(?:https?://)?(?:t\.me|telegram\.me)/[a-z0-9_+/-]+`)
	username     = regexp.MustCompile(`^[a-zA-Z0-9_]{5,32}$`)
)

func ExtractTelegram(artist entity.Artist) []entity.Contact {
	contacts := make([]entity.Contact, 0)
	seen := make(map[string]struct{})
	sources := append([]string{artist.Description}, artist.WebLinks...)
	for _, source := range sources {
		for _, location := range telegramLink.FindAllStringIndex(source, -1) {
			raw := source[location[0]:location[1]]
			if location[0] > 0 && strings.ContainsAny(source[location[0]-1:location[0]], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/") {
				continue
			}
			canonical := normalize(raw)
			if canonical == "" {
				continue
			}
			if _, exists := seen[canonical]; exists {
				continue
			}
			seen[canonical] = struct{}{}
			contacts = append(contacts, entity.Contact{
				URL:       canonical,
				SourceURL: artist.ProfileURL,
			})
		}
	}
	return contacts
}

func normalize(raw string) string {
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	path := strings.Trim(u.Path, "/")
	if username.MatchString(path) {
		return "https://t.me/" + strings.ToLower(path)
	}
	if strings.HasPrefix(path, "+") && len(path) > 1 {
		return "https://t.me/" + path
	}
	return ""
}
