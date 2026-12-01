package search_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search"
	graphsearch "github.com/Soless1/SoundScout/scout/internal/usecase/search/graph"
	graphmocks "github.com/Soless1/SoundScout/scout/internal/usecase/search/graph/mocks"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search/mocks"
	topsearch "github.com/Soless1/SoundScout/scout/internal/usecase/search/top"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type soundCloudClient interface {
	Search(ctx context.Context, tag string, cursor string) (port.SearchPage, error)
	Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
	SearchArtists(ctx context.Context, tag string, cursor string) (port.ArtistPage, error)
	ArtistTracks(ctx context.Context, artist entity.Artist, cursor string) (port.SearchPage, error)
	Commenters(ctx context.Context, track entity.Track, cursor string) (port.ArtistPage, error)
	Followers(ctx context.Context, artist entity.Artist, cursor string) (port.ArtistPage, error)
}

type concurrentSource struct {
	soundCloudClient
	active  atomic.Int32
	maximum atomic.Int32
	reached chan struct{}
	release chan struct{}
}

func (s *concurrentSource) Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error) {
	active := s.active.Add(1)
	defer s.active.Add(-1)
	for maximum := s.maximum.Load(); active > maximum; maximum = s.maximum.Load() {
		if s.maximum.CompareAndSwap(maximum, active) {
			break
		}
	}
	if active == 5 {
		select {
		case s.reached <- struct{}{}:
		default:
		}
	}
	select {
	case <-s.release:
		return s.soundCloudClient.Profile(ctx, artist)
	case <-ctx.Done():
		return entity.Artist{}, ctx.Err()
	}
}

func TestAlgorithmsShareWorkerLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	publisher := mocks.NewMockeventPublisher(ctrl)
	publisher.EXPECT().Publish(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	store := graphmocks.NewMockresultStore(ctrl)
	store.EXPECT().SaveItem(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	store.EXPECT().SavePerson(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	runtime := search.NewRuntime(publisher, zap.NewNop(), 5)
	source := &concurrentSource{
		soundCloudClient: demo.NewClient(0),
		reached:          make(chan struct{}, 1),
		release:          make(chan struct{}),
	}
	top := topsearch.NewTopService(source, runtime, store, zap.NewNop())
	graph := graphsearch.NewGraphService(source, runtime, store)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	finished := make(chan error, 2)
	go func() {
		finished <- top.Run(ctx, entity.Job{ID: 1, Tags: []string{"hyperpop"}, TrackLimit: 20})
	}()
	go func() {
		finished <- graph.Run(ctx, entity.Job{ID: 2, Tags: []string{"hyperpop"}, SeedArtistLimit: 2, TracksPerArtist: 2})
	}()
	select {
	case <-source.reached:
	case <-ctx.Done():
		t.Fatal("search did not use all workers")
	}
	close(source.release)
	for range 2 {
		if err := <-finished; err != nil {
			t.Fatal(err)
		}
	}
	if source.maximum.Load() != 5 {
		t.Fatalf("concurrent profiles = %d, want global limit 5", source.maximum.Load())
	}
}
