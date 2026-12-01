package contact

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func TestExtractTelegram(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, description string
		links, want       []string
	}{
		{"canonical and duplicate", "Для сотрудничества: https://t.me/Artist_Name, telegram.me/ARTIST_NAME", nil, []string{"https://t.me/artist_name"}},
		{"link without context", "Люблю музыку: t.me/friends", nil, []string{"https://t.me/friends"}},
		{"email is not telegram", "Business: music@labelmusic.com", nil, []string{}},
		{"similar host is not telegram", "Business: https://evil.t.me/artist_name", nil, []string{}},
		{"handle without context", "Business: @artist_name", nil, []string{"https://t.me/artist_name"}},
		{"handle with telegram label", "Telegram: @Artist_Name", nil, []string{"https://t.me/artist_name"}},
		{"handle only", "@qwekiller", nil, []string{"https://t.me/qwekiller"}},
		{"handle punctuation", "Пиши: (@Artist_Name), @other_name.", nil, []string{"https://t.me/artist_name", "https://t.me/other_name"}},
		{"handle and link deduplicated", "@ARTIST_NAME https://t.me/artist_name @artist_name", []string{"telegram.me/ARTIST_NAME"}, []string{"https://t.me/artist_name"}},
		{"handle in web links", "", []string{"@Artist_Name"}, []string{"https://t.me/artist_name"}},
		{"email domains excluded", "music@labelmusic.com name+beats@label_name.org @labelmusic.com", nil, []string{}},
		{"unicode email excluded", "музыка@label_name.com контакт@artist_name", nil, []string{}},
		{"short handle excluded", "@abcd", nil, []string{}},
		{"long handle not truncated", "@" + strings.Repeat("a", 33), nil, []string{}},
		{"maximum length handle", "@" + strings.Repeat("a", 32), nil, []string{"https://t.me/" + strings.Repeat("a", 32)}},
		{"invalid handle not truncated", "@artist-name @artist_nameя @никтг", nil, []string{}},
		{"handle inside URL excluded", "https://instagram.com/@artist_name", nil, []string{}},
		{"double at excluded", "@@artist_name", nil, []string{}},
		{"web profile without description", "", []string{"https://t.me/Artist_Name"}, []string{"https://t.me/artist_name"}},
		{"invite case preserved", "Contact t.me/+AbCd_123", nil, []string{"https://t.me/+AbCd_123"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			artist := entity.Artist{
				Description: test.description,
				WebLinks:    test.links,
				ProfileURL:  "https://soundcloud.com/test",
			}
			contacts := ExtractTelegram(artist)
			got := make([]string, 0, len(contacts))
			for _, item := range contacts {
				got = append(got, item.URL)
				if item.SourceURL != artist.ProfileURL {
					t.Fatal("source URL lost")
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}
