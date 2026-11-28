package demo

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
)

const (
	artistCount  = 12
	hyperpopTag  = "hyperpop"
	contactCount = 7
	trackCount   = 240
	pageSize     = 40
)

type client struct {
	delay time.Duration
}

func NewClient(delay time.Duration) *client {
	return &client{delay: delay}
}

func (c *client) Search(ctx context.Context, tag, cursor string) (port.SearchPage, error) {
	if err := c.wait(ctx); err != nil {
		return port.SearchPage{}, err
	}
	offset := 0
	if cursor != "" {
		var err error
		offset, err = strconv.Atoi(cursor)
		if err != nil || offset < 0 {
			return port.SearchPage{}, entity.ErrInvalidInput
		}
	}
	tracks := make([]entity.Track, 0, trackCount)
	tags := []string{"madk1d", hyperpopTag, "electronic", "ambient"}
	for i := 0; i < trackCount; i++ {
		trackTags := []string{tags[i%len(tags)], "independent"}
		if !strings.EqualFold(tag, trackTags[0]) && !strings.EqualFold(tag, "independent") {
			continue
		}
		artistID := i%artistCount + 1
		artist := demoArtist(artistID)
		tracks = append(tracks, entity.Track{
			SoundCloudID: fmt.Sprintf("demo-track-%d", i+1),
			Artist:       artist,
			Title:        fmt.Sprintf("%s / Эскиз %02d", artist.Alias, i/artistCount+1),
			URL:          fmt.Sprintf("%s/sketch-%d", artist.ProfileURL, i+1),
			Tags:         trackTags,
		})
	}
	port.Observe(ctx, port.RequestObservation{
		StatusCode: http.StatusOK,
		DurationMS: uint32(c.delay.Milliseconds()),
		EntityID:   tag,
	})
	if offset >= len(tracks) {
		return port.SearchPage{Tracks: []entity.Track{}}, nil
	}
	end := min(offset+pageSize, len(tracks))
	next := ""
	if end < len(tracks) {
		next = strconv.Itoa(end)
	}
	return port.SearchPage{
		Tracks: tracks[offset:end],
		Next:   next,
	}, nil
}

func (c *client) Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error) {
	if err := c.wait(ctx); err != nil {
		return entity.Artist{}, err
	}
	id, err := strconv.Atoi(strings.TrimPrefix(artist.SoundCloudID, "demo-artist-"))
	if err != nil {
		return entity.Artist{}, err
	}
	profile := demoArtist(id)
	if id <= contactCount {
		profile.Description = fmt.Sprintf("Демонстрационный профиль. Для сотрудничества Telegram https://t.me/ss_demo_artist_%d", id)
	}
	port.Observe(ctx, port.RequestObservation{
		StatusCode: http.StatusOK,
		DurationMS: uint32(c.delay.Milliseconds()),
		EntityID:   artist.SoundCloudID,
	})
	return profile, nil
}

func (c *client) wait(ctx context.Context) error {
	timer := time.NewTimer(c.delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func demoArtist(id int) entity.Artist {
	counts := []int64{0, 25, 150, 750, 1500, 5000, 10000, 25000, 50000, 100000, 250000, 500000}
	followers := counts[(id-1)%len(counts)]
	names := []string{"Лунный контур", "Тихий импульс", "Неоновый берег", "Полюс света", "Северный шум", "Мягкий сигнал", "Дальний свет", "Тёплый воздух", "Синий час", "Пустой город", "Новая волна", "Линия звука"}
	return entity.Artist{
		SoundCloudID:   fmt.Sprintf("demo-artist-%d", id),
		Alias:          names[(id-1)%len(names)],
		ProfileURL:     fmt.Sprintf("https://soundcloud.com/ss-demo-artist-%d", id),
		FollowersCount: &followers,
	}
}
