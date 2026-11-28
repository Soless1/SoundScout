package job

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type (
	jobService interface {
		CreateJob(ctx context.Context, tags []string, limit int) (entity.Job, error)
		CreateGraphJob(ctx context.Context, tags []string, n int, m int, profileLimit int, requireTaggedTrack bool) (entity.Job, error)
		GetJob(ctx context.Context, id int64) (entity.Job, error)
		ListJobs(ctx context.Context, filter entity.JobFilter) ([]entity.Job, int64, error)
		StartJob(ctx context.Context, id int64) (entity.Job, error)
		CancelJob(ctx context.Context, id int64) (entity.Job, error)
	}
)

type jobServer struct {
	jobService jobService
	logger     *zap.Logger
}

func NewJobServer(
	jobService jobService,
	logger *zap.Logger,
) *jobServer {
	return &jobServer{
		jobService: jobService,
		logger:     logger,
	}
}
