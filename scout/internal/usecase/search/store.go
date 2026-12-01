package search

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
)

type (
	jobRepository interface {
		GetJobForUpdate(ctx context.Context, id int64) (entity.Job, error)
		ItemExists(ctx context.Context, id int64, sourceID string) (bool, error)
		CountItems(ctx context.Context, id int64) (int64, error)
		SaveItem(ctx context.Context, id int64, trackID int64, item entity.Item) error
	}

	catalogRepository interface {
		SaveMatch(ctx context.Context, item entity.Item) (int64, error)
		SavePerson(ctx context.Context, jobID int64, check entity.PersonCheck) error
	}

	transactor interface {
		WithTx(ctx context.Context, f func(context.Context) error) error
	}
)

type resultStore struct {
	jobRepository     jobRepository
	catalogRepository catalogRepository
	transactor        transactor
}

func NewResultStore(jobs jobRepository, catalog catalogRepository, transaction transactor) *resultStore {
	return &resultStore{
		jobRepository:     jobs,
		catalogRepository: catalog,
		transactor:        transaction,
	}
}

func (s *resultStore) SaveItem(ctx context.Context, jobID int64, item entity.Item) error {
	return s.transactor.WithTx(ctx, func(ctx context.Context) error {
		job, err := s.jobRepository.GetJobForUpdate(ctx, jobID)
		if err != nil {
			return err
		}
		if job.Status != entity.JobStatusRunning {
			return entity.ErrInvalidStatus
		}
		exists, err := s.jobRepository.ItemExists(ctx, jobID, item.SoundCloudTrackID)
		if err != nil {
			return err
		}
		if exists {
			return entity.ErrItemExists
		}
		count, err := s.jobRepository.CountItems(ctx, jobID)
		if err != nil {
			return err
		}
		if job.CrawlMode != entity.CrawlGraph && count >= int64(job.TrackLimit) {
			return entity.ErrLimitReached
		}
		var trackID int64
		if item.Outcome == entity.OutcomeMatched {
			trackID, err = s.catalogRepository.SaveMatch(ctx, item)
			if err != nil {
				return err
			}
		}
		return s.jobRepository.SaveItem(ctx, jobID, trackID, item)
	})
}

func (s *resultStore) SavePerson(ctx context.Context, jobID int64, check entity.PersonCheck) error {
	return s.transactor.WithTx(ctx, func(tx context.Context) error {
		current, err := s.jobRepository.GetJobForUpdate(tx, jobID)
		if err != nil {
			return err
		}
		if current.Status != entity.JobStatusRunning {
			return entity.ErrInvalidStatus
		}
		return s.catalogRepository.SavePerson(tx, jobID, check)
	})
}
