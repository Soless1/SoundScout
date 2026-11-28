package job

import (
	"context"
	"errors"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/job/mocks"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestProduceDeduplicatesAndStopsAtLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	source := mocks.NewMocksoundCloudClient(ctrl)
	service := NewJobService(nil, nil, nil, source, nil, zap.NewNop(), 5)
	ctx := context.Background()

	first := port.SearchPage{
		Tracks: []entity.Track{{SoundCloudID: "one"}, {SoundCloudID: "one"}},
		Next:   "page2",
	}
	second := port.SearchPage{
		Tracks: []entity.Track{{SoundCloudID: "one"}, {SoundCloudID: "two"}, {SoundCloudID: "three"}},
		Next:   "must-not-load",
	}
	gomock.InOrder(
		source.EXPECT().Search(ctx, "hyperpop", "").Return(first, nil),
		source.EXPECT().Search(ctx, "hyperpop", "page2").Return(second, nil),
	)

	queue := make(chan entity.Track, 10)
	err := service.produce(ctx, entity.Job{
		Tags:       []string{"hyperpop", "pop"},
		TrackLimit: 2,
	}, queue)
	if err != nil {
		t.Fatalf("produce() error = %v, want nil", err)
	}
	if len(queue) != 2 {
		t.Fatalf("produce() queued = %d, want 2", len(queue))
	}
	if (<-queue).SoundCloudID != "one" || (<-queue).SoundCloudID != "two" {
		t.Fatal("produce() returned unexpected tracks")
	}
}

func TestProduceCancelled(t *testing.T) {
	ctrl := gomock.NewController(t)
	source := mocks.NewMocksoundCloudClient(ctrl)
	service := NewJobService(nil, nil, nil, source, nil, zap.NewNop(), 5)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	source.EXPECT().Search(ctx, "hyperpop", "").Return(port.SearchPage{}, context.Canceled)

	queue := make(chan entity.Track, 10)
	err := service.produce(ctx, entity.Job{
		Tags:       []string{"hyperpop"},
		TrackLimit: 2,
	}, queue)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("produce() error = %v, want %v", err, context.Canceled)
	}
}

func TestPrepareItemMatchesExactTags(t *testing.T) {
	ctrl := gomock.NewController(t)
	source := mocks.NewMocksoundCloudClient(ctrl)
	service := NewJobService(nil, nil, nil, source, nil, zap.NewNop(), 5)
	ctx := context.Background()

	track := entity.Track{
		SoundCloudID: "track",
		Title:        "Track",
		URL:          "https://soundcloud.com/artist/track",
		Artist: entity.Artist{
			SoundCloudID: "artist",
			Alias:        "Artist",
			ProfileURL:   "https://soundcloud.com/artist",
		},
	}
	job := entity.Job{Tags: []string{"hyperpop"}}
	track.Tags = []string{"hyperpoptypebeat"}

	item, err := service.prepareItem(ctx, job, track)
	if err != nil || item.Outcome != entity.OutcomeNoMatch {
		t.Fatalf("prepareItem() outcome = %v, error = %v, want no_match", item.Outcome, err)
	}

	track.Tags = []string{" #HYPERPOP "}
	source.EXPECT().Profile(ctx, track.Artist).Return(track.Artist, nil)

	item, err = service.prepareItem(ctx, job, track)
	if err != nil || item.Outcome != entity.OutcomeMatched {
		t.Fatalf("prepareItem() outcome = %v, error = %v, want matched", item.Outcome, err)
	}
}
