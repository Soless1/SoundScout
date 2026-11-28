package browser

import (
	"reflect"
	"testing"
)

func TestProfileLinks(t *testing.T) {
	t.Parallel()
	got := profileLinks([]string{
		"https://gate.sc/?url=https%3A%2F%2Ft.me%2FArtist_Name&token=fixture",
		"https://t.me/other_name", "javascript:alert(1)", "https://gate.sc/?url=javascript%3Aalert(1)",
		"https://gate.sc/?url=https%3A%2F%2Fuser%3Apass%40example.org",
	})
	want := []string{"https://t.me/Artist_Name", "https://t.me/other_name"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("links=%v, want %v", got, want)
	}
}
