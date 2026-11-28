package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/google/uuid"
)

type collectionSession struct {
	load    func(context.Context, int) ([]string, error)
	close   context.CancelFunc
	address string
	offset  int
	lock    chan struct{}
}

func (c *client) CloseCursor(cursor string) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return
	}
	var position searchCursor
	if json.Unmarshal(raw, &position) == nil {
		c.releaseCollection(position.Session)
	}
}

func (c *client) releaseCollection(id string) {
	c.collectionsMu.Lock()
	session := c.collections[id]
	delete(c.collections, id)
	c.collectionsMu.Unlock()
	if session != nil {
		session.close()
	}
}

func (c *client) collection(ctx context.Context, address, selector, ready, cursor string, size int) ([]string, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	position := searchCursor{Tag: address}
	var session *collectionSession
	if cursor == "" {
		position.Session = uuid.NewString()
		tab, closeTab := c.newCollectionPage(ctx)
		// The target event loop must use the collection lifetime, not the
		// timeout of its first batch, so subsequent batches can reuse it.
		startup := time.AfterFunc(c.timeout, closeTab)
		startErr := chromedp.Run(tab)
		startup.Stop()
		if startErr != nil {
			closeTab()
			return nil, "", fmt.Errorf("start collection tab: %w", startErr)
		}
		initialized := false
		expression := "Array.from(document.querySelectorAll(" + quoteJS(selector) + ")).map(a=>a.href)"
		session = &collectionSession{
			address: address,
			close:   closeTab,
			lock:    make(chan struct{}, 1),
		}
		session.load = func(request context.Context, wanted int) ([]string, error) {
			operation, cancel := context.WithTimeout(tab, c.timeout)
			defer cancel()
			stop := context.AfterFunc(request, cancel)
			defer stop()
			var links []string
			err := c.readTab(request, operation, address, address, ready, expression, &links, !initialized, chromedp.ActionFunc(func(page context.Context) error {
				return c.scrollLinks(page, wanted, &links, expression, selector)
			}))
			initialized = err == nil
			return links, err
		}
		c.collectionsMu.Lock()
		c.collections[position.Session] = session
		c.collectionsMu.Unlock()
		context.AfterFunc(ctx, func() {
			c.releaseCollection(position.Session)
		})
	} else {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) > 4096 {
			return nil, "", errors.New("invalid graph collection cursor")
		}
		if err = json.Unmarshal(raw, &position); err != nil || position.Tag != address || position.Offset < size || position.Session == "" {
			return nil, "", errors.New("invalid graph collection cursor")
		}
		c.collectionsMu.Lock()
		session = c.collections[position.Session]
		c.collectionsMu.Unlock()
		if session == nil || session.address != address {
			return nil, "", errors.New("expired graph collection cursor")
		}
	}
	select {
	case session.lock <- struct{}{}:
	case <-ctx.Done():
		return nil, "", ctx.Err()
	}
	defer func() {
		<-session.lock
	}()
	if position.Offset != session.offset {
		return nil, "", errors.New("graph collection cursor was already consumed")
	}
	var links []string
	err := c.perform(ctx, func() error {
		var loadErr error
		links, loadErr = session.load(ctx, position.Offset+size)
		return loadErr
	})
	if err != nil {
		c.releaseCollection(position.Session)
		return nil, "", err
	}
	start := position.Offset
	end := min(len(links), start+size)
	if start >= end {
		c.releaseCollection(position.Session)
		return []string{}, "", nil
	}
	next := ""
	session.offset = end
	if end == start+size {
		position.Offset = end
		raw, _ := json.Marshal(position)
		next = base64.RawURLEncoding.EncodeToString(raw)
	} else {
		c.releaseCollection(position.Session)
	}
	return links[start:end], next, nil
}
