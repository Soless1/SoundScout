package catalog

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

type (
	catalogRepository interface {
		ListArtists(ctx context.Context, filter entity.ResultFilter) ([]entity.Artist, int64, error)
		ListTracks(ctx context.Context, filter entity.ResultFilter) ([]entity.Track, int64, error)
		ListContacts(ctx context.Context, filter entity.ResultFilter) ([]entity.Contact, int64, error)
	}

	jobRepository interface {
		GetJob(ctx context.Context, id int64) (entity.Job, error)
	}
)

type catalogService struct {
	catalogRepository catalogRepository
	jobRepository     jobRepository
}

func NewCatalogService(catalogRepository catalogRepository, jobRepository jobRepository) *catalogService {
	return &catalogService{
		catalogRepository: catalogRepository,
		jobRepository:     jobRepository,
	}
}

func (s *catalogService) ListArtists(ctx context.Context, filter entity.ResultFilter) ([]entity.Artist, int64, error) {
	if _, err := s.jobRepository.GetJob(ctx, filter.JobID); err != nil {
		return nil, 0, err
	}
	return s.catalogRepository.ListArtists(ctx, filter)
}

func (s *catalogService) ListTracks(ctx context.Context, filter entity.ResultFilter) ([]entity.Track, int64, error) {
	if _, err := s.jobRepository.GetJob(ctx, filter.JobID); err != nil {
		return nil, 0, err
	}
	return s.catalogRepository.ListTracks(ctx, filter)
}

func (s *catalogService) ListContacts(ctx context.Context, filter entity.ResultFilter) ([]entity.Contact, int64, error) {
	if _, err := s.jobRepository.GetJob(ctx, filter.JobID); err != nil {
		return nil, 0, err
	}
	return s.catalogRepository.ListContacts(ctx, filter)
}
