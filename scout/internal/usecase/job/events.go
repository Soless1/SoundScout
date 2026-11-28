package job

import (
	"context"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *jobService) observedContext(ctx context.Context, jobID int64, workerID uint8) context.Context {
	return port.WithObserver(ctx, func(observation port.RequestObservation) {
		kind := "request_completed"
		if observation.Error != nil {
			kind = "request_failed"
		}
		s.emit(ctx, jobID, workerID, kind, "request", observation.EntityID, &observation)
	})
}

func (s *jobService) emit(ctx context.Context, jobID int64, workerID uint8, kind, entityType, sourceID string, observation *port.RequestObservation) {
	now := time.Now().UTC()
	event := entity.Event{
		ID:           uuid.NewString(),
		JobID:        uint64(jobID),
		WorkerID:     workerID,
		Type:         kind,
		EntityType:   entityType,
		SoundCloudID: sourceID,
		Timestamp:    now.Format("2006-01-02 15:04:05.000"),
	}
	if observation != nil {
		event.DurationMS = &observation.DurationMS
		if observation.StatusCode != 0 {
			event.HTTPStatus = &observation.StatusCode
		}
		if observation.Error != nil {
			message := observation.Error.Error()
			event.ErrorMessage = &message
		}
	}
	if err := s.publisher.Publish(ctx, event); err != nil {
		s.logger.Warn("enqueue crawler event", zap.Int64("job_id", jobID), zap.Error(err))
	}
}
