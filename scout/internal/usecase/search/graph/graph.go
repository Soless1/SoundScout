package graph

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search"
)

type (
	soundCloudClient interface {
		Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
	}

	graphSoundCloudClient interface {
		soundCloudClient
		SearchArtists(ctx context.Context, tag string, cursor string) (port.ArtistPage, error)
		ArtistTracks(ctx context.Context, artist entity.Artist, cursor string) (port.SearchPage, error)
		Commenters(ctx context.Context, track entity.Track, cursor string) (port.ArtistPage, error)
		Followers(ctx context.Context, artist entity.Artist, cursor string) (port.ArtistPage, error)
	}

	resultStore interface {
		SaveItem(ctx context.Context, jobID int64, item entity.Item) error
		SavePerson(ctx context.Context, jobID int64, check entity.PersonCheck) error
	}
)

//go:generate mockgen -source=graph.go -destination=mocks/graph_mock.go -package=mocks

type graphService struct {
	source  soundCloudClient
	runtime *search.Runtime
	store   resultStore
}

func NewGraphService(source soundCloudClient, runtime *search.Runtime, store resultStore) *graphService {
	return &graphService{
		source:  source,
		runtime: runtime,
		store:   store,
	}
}

func Supports(source soundCloudClient) bool {
	_, ok := source.(graphSoundCloudClient)
	return ok
}
