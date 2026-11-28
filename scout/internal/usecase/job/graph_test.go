package job

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/usecase/job/mocks"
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
			jobs := mocks.NewMockjobRepository(ctrl)
			catalog := mocks.NewMockcatalogRepository(ctrl)
			transaction := mocks.NewMocktransactor(ctrl)
			publisher := mocks.NewMockeventPublisher(ctrl)
			var mu sync.Mutex
			people := make(map[string]struct{})
			transaction.EXPECT().WithTx(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, f func(context.Context) error) error {
				mu.Lock()
				defer mu.Unlock()
				return f(ctx)
			}).AnyTimes()
			item := entity.Job{
				ID:              1,
				Status:          entity.JobStatusRunning,
				Tags:            []string{"hyperpop"},
				CrawlMode:       entity.CrawlGraph,
				SeedArtistLimit: 2,
				TracksPerArtist: 2,
				ProfileLimit:    test.limit,
			}
			jobs.EXPECT().GetJobForUpdate(gomock.Any(), item.ID).Return(item, nil).AnyTimes()
			jobs.EXPECT().ItemExists(gomock.Any(), item.ID, gomock.Any()).Return(false, nil).AnyTimes()
			jobs.EXPECT().CountItems(gomock.Any(), item.ID).Return(int64(0), nil).AnyTimes()
			jobs.EXPECT().SaveItem(gomock.Any(), item.ID, int64(1), gomock.Any()).Return(nil).AnyTimes()
			catalog.EXPECT().SaveMatch(gomock.Any(), gomock.Any()).Return(int64(1), nil).AnyTimes()
			catalog.EXPECT().SavePerson(gomock.Any(), item.ID, gomock.Any()).DoAndReturn(func(_ context.Context, _ int64, check entity.PersonCheck) error {
				if _, exists := people[check.Profile.SoundCloudID]; exists {
					return fmt.Errorf("duplicate profile: %s", check.Profile.SoundCloudID)
				}
				people[check.Profile.SoundCloudID] = struct{}{}
				return nil
			}).AnyTimes()
			publisher.EXPECT().Publish(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			service := NewJobService(jobs, catalog, transaction, demo.NewClient(0), publisher, zap.NewNop(), 5)

			if err := service.runGraph(context.Background(), item); err != nil {
				t.Fatal(err)
			}
			if len(people) != test.want {
				t.Fatalf("processed profiles = %d, want %d", len(people), test.want)
			}
		})
	}
}

func TestGraphProfileLimitValidation(t *testing.T) {
	service := NewJobService(nil, nil, nil, nil, nil, zap.NewNop(), 5)
	for _, limit := range []int{-1, entity.MaxProfileLimit + 1} {
		if _, err := service.CreateGraphJob(context.Background(), []string{"hyperpop"}, 2, 2, limit, false); !errors.Is(err, entity.ErrInvalidInput) {
			t.Fatalf("profile limit %d: error = %v, want invalid input", limit, err)
		}
	}
}
