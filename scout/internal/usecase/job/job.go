package job

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"go.uber.org/zap"
)

type (
	jobRepository interface {
		CreateJob(ctx context.Context, limit int) (int64, error)
		ConfigureGraph(ctx context.Context, id int64, n int, m int, profileLimit int, requireTaggedTrack bool) error
		AddJobTag(ctx context.Context, jobID int64, tagID int64) error
		GetJob(ctx context.Context, id int64) (entity.Job, error)
		GetJobForUpdate(ctx context.Context, id int64) (entity.Job, error)
		ListJobs(ctx context.Context, filter entity.JobFilter) ([]entity.Job, int64, error)
		StartJob(ctx context.Context, id int64) error
		CancelJob(ctx context.Context, id int64) error
		FinishJob(ctx context.Context, id int64, status entity.JobStatus, reason string, message string) error
		RecoverJobs(ctx context.Context) error
		CountItems(ctx context.Context, id int64) (int64, error)
		ItemExists(ctx context.Context, id int64, sourceID string) (bool, error)
		SaveItem(ctx context.Context, id int64, trackID int64, item entity.Item) error
	}

	catalogRepository interface {
		UpsertTag(ctx context.Context, tag string) (int64, error)
		SaveMatch(ctx context.Context, item entity.Item) (int64, error)
		SavePerson(ctx context.Context, jobID int64, check entity.PersonCheck) error
	}

	transactor interface {
		WithTx(ctx context.Context, f func(context.Context) error) error
	}

	soundCloudClient interface {
		Search(ctx context.Context, tag string, cursor string) (port.SearchPage, error)
		Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
	}

	graphSoundCloudClient interface {
		soundCloudClient
		SearchArtists(ctx context.Context, tag string, cursor string) (port.ArtistPage, error)
		ArtistTracks(ctx context.Context, artist entity.Artist, cursor string) (port.SearchPage, error)
		Commenters(ctx context.Context, track entity.Track, cursor string) (port.ArtistPage, error)
		Followers(ctx context.Context, artist entity.Artist, cursor string) (port.ArtistPage, error)
	}

	eventPublisher interface {
		Publish(ctx context.Context, event entity.Event) error
	}
)

//go:generate mockgen -source=job.go -destination=mocks/job_mock.go -package=mocks

type jobService struct {
	jobRepository     jobRepository
	catalogRepository catalogRepository
	transactor        transactor
	source            soundCloudClient
	publisher         eventPublisher
	logger            *zap.Logger
	mu                sync.Mutex
	active            map[int64]context.CancelFunc
	stopping          bool
	wait              sync.WaitGroup
	slots             chan uint8
}

func NewJobService(
	jobRepository jobRepository,
	catalogRepository catalogRepository,
	transactor transactor,
	source soundCloudClient,
	publisher eventPublisher,
	logger *zap.Logger,
	workers int,
) *jobService {
	s := &jobService{
		jobRepository:     jobRepository,
		catalogRepository: catalogRepository,
		transactor:        transactor,
		source:            source,
		publisher:         publisher,
		logger:            logger,
		active:            make(map[int64]context.CancelFunc),
		slots:             make(chan uint8, workers),
	}
	for i := 0; i < workers; i++ {
		s.slots <- uint8(i + 1)
	}
	return s
}

func (s *jobService) CreateJob(ctx context.Context, tags []string, limit int) (entity.Job, error) {
	return s.createJob(ctx, tags, limit, 0, 0, 0, false)
}

func (s *jobService) CreateGraphJob(ctx context.Context, tags []string, n, m, profileLimit int, requireTaggedTrack bool) (entity.Job, error) {
	if n < 1 || n > 100 || m < 1 || m > 20 || profileLimit < 0 || profileLimit > entity.MaxProfileLimit {
		return entity.Job{}, entity.ErrInvalidInput
	}
	if _, ok := s.source.(graphSoundCloudClient); !ok {
		return entity.Job{}, entity.ErrSourceAccess
	}
	return s.createJob(ctx, tags, entity.MaxTrackLimit, n, m, profileLimit, requireTaggedTrack)
}

func (s *jobService) createJob(ctx context.Context, tags []string, limit, n, m, profileLimit int, requireTaggedTrack bool) (entity.Job, error) {
	tags = normalizeTags(tags)
	if len(tags) == 0 || len(tags) > entity.MaxTags || limit < 1 || limit > entity.MaxTrackLimit {
		return entity.Job{}, fmt.Errorf("%w: требуется 1–10 тегов и лимит от 1 до 1000", entity.ErrInvalidInput)
	}
	var id int64
	err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		var err error
		id, err = s.jobRepository.CreateJob(ctx, limit)
		if err != nil {
			return err
		}
		if n > 0 {
			if err = s.jobRepository.ConfigureGraph(ctx, id, n, m, profileLimit, requireTaggedTrack); err != nil {
				return err
			}
		}
		for _, tag := range tags {
			tagID, err := s.catalogRepository.UpsertTag(ctx, tag)
			if err != nil {
				return err
			}
			if err := s.jobRepository.AddJobTag(ctx, id, tagID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return entity.Job{}, err
	}
	return s.jobRepository.GetJob(ctx, id)
}

func (s *jobService) StartJob(ctx context.Context, id int64) (entity.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopping {
		return entity.Job{}, entity.ErrInvalidStatus
	}
	launch := false
	err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		job, err := s.jobRepository.GetJobForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if job.Status == entity.JobStatusRunning {
			return nil
		}
		if job.Status != entity.JobStatusCreated {
			return entity.ErrInvalidStatus
		}
		launch = true
		return s.jobRepository.StartJob(ctx, id)
	})
	if err != nil {
		return entity.Job{}, err
	}
	if launch {
		jobCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		s.active[id] = cancel
		s.wait.Add(1)
		go func() {
			defer s.wait.Done()
			defer cancel()
			defer func() {
				s.mu.Lock()
				delete(s.active, id)
				s.mu.Unlock()
			}()
			s.run(jobCtx, id)
		}()
	}
	return s.jobRepository.GetJob(ctx, id)
}

func (s *jobService) CancelJob(ctx context.Context, id int64) (entity.Job, error) {
	err := s.transactor.WithTx(ctx, func(ctx context.Context) error {
		job, err := s.jobRepository.GetJobForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if job.Status == entity.JobStatusCancelled {
			return nil
		}
		if job.Status != entity.JobStatusCreated && job.Status != entity.JobStatusRunning {
			return entity.ErrInvalidStatus
		}
		return s.jobRepository.CancelJob(ctx, id)
	})
	if err != nil {
		return entity.Job{}, err
	}
	s.mu.Lock()
	if cancel, ok := s.active[id]; ok {
		cancel()
	}
	s.mu.Unlock()
	return s.jobRepository.GetJob(ctx, id)
}

func (s *jobService) GetJob(ctx context.Context, id int64) (entity.Job, error) {
	return s.jobRepository.GetJob(ctx, id)
}

func (s *jobService) ListJobs(ctx context.Context, filter entity.JobFilter) ([]entity.Job, int64, error) {
	return s.jobRepository.ListJobs(ctx, filter)
}

func (s *jobService) RecoverJobs(ctx context.Context) error {
	return s.jobRepository.RecoverJobs(ctx)
}

func (s *jobService) Stop(ctx context.Context) error {
	s.mu.Lock()
	s.stopping = true
	for _, cancel := range s.active {
		cancel()
	}
	s.mu.Unlock()
	done := make(chan struct{})
	go func() {
		s.wait.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *jobService) saveItem(ctx context.Context, jobID int64, item entity.Item) error {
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

func normalizeTags(tags []string) []string {
	result := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "#")))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}
	sort.Strings(result)
	return result
}

func (s *jobService) finish(id int64, runErr error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	job, err := s.jobRepository.GetJob(ctx, id)
	if err != nil {
		s.logger.Error("load finishing job", zap.Int64("job_id", id), zap.Error(err))
		return
	}
	status, reason, message := entity.JobStatusCompleted, "exhausted", ""
	trackLimitReached := job.CrawlMode != entity.CrawlGraph && job.ProcessedTracks >= int64(job.TrackLimit)
	profileLimitReached := job.CrawlMode == entity.CrawlGraph && job.ProfileLimit > 0 && job.ProcessedProfiles >= int64(job.ProfileLimit)
	if trackLimitReached || profileLimitReached {
		reason = "limit_reached"
	}
	if errors.Is(runErr, context.Canceled) || errors.Is(runErr, entity.ErrInvalidStatus) {
		status, reason = entity.JobStatusCancelled, ""
	} else if runErr != nil && !errors.Is(runErr, entity.ErrLimitReached) {
		status, reason, message = entity.JobStatusFailed, "", runErr.Error()
	}
	if err := s.jobRepository.FinishJob(ctx, id, status, reason, message); err != nil {
		s.logger.Error("finish crawler job", zap.Int64("job_id", id), zap.Error(err))
		return
	}
	s.emit(ctx, id, 0, "job_finished", "job", "", nil)
}
