package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
)

func TestSearchRetriesAndDecodesURN(t *testing.T) {
	t.Parallel()
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "OAuth test-token" || r.URL.Query().Get("tags") != "drum and bass" {
			t.Error("incorrect authorization or encoded tag")
		}
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprint(w, `{"collection":[{"urn":"soundcloud:tracks:1","title":"Test","permalink_url":"https://soundcloud.com/test/track","tag_list":"electronic \"drum and bass\"","user":{"urn":"soundcloud:users:2","username":"Test","followers_count":1234,"permalink_url":"https://soundcloud.com/test"}}],"next_href":""}`)
	}))
	defer server.Close()
	client := NewClient(Options{
		BaseURL:     server.URL,
		AccessToken: "test-token",
		Timeout:     time.Second,
		RPS:         1000,
		Retries:     1,
	})
	var observations []port.RequestObservation
	ctx := port.WithObserver(context.Background(), func(observation port.RequestObservation) {
		observations = append(observations, observation)
	})
	page, err := client.Search(ctx, "drum and bass", "")
	if err != nil {
		t.Fatal(err)
	}
	if attempts.Load() != 2 || len(page.Tracks) != 1 {
		t.Fatalf("attempts=%d tracks=%d", attempts.Load(), len(page.Tracks))
	}
	track := page.Tracks[0]
	if track.SoundCloudID != "soundcloud:tracks:1" || track.Artist.SoundCloudID != "soundcloud:users:2" || !reflect.DeepEqual(track.Tags, []string{"electronic", "drum and bass"}) {
		t.Fatalf("unexpected track: %+v", track)
	}
	if track.Artist.FollowersCount == nil || *track.Artist.FollowersCount != 1234 {
		t.Fatal("followers not decoded")
	}
	if len(observations) != 2 || observations[0].Error == nil || observations[1].Error != nil {
		t.Fatalf("missing request observations: %+v", observations)
	}
	if _, err := client.Search(ctx, "x", "https://evil.invalid/tracks"); err == nil {
		t.Fatal("accepted a cursor for another host")
	}
}

func TestUnauthorizedAndCancellation(t *testing.T) {
	t.Parallel()
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	client := NewClient(Options{
		BaseURL:     server.URL,
		AccessToken: "test",
		Timeout:     time.Second,
		RPS:         1000,
		Retries:     3,
	})
	if _, err := client.Search(context.Background(), "test", ""); !errors.Is(err, entity.ErrSourceAccess) {
		t.Fatalf("want access error, got %v", err)
	}
	if attempts.Load() != 1 {
		t.Fatal("unauthorized request retried")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Search(ctx, "test", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
}

func TestClientCredentialsTokenIsReused(t *testing.T) {
	t.Parallel()
	var tokens atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			tokens.Add(1)
			id, secret, ok := r.BasicAuth()
			if !ok || id != "client" || secret != "secret" {
				t.Error("missing client authentication")
			}
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" {
				t.Error("incorrect grant")
			}
			_, _ = fmt.Fprint(w, `{"access_token":"issued","refresh_token":"refresh","expires_in":3600}`)
			return
		}
		if r.Header.Get("Authorization") != "OAuth issued" {
			t.Error("missing issued token")
		}
		_, _ = fmt.Fprint(w, `{"collection":[]}`)
	}))
	defer server.Close()
	client := NewClient(Options{
		BaseURL:      server.URL,
		TokenURL:     server.URL + "/token",
		ClientID:     "client",
		ClientSecret: "secret",
		Timeout:      time.Second,
		RPS:          1000,
	})
	for range 2 {
		if _, err := client.Search(context.Background(), "test", ""); err != nil {
			t.Fatal(err)
		}
	}
	if tokens.Load() != 1 {
		t.Fatalf("expected one cached token, got %d", tokens.Load())
	}
}

func TestRateLimitPauseIsSharedAndCancelable(t *testing.T) {
	t.Parallel()
	client := NewClient(Options{RPS: 1000})
	client.pauseUntil = time.Now().Add(time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := client.waitReady(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}
