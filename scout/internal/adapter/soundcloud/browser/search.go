package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

const (
	searchPageSize    = 5
	maxSearchOffset   = 10000
	maxScrollAttempts = 200
	searchLinks       = `Array.from(new Set(Array.from(document.querySelectorAll('a.soundTitle__title')).map(a=>a.href)))`
	searchReady       = `document.querySelector('a.soundTitle__title, .search__empty, .searchList__empty') !== null`
)

type searchCursor struct {
	Session string `json:"session,omitempty"`
	Tag     string `json:"tag"`
	Offset  int    `json:"offset"`
}

func (c *client) Search(ctx context.Context, tag, cursor string) (port.SearchPage, error) {
	result := port.SearchPage{Tracks: []entity.Track{}}
	position := searchCursor{Tag: tag}
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || len(raw) > 4096 {
			return result, errors.New("invalid SoundCloud search cursor")
		}
		if err = json.Unmarshal(raw, &position); err != nil || position.Tag != tag || position.Offset < searchPageSize || position.Offset > maxSearchOffset {
			return result, errors.New("invalid SoundCloud search cursor")
		}
	}
	var links []string
	address := c.baseURL + "/search/sounds?" + url.Values{"q": {tag}}.Encode()
	err := c.read(ctx, address, tag, searchReady, searchLinks, &links, chromedp.ActionFunc(func(tab context.Context) error {
		links = nil
		return c.scrollTo(tab, position.Offset+searchPageSize, &links)
	}))
	if err != nil {
		return result, err
	}
	end := min(len(links), position.Offset+searchPageSize)
	if position.Offset >= end {
		return result, nil
	}
	seen := make(map[string]struct{}, end-position.Offset)
	for _, link := range links[position.Offset:end] {
		if err = c.validateURL(link, 2); err != nil {
			return result, err
		}
		track, trackErr := c.track(ctx, link)
		if trackErr != nil {
			var response *pageError
			if errors.As(trackErr, &response) && (response.status == 404 || response.status == 410) {
				continue
			}
			return result, trackErr
		}
		if _, exists := seen[track.SoundCloudID]; exists {
			continue
		}
		seen[track.SoundCloudID] = struct{}{}
		result.Tracks = append(result.Tracks, track)
	}
	if end == position.Offset+searchPageSize {
		raw, _ := json.Marshal(searchCursor{
			Tag:    tag,
			Offset: end,
		})
		result.Next = base64.RawURLEncoding.EncodeToString(raw)
	}
	return result, nil
}

func (c *client) scrollTo(ctx context.Context, wanted int, links *[]string) error {
	return c.scrollLinks(ctx, wanted, links, searchLinks, "a.soundTitle__title")
}

func (c *client) scrollLinks(ctx context.Context, wanted int, links *[]string, expression, selector string) error {
	idle := 0
	for attempt := 0; attempt < maxScrollAttempts; attempt++ {
		if err := chromedp.Run(ctx, chromedp.Evaluate(expression, links)); err != nil {
			return err
		}
		if len(*links) >= wanted || len(*links) == 0 {
			return nil
		}
		if err := c.waitReady(ctx); err != nil {
			return err
		}
		var grew bool
		script := fmt.Sprintf(`new Promise(resolve=>{
   const count=()=>%s.length;
   const before=count();
   let timer;
   const done=value=>{clearTimeout(timer);observer.disconnect();resolve(value)};
   const observer=new MutationObserver(()=>{if(count()>before)done(true)});
   observer.observe(document.body,{childList:true,subtree:true});
   timer=setTimeout(()=>done(false),3000);
   const links=document.querySelectorAll(%s);
   if(links.length)links[links.length-1].scrollIntoView({block:'end'});
   window.scrollTo(0,document.body.scrollHeight);
  })`, expression, quoteJS(selector))
		if err := chromedp.Run(ctx, chromedp.Evaluate(script, &grew, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
			return p.WithAwaitPromise(true)
		})); err != nil {
			return err
		}
		if grew {
			idle = 0
		} else {
			idle++
		}
		if idle >= 2 {
			return nil
		}
	}
	return errors.New("SoundCloud search exceeded scrolling limit")
}

func quoteJS(value string) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
