package demo

import (
	"context"
	"strconv"
	"strings"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
)

func (c *client) SearchArtists(ctx context.Context, _ string, cursor string) (port.ArtistPage, error) {
	if err := c.wait(ctx); err != nil {
		return port.ArtistPage{}, err
	}
	if cursor != "" {
		return port.ArtistPage{Artists: []entity.Artist{}}, nil
	}
	result := port.ArtistPage{Artists: []entity.Artist{}}
	for id := 1; id <= artistCount; id++ {
		result.Artists = append(result.Artists, demoArtist(id))
	}
	return result, nil
}

func (c *client) ArtistTracks(ctx context.Context, artist entity.Artist, cursor string) (port.SearchPage, error) {
	if err := c.wait(ctx); err != nil {
		return port.SearchPage{}, err
	}
	if cursor != "" {
		return port.SearchPage{Tracks: []entity.Track{}}, nil
	}
	result := port.SearchPage{Tracks: []entity.Track{}}
	for i := 1; i <= 20; i++ {
		result.Tracks = append(result.Tracks, entity.Track{
			SoundCloudID: artist.SoundCloudID + "-graph-track-" + strconv.Itoa(i),
			Title:        "Demo track " + strconv.Itoa(i),
			URL:          artist.ProfileURL + "/graph-track-" + strconv.Itoa(i),
			Artist:       artist,
			Tags:         []string{hyperpopTag},
		})
	}
	return result, nil
}

func (c *client) Commenters(ctx context.Context, _ entity.Track, cursor string) (port.ArtistPage, error) {
	return c.related(ctx, cursor, []int{2, 3, 4, 2})
}

func (c *client) Followers(ctx context.Context, _ entity.Artist, cursor string) (port.ArtistPage, error) {
	return c.related(ctx, cursor, []int{3, 4, 5, 6})
}

func (c *client) related(ctx context.Context, cursor string, ids []int) (port.ArtistPage, error) {
	if err := c.wait(ctx); err != nil {
		return port.ArtistPage{}, err
	}
	result := port.ArtistPage{Artists: []entity.Artist{}}
	if strings.TrimSpace(cursor) != "" {
		return result, nil
	}
	for _, id := range ids {
		result.Artists = append(result.Artists, demoArtist(id))
	}
	return result, nil
}
