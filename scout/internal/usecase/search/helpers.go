package search

import (
	"net/url"
	"sort"
	"strings"
)

func NormalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "#")))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	sort.Strings(result)
	return result
}

func MatchesAny(tags, wanted []string) bool {
	for _, tag := range tags {
		for _, selected := range wanted {
			if strings.EqualFold(tag, selected) {
				return true
			}
		}
	}
	return false
}

func HTTPSURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != "" && parsed.User == nil && !strings.ContainsAny(raw, " \t\r\n")
}
