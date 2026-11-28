package browser

import (
	"context"
	"net/url"
	"strings"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
)

const peoplePageSize = 50

func (c *client) SearchArtists(ctx context.Context, tag, cursor string) (port.ArtistPage, error) {
	address := c.baseURL + "/search/people?" + url.Values{"q": {tag}}.Encode()
	return c.people(ctx, address, ".userItem__title a", `document.querySelector('.userItem__title a, .searchList__empty') !== null`, cursor)
}

func (c *client) Followers(ctx context.Context, artist entity.Artist, cursor string) (port.ArtistPage, error) {
	if err := c.validateURL(artist.ProfileURL, 1); err != nil {
		return port.ArtistPage{}, err
	}
	return c.people(ctx, artist.ProfileURL+"/followers", "a.userBadgeListItem__heading, .userBadgeListItem__heading a", `document.querySelector('.userBadgeListItem__heading, .userNetwork .emptyMessage') !== null || (window.__sc_hydration||[]).some(x=>x.hydratable==='user' && x.data.followers_count===0)`, cursor)
}

func (c *client) Commenters(ctx context.Context, track entity.Track, cursor string) (port.ArtistPage, error) {
	if err := c.validateURL(track.URL, 2); err != nil {
		return port.ArtistPage{}, err
	}
	return c.people(ctx, track.URL+"/comments", "a.commentItem__usernameLink", `document.querySelector('a.commentItem__usernameLink') !== null || (window.__sc_hydration||[]).some(x=>x.hydratable==='sound' && x.data.comment_count===0)`, cursor)
}

func (c *client) ArtistTracks(ctx context.Context, artist entity.Artist, cursor string) (port.SearchPage, error) {
	result := port.SearchPage{Tracks: []entity.Track{}}
	if err := c.validateURL(artist.ProfileURL, 1); err != nil {
		return result, err
	}
	links, next, err := c.collection(ctx, artist.ProfileURL+"/tracks", ".soundList a.soundTitle__title", `document.querySelector('.soundList a.soundTitle__title') !== null || (window.__sc_hydration||[]).some(x=>x.hydratable==='user' && x.data.track_count===0)`, cursor, searchPageSize)
	if err != nil {
		return result, err
	}
	result.Next = next
	for _, link := range links {
		if err = c.validateURL(link, 2); err != nil {
			return result, err
		}
		track, loadErr := c.track(ctx, link)
		if loadErr != nil {
			return result, loadErr
		}
		result.Tracks = append(result.Tracks, track)
	}
	return result, nil
}

func (c *client) people(ctx context.Context, address, selector, ready, cursor string) (port.ArtistPage, error) {
	result := port.ArtistPage{Artists: []entity.Artist{}}
	links, next, err := c.collection(ctx, address, selector, ready, cursor, peoplePageSize)
	if err != nil {
		return result, err
	}
	result.Next = next
	for _, link := range links {
		if err = c.validateURL(link, 1); err != nil {
			return result, err
		}
		parsed, _ := url.Parse(link)
		result.Artists = append(result.Artists, entity.Artist{
			Alias:      strings.Trim(parsed.Path, "/"),
			ProfileURL: link,
		})
	}
	return result, nil
}
