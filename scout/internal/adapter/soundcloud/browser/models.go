package browser

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

const httpsScheme = "https"

type trackData struct {
	URN   string          `json:"urn"`
	ID    json.RawMessage `json:"id"`
	Title string          `json:"title"`
	URL   string          `json:"permalink_url"`
	Tags  string          `json:"tag_list"`
	User  userData        `json:"user"`
}

type userData struct {
	URN            string          `json:"urn"`
	ID             json.RawMessage `json:"id"`
	Username       string          `json:"username"`
	URL            string          `json:"permalink_url"`
	Description    string          `json:"description"`
	Website        string          `json:"website"`
	FollowersCount *int64          `json:"followers_count"`
}

func sourceID(urn string, id json.RawMessage) string {
	if urn != "" {
		return urn
	}
	if len(id) == 0 || string(id) == "null" {
		return ""
	}
	return strings.Trim(string(id), "\"")
}

func (u userData) artist() entity.Artist {
	links := []string{}
	if u.Website != "" {
		links = append(links, u.Website)
	}
	return entity.Artist{
		SoundCloudID:   sourceID(u.URN, u.ID),
		Alias:          u.Username,
		ProfileURL:     u.URL,
		Description:    u.Description,
		WebLinks:       links,
		FollowersCount: u.FollowersCount,
	}
}

func parseTags(raw string) []string {
	tags := []string{}
	var current strings.Builder
	quoted := false
	for _, char := range raw {
		switch {
		case char == '"':
			quoted = !quoted
		case unicode.IsSpace(char) && !quoted:
			if current.Len() > 0 {
				tags = append(tags, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(char)
		}
	}
	if current.Len() > 0 {
		tags = append(tags, current.String())
	}
	return tags
}

// SoundCloud wraps external profile links in gate.sc redirect URLs.
// Decode the destination locally; the crawler does not visit external sites.
func profileLinks(links []string) []string {
	result := make([]string, 0, len(links))
	for _, link := range links {
		parsed, err := url.Parse(link)
		if err != nil {
			continue
		}
		if parsed.Host == "gate.sc" && parsed.Scheme == httpsScheme {
			link = parsed.Query().Get("url")
			parsed, err = url.Parse(link)
		}
		if err == nil && (parsed.Scheme == httpsScheme || parsed.Scheme == "http") && parsed.Host != "" && parsed.User == nil {
			result = append(result, link)
		}
	}
	return result
}
