//go:build integration

package browser

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

func TestGraphCollectionLifecycle(t *testing.T) {
	source := testBrowser(t)
	var visits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" {
			w.WriteHeader(204)
			return
		}
		visits.Add(1)
		_, _ = fmt.Fprint(w, `<script>let count=0;function more(){for(let i=0;i<25&&count<51;i++,count++){const a=document.createElement('a');a.className='userBadgeListItem__heading';a.href=location.origin+(count===50?'/last-user':'/repeated-user');a.textContent='Person';a.style='display:block;height:100px';document.body.appendChild(a)}}addEventListener('DOMContentLoaded',more);addEventListener('scroll',()=>setTimeout(more,50))</script>`)
	}))
	defer server.Close()
	source.baseURL = server.URL
	owner, cancel := context.WithCancel(context.Background())
	defer cancel()
	seed := entity.Artist{ProfileURL: server.URL + "/seed"}
	first, err := source.Followers(owner, seed, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Artists) != 50 || first.Next == "" {
		t.Fatalf("initial batch: %d", len(first.Artists))
	}
	second, err := source.Followers(owner, seed, first.Next)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Artists) != 1 || second.Next != "" || second.Artists[0].ProfileURL != server.URL+"/last-user" {
		t.Fatalf("duplicate authors truncated the collection: %+v", second)
	}
	if visits.Load() != 1 {
		t.Fatal("collection page was reloaded")
	}
	source.collectionsMu.Lock()
	active := len(source.collections)
	source.collectionsMu.Unlock()
	if active != 0 {
		t.Fatal("exhausted collection not released")
	}
	next, err := source.Followers(owner, seed, "")
	if err != nil {
		t.Fatal(err)
	}
	source.CloseCursor(next.Next)
	if _, err = source.Followers(owner, seed, next.Next); err == nil {
		t.Fatal("explicitly closed cursor remained usable")
	}
	pending, err := source.Followers(owner, seed, "")
	if err != nil {
		t.Fatal(err)
	}
	if pending.Next == "" {
		t.Fatal("no cursor to cancel")
	}
	cancel()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		source.collectionsMu.Lock()
		active = len(source.collections)
		source.collectionsMu.Unlock()
		if active == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("context cancellation did not release the collection")
}
