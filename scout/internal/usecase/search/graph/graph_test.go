package graph

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search/graph/mocks"
	searchmocks "github.com/Soless1/SoundScout/scout/internal/usecase/search/mocks"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestGraphProfileLimit(t *testing.T) {
	for _, test := range []struct {
		name  string
		limit int
		want  int
	}{
		{
			name:  "below seed count",
			limit: 1,
			want:  1,
		},
		{
			name:  "during expansion",
			limit: 3,
			want:  3,
		},
		{
			name:  "concurrent workers",
			limit: 5,
			want:  5,
		},
		{
			name:  "source exhausted",
			limit: 100,
			want:  6,
		},
		{
			name:  "legacy unlimited",
			limit: 0,
			want:  6,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			store := mocks.NewMockresultStore(ctrl)
			publisher := searchmocks.NewMockeventPublisher(ctrl)
			var mu sync.Mutex
			people := make(map[string]struct{})
			item := entity.Job{
				ID:              1,
				Status:          entity.JobStatusRunning,
				Tags:            []string{"hyperpop"},
				CrawlMode:       entity.CrawlGraph,
				SeedArtistLimit: 2,
				TracksPerArtist: 2,
				ProfileLimit:    test.limit,
			}
			store.EXPECT().SaveItem(gomock.Any(), item.ID, gomock.Any()).Return(nil).AnyTimes()
			store.EXPECT().SavePerson(gomock.Any(), item.ID, gomock.Any()).DoAndReturn(func(_ context.Context, _ int64, check entity.PersonCheck) error {
				mu.Lock()
				defer mu.Unlock()
				if _, exists := people[check.Profile.SoundCloudID]; exists {
					return fmt.Errorf("duplicate profile: %s", check.Profile.SoundCloudID)
				}
				people[check.Profile.SoundCloudID] = struct{}{}
				return nil
			}).AnyTimes()
			publisher.EXPECT().Publish(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			service := NewGraphService(demo.NewClient(0), search.NewRuntime(publisher, zap.NewNop(), 5), store)

			if err := service.Run(context.Background(), item); err != nil {
				t.Fatal(err)
			}
			if len(people) != test.want {
				t.Fatalf("processed profiles = %d, want %d", len(people), test.want)
			}
		})
	}
}
