package statistics

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type (
	jobRepository interface {
		GetJob(ctx context.Context, id int64) (entity.Job, error)
	}

	analyticsRepository interface {
		GetAnalytics(ctx context.Context, job entity.Job) (entity.Analytics, error)
	}
)

type statisticsService struct {
	jobRepository       jobRepository
	analyticsRepository analyticsRepository
	logger              *zap.Logger
}

func NewStatisticsService(jobRepository jobRepository, analyticsRepository analyticsRepository, logger *zap.Logger) *statisticsService {
	return &statisticsService{
		jobRepository:       jobRepository,
		analyticsRepository: analyticsRepository,
		logger:              logger,
	}
}

func (s *statisticsService) GetStatistics(ctx context.Context, id int64) (entity.Job, entity.Analytics, error) {
	job, err := s.jobRepository.GetJob(ctx, id)
	if err != nil {
		return job, entity.Analytics{}, err
	}
	analytics, err := s.analyticsRepository.GetAnalytics(ctx, job)
	if err != nil {
		s.logger.Warn("analytics temporarily unavailable", zap.Int64("job_id", id), zap.Error(err))
		analytics = entity.Analytics{
			Intervals: []entity.Interval{},
			Errors:    []entity.RequestError{},
		}
	}
	return job, analytics, nil
}
