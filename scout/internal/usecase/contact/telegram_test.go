package contact

import (
	"reflect"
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
		{"handle needs telegram context", "Business: @artist_name", nil, []string{}},
		{"handle is not a link", "Telegram: @Artist_Name", nil, []string{}},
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
