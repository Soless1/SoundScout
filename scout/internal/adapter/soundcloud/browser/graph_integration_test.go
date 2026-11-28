//go:build integration

package browser

import (
	"context"
	"os"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func TestPublicGraphCollections(t *testing.T) {
	if os.Getenv("TEST_SOUNDCLOUD_BROWSER") != "1" {
		t.Skip("set TEST_SOUNDCLOUD_BROWSER=1")
	}
	source := testBrowser(t)
	ctx := context.Background()
	seeds, err := source.SearchArtists(ctx, "hyperpop whimsy artsy", "")
	if err != nil {
		t.Fatalf("search artists: %v", err)
	}
	if len(seeds.Artists) == 0 {
		t.Fatal("no search artists")
	}
	tracks, err := source.ArtistTracks(ctx, entity.Artist{ProfileURL: "https://soundcloud.com/madk1d9"}, "")
	if err != nil {
		t.Fatalf("artist tracks: %v", err)
	}
	if len(tracks.Tracks) == 0 {
		t.Fatal("no artist tracks")
	}
	source.CloseCursor(tracks.Next)
	comments, err := source.Commenters(ctx, entity.Track{URL: "https://soundcloud.com/madk1d9/moriarti"}, "")
	if err != nil {
		t.Fatalf("commenters: %v", err)
	}
	if len(comments.Artists) == 0 {
		t.Fatal("no commenters")
	}
	if comments.Next != "" {
		second, loadErr := source.Commenters(ctx, entity.Track{URL: "https://soundcloud.com/madk1d9/moriarti"}, comments.Next)
		if loadErr != nil || len(second.Artists) == 0 {
			t.Fatalf("next comments: %v", loadErr)
		}
		source.CloseCursor(second.Next)
	}
	followers, err := source.Followers(ctx, entity.Artist{ProfileURL: "https://soundcloud.com/ninja-mouse-771409688"}, "")
	if err != nil {
		t.Fatalf("followers: %v", err)
	}
	if len(followers.Artists) == 0 {
		t.Fatal("no followers")
	}
	profile, err := source.Profile(ctx, comments.Artists[0])
	if err != nil {
		t.Fatalf("commenter profile: %v", err)
	}
	if profile.SoundCloudID == "" {
		t.Fatal("commenter did not resolve to SoundCloud ID")
	}
	t.Logf("seeds=%d tracks=%d commenters=%d followers=%d", len(seeds.Artists), len(tracks.Tracks), len(comments.Artists), len(followers.Artists))
}
