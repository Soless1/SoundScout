package browser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sync"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"golang.org/x/time/rate"
)

const (
	defaultBaseURL = "https://soundcloud.com"
	defaultTimeout = 30 * time.Second
	maxRequestMS   = 10000
	maxBrowserTabs = 5
)

type Options struct {
	ExecPath  string
	Timeout   time.Duration
	RPS       float64
	Retries   int
	NoSandbox bool
}

type client struct {
	baseURL           string
	timeout           time.Duration
	collectionsMu     sync.Mutex
	collections       map[string]*collectionSession
	newCollectionPage func(context.Context) (context.Context, context.CancelFunc)
	retries           int
	limiter           *rate.Limiter
	slots             chan struct{}
	pauseMu           sync.Mutex
	pauseUntil        time.Time
	newPage           func(context.Context) (context.Context, context.CancelFunc)
	close             func()
}

// NewClient starts one browser; each operation uses an isolated tab.
// Close must be called when the source is no longer needed.
func NewClient(ctx context.Context, options Options) (*client, error) {
	if options.RPS <= 0 {
		options.RPS = 2
	}
	if options.Retries < 0 {
		return nil, errors.New("invalid browser retries")
	}
	if options.Timeout <= 0 {
		options.Timeout = defaultTimeout
	}
	flags := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	flags = append(flags, chromedp.DisableGPU, chromedp.Flag("disable-software-rasterizer", true))
	if options.ExecPath != "" {
		flags = append(flags, chromedp.ExecPath(options.ExecPath))
	}
	if options.NoSandbox {
		flags = append(flags, chromedp.NoSandbox)
	}
	allocator, cancelAllocator := chromedp.NewExecAllocator(ctx, flags...)
	browser, cancelBrowser := chromedp.NewContext(allocator)
	startupTimer := time.AfterFunc(options.Timeout, cancelBrowser)
	defer startupTimer.Stop()
	if err := chromedp.Run(browser); err != nil {
		cancelBrowser()
		cancelAllocator()
		return nil, fmt.Errorf("start SoundCloud browser: %w", err)
	}
	return &client{
		baseURL:     defaultBaseURL,
		timeout:     options.Timeout,
		collections: make(map[string]*collectionSession),
		newCollectionPage: func(request context.Context) (context.Context, context.CancelFunc) {
			tab, cancelTab := chromedp.NewContext(browser)
			stop := context.AfterFunc(request, cancelTab)
			return tab, func() {
				stop()
				cancelTab()
			}
		},
		retries: options.Retries,
		limiter: rate.NewLimiter(rate.Limit(options.RPS), 1),
		slots:   make(chan struct{}, maxBrowserTabs),
		newPage: func(request context.Context) (context.Context, context.CancelFunc) {
			tab, cancelTab := chromedp.NewContext(browser)
			timed, cancelTimeout := context.WithTimeout(tab, options.Timeout)
			stop := context.AfterFunc(request, cancelTimeout)
			return timed, func() {
				stop()
				cancelTimeout()
				cancelTab()
			}
		},
		close: func() {
			cancelBrowser()
			cancelAllocator()
		},
	}, nil
}

func (c *client) Close() {
	c.collectionsMu.Lock()
	sessions := c.collections
	c.collections = make(map[string]*collectionSession)
	c.collectionsMu.Unlock()
	for _, session := range sessions {
		session.close()
	}
	c.close()
}

func (c *client) track(ctx context.Context, address string) (entity.Track, error) {
	var row trackData
	err := c.read(ctx, address, address, `Boolean((window.__sc_hydration || []).find(x => x.hydratable === 'sound'))`, `(window.__sc_hydration || []).find(x => x.hydratable === 'sound').data`, &row)
	if err != nil {
		return entity.Track{}, err
	}
	track := entity.Track{
		SoundCloudID: sourceID(row.URN, row.ID),
		Title:        row.Title,
		URL:          row.URL,
		Tags:         parseTags(row.Tags),
		Artist:       row.User.artist(),
	}
	if track.SoundCloudID == "" || track.Title == "" || track.Artist.SoundCloudID == "" {
		return track, errors.New("incomplete SoundCloud track data")
	}
	if err := c.validateURL(track.URL, 2); err != nil {
		return track, err
	}
	if err := c.validateURL(track.Artist.ProfileURL, 1); err != nil {
		return track, err
	}
	return track, nil
}

func (c *client) Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error) {
	if err := c.validateURL(artist.ProfileURL, 1); err != nil {
		return artist, err
	}
	var row struct {
		User  userData `json:"user"`
		Links []string `json:"links"`
	}
	err := c.read(ctx, artist.ProfileURL, artist.SoundCloudID,
		`Boolean((window.__sc_hydration || []).find(x => x.hydratable === 'user')) && document.querySelector('.userSidebar .web-profiles') !== null`,
		`({user:(window.__sc_hydration || []).find(x => x.hydratable === 'user').data, links:Array.from(document.querySelectorAll('.userSidebar .web-profiles a[href], .profileHeaderInfo a[href]')).map(a=>a.href)})`, &row)
	if err != nil {
		return artist, err
	}
	profile := row.User.artist()
	if artist.SoundCloudID != "" && profile.SoundCloudID != artist.SoundCloudID {
		return artist, errors.New("SoundCloud profile ID mismatch")
	}
	if profile.Alias == "" {
		return artist, errors.New("incomplete SoundCloud profile data")
	}
	if err := c.validateURL(profile.ProfileURL, 1); err != nil {
		return artist, err
	}
	profile.WebLinks = profileLinks(append(profile.WebLinks, row.Links...))
	return profile, nil
}

func (c *client) validateURL(address string, segments int) error {
	parsed, err := url.Parse(address)
	base, baseErr := url.Parse(c.baseURL)
	if err != nil || baseErr != nil || parsed.Scheme != base.Scheme || parsed.Host != base.Host || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.RawPath != "" || len(strings.Split(strings.Trim(parsed.Path, "/"), "/")) != segments || strings.Contains(parsed.Path, "..") {
		return errors.New("invalid SoundCloud page URL")
	}
	return nil
}

func (c *client) readAttempt(ctx context.Context, address, entityID, ready, expression string, result any, actions ...chromedp.Action) error {
	tab, cancel := c.newPage(ctx)
	defer cancel()
	return c.readTab(ctx, tab, address, entityID, ready, expression, result, true, actions...)
}

func (c *client) readTab(ctx, tab context.Context, address, entityID, ready, expression string, result any, navigate bool, actions ...chromedp.Action) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	started := time.Now()
	observation := port.RequestObservation{EntityID: entityID}
	upstreamErrors := make(chan *pageError, 1)
	defer func() {
		select {
		case upstream := <-upstreamErrors:
			if err == nil || errors.Is(err, context.DeadlineExceeded) {
				err = upstream
				observation.StatusCode = uint16(upstream.status)
			}
		default:
		}
		observation.DurationMS = uint32(min(time.Since(started).Milliseconds(), maxRequestMS))
		observation.Error = err
		port.Observe(ctx, observation)
	}()
	responses := make(chan *network.Response, 1)
	chromedp.ListenTarget(tab, func(event any) {
		if received, ok := event.(*network.EventResponseReceived); ok && (received.Type == network.ResourceTypeXHR || received.Type == network.ResourceTypeFetch) {
			parsed, parseErr := url.Parse(received.Response.URL)
			base, baseErr := url.Parse(c.baseURL)
			if parseErr == nil && baseErr == nil && (parsed.Host == base.Host || parsed.Host == "api-v2.soundcloud.com" || parsed.Host == "api.soundcloud.com") && (received.Response.Status == http.StatusTooManyRequests || received.Response.Status >= http.StatusInternalServerError) {
				select {
				case upstreamErrors <- &pageError{
					status: int(received.Response.Status),
					delay:  retryAfter(received.Response.Headers),
				}:
				default:
				}
			}
		}
		if received, ok := event.(*network.EventResponseReceived); ok && received.Type == network.ResourceTypeDocument && received.Response.URL == address {
			select {
			case responses <- received.Response:
			default:
			}
		}
	})
	if navigate {
		observation.StatusCode, err = c.navigate(tab, address, responses)
		if err != nil {
			return err
		}
	} else {
		observation.StatusCode = http.StatusOK
	}
	tasks := make([]chromedp.Action, 0, len(actions)+2)
	tasks = append(tasks, chromedp.Poll(ready, nil))
	tasks = append(tasks, actions...)
	tasks = append(tasks, chromedp.Evaluate(expression, result))
	if err = chromedp.Run(tab, tasks...); err != nil {
		return fmt.Errorf("read SoundCloud page: %w", err)
	}
	return nil
}

func (c *client) navigate(tab context.Context, address string, responses <-chan *network.Response) (uint16, error) {
	response, err := chromedp.RunResponse(tab, chromedp.Navigate(address))
	if response == nil {
		select {
		case response = <-responses:
		default:
		}
	}
	var status uint16
	if response != nil {
		status = uint16(response.Status)
		if response.Status == http.StatusUnauthorized || response.Status == http.StatusForbidden {
			return status, &pageError{status: int(response.Status)}
		}
		if response.Status < http.StatusOK || response.Status >= http.StatusMultipleChoices {
			return status, &pageError{
				status: int(response.Status),
				delay:  retryAfter(response.Headers),
			}
		}
	}
	if err != nil {
		return status, fmt.Errorf("navigate SoundCloud page: %w", err)
	}
	if response == nil {
		return status, errors.New("SoundCloud navigation returned no response")
	}
	final, parseErr := url.Parse(response.URL)
	base, baseErr := url.Parse(c.baseURL)
	if parseErr != nil || baseErr != nil || final.Scheme != base.Scheme || final.Host != base.Host {
		return status, errors.New("unexpected SoundCloud redirect")
	}
	return status, nil
}
