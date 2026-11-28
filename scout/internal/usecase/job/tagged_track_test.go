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

type cursorTrackingSource struct {
	graphSoundCloudClient
	closed []string
}

func (s *cursorTrackingSource) CloseCursor(cursor string) {
	s.closed = append(s.closed, cursor)
}

func TestContactTrackTagRequirement(t *testing.T) {
	profile := entity.Artist{
		SoundCloudID: "owner",
		Alias:        "artist",
		ProfileURL:   "https://soundcloud.com/artist",
		Description:  "https://t.me/artist_contact",
	}
	for _, test := range []struct {
		name         string
		require      bool
		noTelegram   bool
		pages        []port.SearchPage
		loadErr      error
		wantContacts int
		wantErr      bool
	}{
		{name: "disabled does not load tracks", wantContacts: 1},
		{name: "no telegram does not load tracks", require: true, noTelegram: true},
		{name: "no uploads", require: true, pages: []port.SearchPage{{}}},
		{name: "substring is not a tag match", require: true, pages: []port.SearchPage{{Tracks: []entity.Track{{Artist: profile, Tags: []string{"hyperpop-beats"}}}}}},
		{name: "foreign track is not proof", require: true, pages: []port.SearchPage{{Tracks: []entity.Track{{Artist: entity.Artist{SoundCloudID: "other"}, Tags: []string{"hyperpop"}}}}}},
		{name: "match on later page", require: true, wantContacts: 1, pages: []port.SearchPage{
			{Tracks: []entity.Track{{Artist: profile, Tags: []string{"pop"}}}, Next: "second"},
			{Tracks: []entity.Track{{Artist: profile, Tags: []string{" #HYPERPOP "}}}, Next: "unused"},
		}},
		{name: "load failure is not a negative match", require: true, loadErr: errors.New("upstream unavailable"), wantErr: true},
		{name: "repeated cursor", require: true, wantErr: true, pages: []port.SearchPage{{Next: "repeat"}, {Next: "repeat"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockSource := mocks.NewMockgraphSoundCloudClient(ctrl)
			source := &cursorTrackingSource{graphSoundCloudClient: mockSource}
			var scanCtx context.Context
			cursor := ""
			var calls []any
			for _, page := range test.pages {
				calls = append(calls, mockSource.EXPECT().ArtistTracks(gomock.Any(), profile, cursor).DoAndReturn(func(ctx context.Context, _ entity.Artist, _ string) (port.SearchPage, error) {
					scanCtx = ctx
					return page, nil
				}))
				cursor = page.Next
			}
			if len(calls) > 0 {
				gomock.InOrder(calls...)
			}
			if test.loadErr != nil {
				mockSource.EXPECT().ArtistTracks(gomock.Any(), profile, "").Return(port.SearchPage{}, test.loadErr)
			}
			person := profile
			if test.noTelegram {
				person.Description = ""
			}
			service := NewJobService(nil, nil, nil, source, nil, zap.NewNop(), 5)
			contacts, err := service.personContacts(context.Background(), entity.Job{Tags: []string{"hyperpop"}, RequireTaggedTrack: test.require}, person)
			if (err != nil) != test.wantErr || len(contacts) != test.wantContacts {
				t.Fatalf("contacts = %d, error = %v; want %d, error = %v", len(contacts), err, test.wantContacts, test.wantErr)
			}
			if scanCtx != nil && !errors.Is(scanCtx.Err(), context.Canceled) {
				t.Fatal("track collection context was not released")
			}
			if test.name == "match on later page" && (len(source.closed) != 1 || source.closed[0] != "unused") {
				t.Fatalf("unused cursor not released: %v", source.closed)
			}
		})
	}
}

func TestTrackTagCheckCancelled(t *testing.T) {
	ctrl := gomock.NewController(t)
	source := mocks.NewMockgraphSoundCloudClient(ctrl)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := hasTaggedTrack(ctx, source, entity.Artist{}, []string{"hyperpop"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
}
