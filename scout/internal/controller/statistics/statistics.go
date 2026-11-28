package statistics

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"go.uber.org/zap"
)

type (
	statisticsService interface {
		GetStatistics(ctx context.Context, id int64) (entity.Job, entity.Analytics, error)
	}
)

type statisticsServer struct {
	statisticsService statisticsService
	logger            *zap.Logger
}

func NewStatisticsServer(
	statisticsService statisticsService,
	logger *zap.Logger,
) *statisticsServer {
	return &statisticsServer{
		statisticsService: statisticsService,
		logger:            logger,
	}
}
