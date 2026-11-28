//go:build integration

package browser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/time/rate"
)

func TestBrowserPaginationAndRetries(t *testing.T) {
	source := testBrowser(t)
	source.limiter = rate.NewLimiter(1000, 1)
	source.retries = 1
	var address string
	var temporary, permanent atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch {
		case r.URL.Path == "/favicon.ico":
			w.WriteHeader(204)
		case r.URL.Path == "/temporary":
			if temporary.Add(1) == 1 {
				w.WriteHeader(503)
				return
			}
			_, _ = fmt.Fprint(w, `<div>ok</div>`)
		case r.URL.Path == "/permanent":
			permanent.Add(1)
			w.WriteHeader(404)
		case r.URL.Path == "/limited":
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(429)
		case r.URL.Path == "/xhr-error":
			_, _ = fmt.Fprint(w, `<script>fetch('/limited').then(()=>window.finished=true)</script>`)
		case r.URL.Path == "/search/sounds":
			_, _ = fmt.Fprintf(w, `<script>
   let count=0;
   function more(){for(let j=0;j<3&&count<13;j++,count++){const a=document.createElement('a');a.className='soundTitle__title';a.href='%s/artist/t'+count;a.textContent='Track '+count;a.style='display:block;height:300px';document.body.appendChild(a)}}
   addEventListener('scroll',()=>setTimeout(more,100));addEventListener('DOMContentLoaded',more);
   </script>`, address)
		case strings.HasPrefix(r.URL.Path, "/artist/t"):
			id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/artist/t"))
			if err != nil {
				t.Error(err)
			}
			_, _ = fmt.Fprintf(w, `<script>window.__sc_hydration=[{hydratable:'sound',data:{id:%d,title:'Track',permalink_url:'%s%s',tag_list:'hyperpop',user:{id:7,username:'Artist',permalink_url:'%s/artist'}}}]</script>`, id+100, address, r.URL.Path, address)
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	address = server.URL
	source.baseURL = address
	seen := map[string]bool{}
	cursor := ""
	for pages := 0; ; pages++ {
		if pages > 4 {
			t.Fatal("pagination did not end")
		}
		page, err := source.Search(context.Background(), "hyperpop", cursor)
		if err != nil {
			t.Fatal(err)
		}
		for _, track := range page.Tracks {
			if seen[track.SoundCloudID] {
				t.Fatalf("repeated track %s", track.SoundCloudID)
			}
			seen[track.SoundCloudID] = true
		}
		if page.Next == "" {
			break
		}
		if _, err = source.Search(context.Background(), "different tag", page.Next); err == nil {
			t.Fatal("cursor accepted for different tag")
		}
		cursor = page.Next
	}
	if len(seen) != 13 {
		t.Fatalf("pagination lost tracks: %d", len(seen))
	}
	var result string
	if err := source.read(context.Background(), address+"/temporary", "temporary", "true", "'ok'", &result); err != nil || result != "ok" || temporary.Load() != 2 {
		t.Fatalf("temporary retry: %s %v attempts=%d", result, err, temporary.Load())
	}
	if err := source.read(context.Background(), address+"/permanent", "permanent", "true", "'ok'", &result); err == nil || permanent.Load() != 1 {
		t.Fatalf("permanent retry: %v attempts=%d", err, permanent.Load())
	}
	source.retries = 0
	if err := source.read(context.Background(), address+"/xhr-error", "limited", "window.finished === true", "'ok'", &result); err == nil {
		t.Fatal("429 ignored")
	}
	source.pauseMu.Lock()
	remaining := time.Until(source.pauseUntil)
	source.pauseMu.Unlock()
	if remaining < time.Second {
		t.Fatalf("Retry-After not shared: %v", remaining)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := source.waitReady(ctx); err == nil {
		t.Fatal("shared pause ignored cancellation")
	}
}

func TestBrowserConcurrency(t *testing.T) {
	source := testBrowser(t)
	source.limiter = rate.NewLimiter(1000, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "<div>ready</div>")
	}))
	defer server.Close()
	source.baseURL = server.URL
	arrived := make(chan struct{}, maxBrowserTabs+1)
	release := make(chan struct{})
	done := make(chan error, maxBrowserTabs+1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for range maxBrowserTabs + 1 {
		go func() {
			var result string
			done <- source.read(ctx, server.URL, "concurrent", "true", "'ok'", &result, chromedp.ActionFunc(func(tab context.Context) error {
				arrived <- struct{}{}
				select {
				case <-release:
					return nil
				case <-tab.Done():
					return tab.Err()
				}
			}))
		}()
	}
	for range maxBrowserTabs {
		select {
		case <-arrived:
		case <-ctx.Done():
			close(release)
			t.Fatal("tabs did not start")
		}
	}
	if len(source.slots) != maxBrowserTabs {
		close(release)
		t.Fatal("incorrect tab concurrency")
	}
	select {
	case <-arrived:
		close(release)
		t.Fatal("too many active tabs")
	default:
	}
	close(release)
	for range maxBrowserTabs + 1 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}
