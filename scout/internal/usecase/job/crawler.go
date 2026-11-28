package job

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/usecase/contact"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

func (s *jobService) run(ctx context.Context, id int64) {
	job, err := s.jobRepository.GetJob(ctx, id)
	if err != nil {
		s.finish(id, err)
		return
	}
	if job.CrawlMode == entity.CrawlGraph {
		s.emit(ctx, id, 0, "job_started", "job", "", nil)
		s.finish(id, s.runGraph(ctx, job))
		return
	}
	s.emit(ctx, id, 0, "job_started", "job", "", nil)
	group, groupCtx := errgroup.WithContext(ctx)
	queue := make(chan entity.Track)
	group.Go(func() error {
		defer close(queue)
		return s.produce(s.observedContext(groupCtx, id, 0), job, queue)
	})
	for i := 0; i < cap(s.slots); i++ {
		group.Go(func() error {
			for track := range queue {
				if processErr := s.processWithSlot(groupCtx, job, track); processErr != nil {
					return processErr
				}
			}
			return nil
		})
	}
	err = group.Wait()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	s.finish(id, err)
}

func (s *jobService) produce(ctx context.Context, job entity.Job, queue chan<- entity.Track) error {
	seen := make(map[string]struct{}, job.TrackLimit)
	for _, tag := range job.Tags {
		cursor := ""
		cursors := make(map[string]struct{})
		for {
			page, err := s.source.Search(ctx, tag, cursor)
			if err != nil {
				return err
			}
			for _, track := range page.Tracks {
				if track.SoundCloudID == "" {
					s.logger.Warn("skip track without SoundCloud ID", zap.Int64("job_id", job.ID))
					continue
				}
				if _, exists := seen[track.SoundCloudID]; exists {
					continue
				}
				seen[track.SoundCloudID] = struct{}{}
				select {
				case queue <- track:
				case <-ctx.Done():
					return ctx.Err()
				}
				if len(seen) >= job.TrackLimit {
					return nil
				}
			}
			if page.Next == "" {
				break
			}
			if _, exists := cursors[page.Next]; exists {
				return errors.New("SoundCloud returned a repeated pagination cursor")
			}
			cursors[page.Next] = struct{}{}
			cursor = page.Next
		}
	}
	return nil
}

func (s *jobService) processWithSlot(ctx context.Context, job entity.Job, track entity.Track) error {
	var workerID uint8
	select {
	case workerID = <-s.slots:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() {
		s.slots <- workerID
	}()
	ctx = s.observedContext(ctx, job.ID, workerID)
	item, err := s.prepareItem(ctx, job, track)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	err = s.saveItem(ctx, job.ID, item)
	if errors.Is(err, entity.ErrItemExists) {
		return nil
	}
	if err != nil {
		return err
	}
	s.emit(ctx, job.ID, workerID, "track_processed", "track", track.SoundCloudID, nil)
	if item.Outcome == entity.OutcomeMatched {
		s.emit(ctx, job.ID, workerID, "track_found", "track", track.SoundCloudID, nil)
		s.emit(ctx, job.ID, workerID, "artist_found", "artist", item.Artist.SoundCloudID, nil)
		for range item.Contacts {
			s.emit(ctx, job.ID, workerID, "contact_found", "artist", item.Artist.SoundCloudID, nil)
		}
	}
	return nil
}

func (s *jobService) prepareItem(ctx context.Context, job entity.Job, track entity.Track) (entity.Item, error) {
	track.Tags = normalizeTags(track.Tags)
	item := entity.Item{
		SoundCloudTrackID: track.SoundCloudID,
		Outcome:           entity.OutcomeNoMatch,
		Track:             track,
		Artist:            track.Artist,
	}
	if !matchesAny(track.Tags, job.Tags) {
		return item, nil
	}
	if strings.TrimSpace(track.Title) == "" || !httpsURL(track.URL) || strings.TrimSpace(track.Artist.SoundCloudID) == "" || strings.TrimSpace(track.Artist.Alias) == "" || !httpsURL(track.Artist.ProfileURL) {
		item.Outcome, item.ErrorMessage = entity.OutcomeFailed, "SoundCloud вернул неполные данные трека или исполнителя"
		return item, nil
	}
	profile, err := s.source.Profile(ctx, track.Artist)
	if err != nil {
		s.logger.Warn("artist profile unavailable", zap.String("artist_id", track.Artist.SoundCloudID), zap.Error(err))
		if errors.Is(err, entity.ErrSourceAccess) {
			return item, err
		}
	}
	if profile.SoundCloudID == track.Artist.SoundCloudID && strings.TrimSpace(profile.Alias) != "" && httpsURL(profile.ProfileURL) {
		item.Artist = profile
	}
	item.Outcome = entity.OutcomeMatched
	item.Contacts = contact.ExtractTelegram(item.Artist)
	return item, nil
}

func matchesAny(tags, wanted []string) bool {
	for _, tag := range tags {
		for _, selected := range wanted {
			if strings.EqualFold(tag, selected) {
				return true
			}
		}
	}
	return false
}

func httpsURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != "" && parsed.User == nil && !strings.ContainsAny(raw, " \t\r\n")
}
