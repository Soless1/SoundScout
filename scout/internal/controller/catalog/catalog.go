package catalog

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type (
	catalogService interface {
		ListArtists(ctx context.Context, filter entity.ResultFilter) ([]entity.Artist, int64, error)
		ListTracks(ctx context.Context, filter entity.ResultFilter) ([]entity.Track, int64, error)
		ListContacts(ctx context.Context, filter entity.ResultFilter) ([]entity.Contact, int64, error)
	}
)

type catalogServer struct {
	catalogService catalogService
	logger         *zap.Logger
}

func NewCatalogServer(
	catalogService catalogService,
	logger *zap.Logger,
) *catalogServer {
	return &catalogServer{
		catalogService: catalogService,
		logger:         logger,
	}
}
