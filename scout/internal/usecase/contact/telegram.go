package contact

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

var (
	telegramLink   = regexp.MustCompile(`(?i)(?:https?://)?(?:t\.me|telegram\.me)/[a-z0-9_+/-]+`)
	telegramHandle = regexp.MustCompile(`@[a-zA-Z0-9_]+`)
	username       = regexp.MustCompile(`^[a-zA-Z0-9_]{5,32}$`)
)

func ExtractTelegram(artist entity.Artist) []entity.Contact {
	contacts := make([]entity.Contact, 0)
	seen := make(map[string]struct{})
	add := func(raw string) {
		canonical := normalize(raw)
		if canonical == "" {
			return
		}
		if _, exists := seen[canonical]; exists {
			return
		}
		seen[canonical] = struct{}{}
		contacts = append(contacts, entity.Contact{
			URL:       canonical,
			SourceURL: artist.ProfileURL,
		})
	}
	sources := append([]string{artist.Description}, artist.WebLinks...)
	for _, source := range sources {
		for _, location := range telegramLink.FindAllStringIndex(source, -1) {
			raw := source[location[0]:location[1]]
			if location[0] > 0 && strings.ContainsAny(source[location[0]-1:location[0]], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/") {
				continue
			}
			add(raw)
		}
		for _, location := range telegramHandle.FindAllStringIndex(source, -1) {
			handle := source[location[0]+1 : location[1]]
			if username.MatchString(handle) && standaloneHandle(source, location[0], location[1]) {
				add("https://t.me/" + handle)
			}
		}
	}
	return contacts
}

func standaloneHandle(source string, start, end int) bool {
	if start > 0 {
		previous, _ := utf8.DecodeLastRuneInString(source[:start])
		if unicode.IsLetter(previous) || unicode.IsNumber(previous) || strings.ContainsRune("._%+-/@", previous) {
			return false
		}
	}
	if end < len(source) {
		next, size := utf8.DecodeRuneInString(source[end:])
		if unicode.IsLetter(next) || unicode.IsNumber(next) || strings.ContainsRune("_+-/@", next) {
			return false
		}
		if next == '.' && end+size < len(source) {
			afterDot, _ := utf8.DecodeRuneInString(source[end+size:])
			if unicode.IsLetter(afterDot) || unicode.IsNumber(afterDot) || afterDot == '_' {
				return false
			}
		}
	}
	return true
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
