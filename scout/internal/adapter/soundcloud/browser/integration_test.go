//go:build integration

package browser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/contact"
)

func testBrowser(t *testing.T) *client {
	t.Helper()
	binary := os.Getenv("TEST_CHROMIUM_PATH")
	if binary == "" {
		t.Skip("set TEST_CHROMIUM_PATH to run Chromium integration tests")
	}
	source, err := NewClient(context.Background(), Options{
		ExecPath: binary,
		Timeout:  20 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(source.Close)
	return source
}

func TestBrowserPages(t *testing.T) {
	source := testBrowser(t)
	var address string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/favicon.ico":
			w.WriteHeader(http.StatusNoContent)
		case "/search/sounds":
			if r.URL.Query().Get("q") == "empty" {
				_, _ = fmt.Fprint(w, `<div class="search__empty">No results</div>`)
				return
			}
			if r.URL.Query().Get("q") != "drum and bass" {
				t.Error("tag was not URL-encoded correctly")
			}
			_, _ = fmt.Fprintf(w, `<script>setTimeout(()=>{document.body.innerHTML='<a class="soundTitle__title" href="%s/artist/track">Track</a><a class="soundTitle__title" href="%s/artist/track">Duplicate</a>'},100)</script>`, address, address)
		case "/artist/track":
			_, _ = fmt.Fprintf(w, `<script>setTimeout(()=>{window.__sc_hydration=[{hydratable:'sound',data:{id:42,title:'Fixture',permalink_url:'%s/artist/track',tag_list:'electronic "drum and bass"',user:{urn:'soundcloud:users:7',username:'Artist',followers_count:1234,permalink_url:'%s/artist'}}}]},100)</script>`, address, address)
		case "/artist":
			_, _ = fmt.Fprintf(w, `<div class="userSidebar"><div class="web-profiles"><a href="https://gate.sc/?url=https%%3A%%2F%%2Ft.me%%2FArtist_Name&amp;token=fixture">Telegram</a></div></div><script>window.__sc_hydration=[{hydratable:'user',data:{urn:'soundcloud:users:7',username:'Artist',followers_count:1234,permalink_url:'%s/artist',description:'Just a link'}}]</script>`, address)
		case "/forbidden":
			w.WriteHeader(http.StatusForbidden)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/waiting":
			_, _ = fmt.Fprint(w, `<div>Loading</div>`)
		default:
			t.Errorf("unexpected navigation %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	address = server.URL
	source.baseURL = address
	var observations []port.RequestObservation
	ctx := port.WithObserver(context.Background(), func(o port.RequestObservation) {
		observations = append(observations, o)
	})
	page, err := source.Search(ctx, "drum and bass", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Tracks) != 1 || page.Tracks[0].SoundCloudID != "42" || strings.Join(page.Tracks[0].Tags, "|") != "electronic|drum and bass" {
		t.Fatalf("incorrect tracks: %+v", page)
	}
	artist, err := source.Profile(ctx, page.Tracks[0].Artist)
	if err != nil {
		t.Fatal(err)
	}
	if artist.FollowersCount == nil || *artist.FollowersCount != 1234 {
		t.Fatalf("followers not read: %+v", artist)
	}
	contacts := contact.ExtractTelegram(artist)
	if len(contacts) != 1 || contacts[0].URL != "https://t.me/artist_name" {
		t.Fatalf("incorrect contacts: %+v", contacts)
	}
	if len(observations) != 3 {
		t.Fatalf("missing observations: %+v", observations)
	}
	empty, err := source.Search(ctx, "empty", "")
	if err != nil || len(empty.Tracks) != 0 || empty.Tracks == nil {
		t.Fatalf("empty search: %+v %v", empty, err)
	}
	if _, err = source.Search(ctx, "x", "unimplemented"); err == nil {
		t.Fatal("cursor silently ignored")
	}
	foreign := page.Tracks[0].Artist
	foreign.ProfileURL = "https://evil.invalid/artist"
	if _, err = source.Profile(ctx, foreign); err == nil {
		t.Fatal("foreign profile accepted")
	}
	foreign = page.Tracks[0].Artist
	foreign.SoundCloudID = "different"
	if _, err = source.Profile(ctx, foreign); err == nil {
		t.Fatal("mismatched profile accepted")
	}
	for _, test := range []struct {
		path   string
		access bool
	}{{"/forbidden", true}, {"/missing", false}} {
		var result any
		err = source.read(ctx, address+test.path, test.path, "true", "null", &result)
		if err == nil || errors.Is(err, entity.ErrSourceAccess) != test.access {
			t.Fatalf("incorrect HTTP error: %v", err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = source.Search(cancelled, "x", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request: %v", err)
	}
	deadline, cancelDeadline := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancelDeadline()
	var result any
	if err = source.read(deadline, address+"/waiting", "waiting", "false", "null", &result); err == nil {
		t.Fatal("pending page ignored context cancellation")
	}
}

func TestSoundCloudPublicPages(t *testing.T) {
	if os.Getenv("TEST_SOUNDCLOUD_BROWSER") != "1" {
		t.Skip("set TEST_SOUNDCLOUD_BROWSER=1 to access public SoundCloud pages")
	}
	source := testBrowser(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	track, err := source.track(ctx, "https://soundcloud.com/lejtenant-memov/madk1d-piter-parker")
	if err != nil {
		t.Fatalf("track: %v", err)
	}
	if track.Title == "" || len(track.Tags) == 0 || track.Artist.SoundCloudID == "" {
		t.Fatalf("incomplete track: %+v", track)
	}
	artist, err := source.Profile(ctx, track.Artist)
	if err != nil {
		t.Fatalf("profile: %v", err)
	}
	page, err := source.Search(ctx, "hyperpop", "")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(page.Tracks) == 0 {
		t.Fatal("no public search results")
	}
	t.Logf("track=%s; artist=%s; tags=%d; search tracks=%d; profile links=%d", track.SoundCloudID, artist.SoundCloudID, len(track.Tags), len(page.Tracks), len(artist.WebLinks))
	telegramTrack, err := source.track(ctx, "https://soundcloud.com/madk1d9/moriarti")
	if err != nil {
		t.Fatalf("Telegram profile track: %v", err)
	}
	telegramArtist, err := source.Profile(ctx, telegramTrack.Artist)
	if err != nil {
		t.Fatalf("Telegram profile: %v", err)
	}
	contacts := contact.ExtractTelegram(telegramArtist)
	if len(contacts) == 0 {
		t.Fatal("public Telegram link was not extracted")
	}
	t.Logf("Telegram contacts=%d; decoded profile links=%d", len(contacts), len(telegramArtist.WebLinks))
}
