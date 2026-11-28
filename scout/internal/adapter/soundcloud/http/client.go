package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"golang.org/x/time/rate"
)

const (
	grantTypeParameter    = "grant_type"
	refreshTokenParameter = "refresh_token"
	defaultBaseURL        = "https://api.soundcloud.com"
	defaultTokenURL       = "https://secure.soundcloud.com/oauth/token"
	maxResponseSize       = 4 << 20
	maxRequestMS          = 10000
	searchPageSize        = 50
)

type Options struct {
	BaseURL      string
	TokenURL     string
	AccessToken  string
	ClientID     string
	ClientSecret string
	Timeout      time.Duration
	RPS          float64
	Retries      int
}

type client struct {
	httpClient *http.Client
	options    Options
	limiter    *rate.Limiter
	tokenMu    sync.Mutex
	token      string
	refresh    string
	expiresAt  time.Time
	pauseMu    sync.Mutex
	pauseUntil time.Time
}

type trackResponse struct {
	URN   string          `json:"urn"`
	ID    json.RawMessage `json:"id"`
	Title string          `json:"title"`
	URL   string          `json:"permalink_url"`
	Tags  string          `json:"tag_list"`
	User  userResponse    `json:"user"`
}

type userResponse struct {
	URN            string          `json:"urn"`
	ID             json.RawMessage `json:"id"`
	Username       string          `json:"username"`
	URL            string          `json:"permalink_url"`
	Description    string          `json:"description"`
	Website        string          `json:"website"`
	FollowersCount *int64          `json:"followers_count"`
}

func NewClient(options Options) *client {
	if options.BaseURL == "" {
		options.BaseURL = defaultBaseURL
	}
	if options.TokenURL == "" {
		options.TokenURL = defaultTokenURL
	}
	return &client{
		options: options,
		token:   options.AccessToken,
		limiter: rate.NewLimiter(rate.Limit(options.RPS), 1),
		httpClient: &http.Client{
			Timeout: options.Timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 || req.URL.Scheme != via[0].URL.Scheme || req.URL.Host != via[0].URL.Host {
					return errors.New("unexpected SoundCloud redirect")
				}
				return nil
			},
		},
	}
}

func (c *client) Search(ctx context.Context, tag, cursor string) (port.SearchPage, error) {
	address := c.options.BaseURL + "/tracks?" + url.Values{
		"tags": {tag}, "limit": {strconv.Itoa(searchPageSize)}, "linked_partitioning": {"true"},
	}.Encode()
	if cursor != "" {
		u, err := url.Parse(cursor)
		base, baseErr := url.Parse(c.options.BaseURL)
		if err != nil || baseErr != nil || u.Host != base.Host || u.Scheme != base.Scheme || u.Path != "/tracks" {
			return port.SearchPage{}, errors.New("invalid SoundCloud pagination URL")
		}
		address = cursor
	}
	raw, err := c.get(ctx, address, tag)
	if err != nil {
		return port.SearchPage{}, err
	}
	var response struct {
		Collection []trackResponse `json:"collection"`
		Next       string          `json:"next_href"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		var tracks []trackResponse
		if arrayErr := json.Unmarshal(raw, &tracks); arrayErr != nil {
			return port.SearchPage{}, fmt.Errorf("decode SoundCloud tracks: %w", err)
		}
		response.Collection = tracks
	}
	result := port.SearchPage{
		Tracks: make([]entity.Track, 0, len(response.Collection)),
		Next:   response.Next,
	}
	for _, row := range response.Collection {
		result.Tracks = append(result.Tracks, entity.Track{
			SoundCloudID: sourceID(row.URN, row.ID),
			Title:        row.Title,
			URL:          row.URL,
			Tags:         parseTags(row.Tags),
			Artist:       toArtist(row.User),
		})
	}
	return result, nil
}

func (c *client) Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error) {
	path := c.options.BaseURL + "/users/" + url.PathEscape(artist.SoundCloudID)
	raw, err := c.get(ctx, path, artist.SoundCloudID)
	if err != nil {
		return artist, err
	}
	var user userResponse
	if err = json.Unmarshal(raw, &user); err != nil {
		return artist, fmt.Errorf("decode SoundCloud profile: %w", err)
	}
	profile := toArtist(user)
	raw, err = c.get(ctx, path+"/web-profiles", artist.SoundCloudID)
	if err != nil {
		return profile, err
	}
	var links []struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &links); err != nil {
		return profile, fmt.Errorf("decode SoundCloud links: %w", err)
	}
	for _, link := range links {
		profile.WebLinks = append(profile.WebLinks, link.URL)
	}
	return profile, nil
}

func (c *client) get(ctx context.Context, address, entityID string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.options.Retries; attempt++ {
		if err := c.waitReady(ctx); err != nil {
			return nil, err
		}
		token, err := c.accessToken(ctx)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "OAuth "+token)
		req.Header.Set("Accept", "application/json")
		started := time.Now()
		response, requestErr := c.httpClient.Do(req)
		observation := port.RequestObservation{
			EntityID:   entityID,
			DurationMS: uint32(min(time.Since(started).Milliseconds(), maxRequestMS)),
		}
		if requestErr != nil {
			lastErr = fmt.Errorf("SoundCloud request: %w", requestErr)
			observation.Error = lastErr
			port.Observe(ctx, observation)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if err := wait(ctx, time.Second); err != nil {
				return nil, err
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, maxResponseSize))
		_ = response.Body.Close()
		observation.DurationMS = uint32(min(time.Since(started).Milliseconds(), maxRequestMS))
		observation.StatusCode = uint16(response.StatusCode)
		if response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices && readErr == nil {
			port.Observe(ctx, observation)
			return body, nil
		}
		lastErr = fmt.Errorf("SoundCloud HTTP %d", response.StatusCode)
		if readErr != nil {
			lastErr = fmt.Errorf("read SoundCloud response: %w", readErr)
		}
		observation.Error = lastErr
		port.Observe(ctx, observation)
		if response.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("%w: access token rejected", entity.ErrSourceAccess)
		}
		if response.StatusCode != http.StatusTooManyRequests && response.StatusCode < http.StatusInternalServerError && readErr == nil {
			return nil, lastErr
		}
		delay := retryAfter(response.Header.Get("Retry-After"))
		if response.StatusCode == http.StatusTooManyRequests {
			c.pauseMu.Lock()
			c.pauseUntil = maxTime(c.pauseUntil, time.Now().Add(delay))
			c.pauseMu.Unlock()
		}
		if attempt < c.options.Retries {
			if err := wait(ctx, delay); err != nil {
				return nil, err
			}
		}
	}
	return nil, lastErr
}

func (c *client) accessToken(ctx context.Context) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if c.token != "" && (c.options.AccessToken != "" || time.Now().Before(c.expiresAt)) {
		return c.token, nil
	}
	values := url.Values{grantTypeParameter: {"client_credentials"}}
	if c.refresh != "" {
		values = url.Values{grantTypeParameter: {refreshTokenParameter}, refreshTokenParameter: {c.refresh},
			"client_id": {c.options.ClientID}, "client_secret": {c.options.ClientSecret}}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.options.TokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}
	if c.refresh == "" {
		req.SetBasicAuth(c.options.ClientID, c.options.ClientSecret)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: token request failed", entity.ErrSourceAccess)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: token endpoint HTTP %d", entity.ErrSourceAccess, response.StatusCode)
	}
	var token struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Expires int    `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&token); err != nil || token.Access == "" {
		return "", fmt.Errorf("%w: invalid token response", entity.ErrSourceAccess)
	}
	c.token, c.refresh = token.Access, token.Refresh
	c.expiresAt = time.Now().Add(time.Duration(token.Expires)*time.Second - time.Minute)
	return c.token, nil
}

func sourceID(urn string, id json.RawMessage) string {
	if urn != "" {
		return urn
	}
	if string(id) == "null" {
		return ""
	}
	return strings.Trim(string(id), "\"")
}

func toArtist(user userResponse) entity.Artist {
	links := make([]string, 0, 1)
	if user.Website != "" {
		links = append(links, user.Website)
	}
	return entity.Artist{
		SoundCloudID:   sourceID(user.URN, user.ID),
		Alias:          user.Username,
		ProfileURL:     user.URL,
		Description:    user.Description,
		WebLinks:       links,
		FollowersCount: user.FollowersCount,
	}
}

func parseTags(raw string) []string {
	var tags []string
	var current strings.Builder
	quoted := false
	for _, char := range raw {
		switch {
		case char == '"':
			quoted = !quoted
		case (char == ' ' || char == '\t' || char == '\n') && !quoted:
			if current.Len() > 0 {
				tags = append(tags, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(char)
		}
	}
	if current.Len() > 0 {
		tags = append(tags, current.String())
	}
	return tags
}

func retryAfter(value string) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil && time.Until(date) > 0 {
		return time.Until(date)
	}
	return time.Second
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *client) waitReady(ctx context.Context) error {
	for {
		c.pauseMu.Lock()
		delay := time.Until(c.pauseUntil)
		c.pauseMu.Unlock()
		if delay > 0 {
			if err := wait(ctx, delay); err != nil {
				return err
			}
		}
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}
		c.pauseMu.Lock()
		paused := time.Now().Before(c.pauseUntil)
		c.pauseMu.Unlock()
		if !paused {
			return nil
		}
	}
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
