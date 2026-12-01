package top

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/search"
	"go.uber.org/zap"
)

type (
	soundCloudClient interface {
		Search(ctx context.Context, tag string, cursor string) (port.SearchPage, error)
		Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
	}

	resultStore interface {
		SaveItem(ctx context.Context, jobID int64, item entity.Item) error
	}
)

//go:generate mockgen -source=top.go -destination=mocks/top_mock.go -package=mocks

type topService struct {
	source  soundCloudClient
	runtime *search.Runtime
	store   resultStore
	logger  *zap.Logger
}

func NewTopService(source soundCloudClient, runtime *search.Runtime, store resultStore, logger *zap.Logger) *topService {
	return &topService{
		source:  source,
		runtime: runtime,
		store:   store,
		logger:  logger,
	}
}
