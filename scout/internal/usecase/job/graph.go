package job

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	"github.com/Soless1/SoundScout/scout/internal/usecase/contact"
	"golang.org/x/sync/errgroup"
)

func (s *jobService) runGraph(ctx context.Context, job entity.Job) error {
	source, ok := s.source.(graphSoundCloudClient)
	if !ok {
		return errors.New("SoundCloud source does not support graph traversal")
	}
	group, child := errgroup.WithContext(ctx)
	queue := make(chan entity.PersonCandidate)
	var checked sync.Map
	group.Go(func() error {
		defer close(queue)
		producerCtx, cancel := context.WithCancel(child)
		defer cancel()
		err := s.produceGraph(s.observedContext(producerCtx, job.ID, 0), job, source, queue)
		if errors.Is(err, entity.ErrLimitReached) {
			return nil
		}
		return err
	})
	for range cap(s.slots) {
		group.Go(func() error {
			for candidate := range queue {
				if err := s.checkPerson(child, job, candidate, &checked); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return group.Wait()
}

func (s *jobService) produceGraph(ctx context.Context, job entity.Job, source graphSoundCloudClient, queue chan<- entity.PersonCandidate) error {
	people := make(map[string]struct{})
	identities := make(map[string]struct{})
	queued := 0
	enqueue := func(artist entity.Artist, kind, address string) error {
		if !httpsURL(artist.ProfileURL) {
			return errors.New("invalid SoundCloud profile in graph")
		}
		key := strings.TrimSuffix(artist.ProfileURL, "/")
		if _, exists := people[key]; exists {
			return nil
		}
		if artist.SoundCloudID != "" {
			if _, exists := identities[artist.SoundCloudID]; exists {
				return nil
			}
			identities[artist.SoundCloudID] = struct{}{}
		}
		people[key] = struct{}{}
		select {
		case queue <- entity.PersonCandidate{
			Artist:     artist,
			OriginKind: kind,
			OriginURL:  address,
		}:
			queued++
			if job.ProfileLimit > 0 && queued >= job.ProfileLimit {
				return entity.ErrLimitReached
			}
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	seeds, err := selectSeeds(ctx, job, source)
	if err != nil {
		return err
	}
	for _, seed := range seeds {
		if err = enqueue(seed.Artist, seed.OriginKind, seed.OriginURL); err != nil {
			return err
		}
	}
	for _, seed := range seeds {
		if err = s.expandSeed(ctx, job, source, seed.Artist, enqueue); err != nil {
			return err
		}
	}
	return nil
}

func selectSeeds(ctx context.Context, job entity.Job, source graphSoundCloudClient) ([]entity.PersonCandidate, error) {
	seeds := []entity.PersonCandidate{}
	limit := job.SeedArtistLimit
	if job.ProfileLimit > 0 && job.ProfileLimit < limit {
		limit = job.ProfileLimit
	}
	seen := make(map[string]struct{})
	for _, tag := range job.Tags {
		cursor := ""
		cursors := make(map[string]struct{})
		for {
			page, err := source.SearchArtists(ctx, tag, cursor)
			if err != nil {
				return nil, err
			}
			for _, seed := range page.Artists {
				key := strings.TrimSuffix(seed.ProfileURL, "/")
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				seeds = append(seeds, entity.PersonCandidate{
					Artist:     seed,
					OriginKind: "search",
					OriginURL:  "https://soundcloud.com/search/people?" + url.Values{"q": {tag}}.Encode(),
				})
				if len(seeds) >= limit {
					closeGraphCursor(source, page.Next)
					return seeds, nil
				}
			}
			if page.Next == "" {
				break
			}
			if err = advanceCursor(page.Next, cursors); err != nil {
				return nil, err
			}
			cursor = page.Next
		}
	}
	return seeds, nil
}

func (s *jobService) expandSeed(ctx context.Context, job entity.Job, source graphSoundCloudClient, seed entity.Artist, enqueue func(entity.Artist, string, string) error) error {
	cursor := ""
	cursors := make(map[string]struct{})
	tracks := make(map[string]struct{})
	for len(tracks) < job.TracksPerArtist {
		page, err := source.ArtistTracks(ctx, seed, cursor)
		if err != nil {
			return err
		}
		for _, track := range page.Tracks {
			if _, exists := tracks[track.SoundCloudID]; exists {
				continue
			}
			if track.SoundCloudID == "" {
				return errors.New("graph track has no SoundCloud ID")
			}
			tracks[track.SoundCloudID] = struct{}{}
			item := entity.Item{
				SoundCloudTrackID: track.SoundCloudID,
				Outcome:           entity.OutcomeMatched,
				Track:             track,
				Artist:            track.Artist,
			}
			if err = s.saveItem(ctx, job.ID, item); err != nil && !errors.Is(err, entity.ErrItemExists) {
				return err
			}
			s.emit(ctx, job.ID, 0, "track_processed", "track", track.SoundCloudID, nil)
			if err = walkPeople(ctx, func(c string) (port.ArtistPage, error) {
				return source.Commenters(ctx, track, c)
			}, func(a entity.Artist) error {
				return enqueue(a, "comment", track.URL)
			}); err != nil {
				return err
			}
			if len(tracks) >= job.TracksPerArtist {
				closeGraphCursor(source, page.Next)
				break
			}
		}
		if page.Next == "" {
			break
		}
		if err = advanceCursor(page.Next, cursors); err != nil {
			return err
		}
		cursor = page.Next
	}
	return walkPeople(ctx, func(c string) (port.ArtistPage, error) {
		return source.Followers(ctx, seed, c)
	}, func(a entity.Artist) error {
		return enqueue(a, "follower", seed.ProfileURL)
	})
}

func walkPeople(ctx context.Context, load func(string) (port.ArtistPage, error), visit func(entity.Artist) error) error {
	cursor := ""
	seen := make(map[string]struct{})
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		page, err := load(cursor)
		if err != nil {
			return err
		}
		for _, artist := range page.Artists {
			if err = visit(artist); err != nil {
				return err
			}
		}
		if page.Next == "" {
			return nil
		}
		if err = advanceCursor(page.Next, seen); err != nil {
			return err
		}
		cursor = page.Next
	}
}

func advanceCursor(next string, seen map[string]struct{}) error {
	if _, exists := seen[next]; exists {
		return errors.New("SoundCloud returned a repeated graph cursor")
	}
	seen[next] = struct{}{}
	return nil
}

func (s *jobService) checkPerson(ctx context.Context, job entity.Job, candidate entity.PersonCandidate, checked *sync.Map) error {
	var worker uint8
	select {
	case worker = <-s.slots:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() {
		s.slots <- worker
	}()
	ctx = s.observedContext(ctx, job.ID, worker)
	profile, err := s.source.Profile(ctx, candidate.Artist)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, entity.ErrSourceAccess) {
		return err
	}
	check := entity.PersonCheck{
		Candidate: candidate,
		Profile:   profile,
	}
	if err != nil {
		check.Profile = candidate.Artist
		check.ErrorMessage = err.Error()
	}
	if !httpsURL(check.Profile.ProfileURL) || strings.TrimSpace(check.Profile.Alias) == "" {
		return fmt.Errorf("incomplete graph profile: %s", candidate.Artist.ProfileURL)
	}
	if check.Profile.SoundCloudID == "" {
		check.Profile.SoundCloudID = check.Profile.ProfileURL
	}
	if _, exists := checked.LoadOrStore(check.Profile.SoundCloudID, struct{}{}); exists {
		return nil
	}
	if err == nil {
		check.Contacts, err = s.personContacts(ctx, job, profile)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, entity.ErrSourceAccess) {
			return err
		}
		if err != nil {
			check.ErrorMessage = err.Error()
		}
	}
	err = s.transactor.WithTx(ctx, func(tx context.Context) error {
		current, loadErr := s.jobRepository.GetJobForUpdate(tx, job.ID)
		if loadErr != nil {
			return loadErr
		}
		if current.Status != entity.JobStatusRunning {
			return entity.ErrInvalidStatus
		}
		return s.catalogRepository.SavePerson(tx, job.ID, check)
	})
	if err != nil {
		return err
	}
	s.emit(ctx, job.ID, worker, "profile_processed", "artist", check.Profile.SoundCloudID, nil)
	if check.ErrorMessage == "" {
		s.emit(ctx, job.ID, worker, "artist_found", "artist", check.Profile.SoundCloudID, nil)
	}
	for range check.Contacts {
		s.emit(ctx, job.ID, worker, "contact_found", "artist", check.Profile.SoundCloudID, nil)
	}
	return nil
}

func (s *jobService) personContacts(ctx context.Context, job entity.Job, profile entity.Artist) ([]entity.Contact, error) {
	contacts := contact.ExtractTelegram(profile)
	if !job.RequireTaggedTrack || len(contacts) == 0 {
		return contacts, nil
	}
	source, ok := s.source.(graphSoundCloudClient)
	if !ok {
		return nil, errors.New("SoundCloud source does not support track tag verification")
	}
	matched, err := hasTaggedTrack(ctx, source, profile, job.Tags)
	if err != nil || !matched {
		return nil, err
	}
	return contacts, nil
}

func hasTaggedTrack(ctx context.Context, source graphSoundCloudClient, profile entity.Artist, tags []string) (bool, error) {
	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	cursor := ""
	seen := make(map[string]struct{})
	for {
		if err := scanCtx.Err(); err != nil {
			return false, err
		}
		page, err := source.ArtistTracks(scanCtx, profile, cursor)
		if err != nil {
			return false, err
		}
		for _, track := range page.Tracks {
			if sameArtist(profile, track.Artist) && matchesAny(normalizeTags(track.Tags), tags) {
				closeGraphCursor(source, page.Next)
				return true, nil
			}
		}
		if page.Next == "" {
			return false, nil
		}
		if err = advanceCursor(page.Next, seen); err != nil {
			closeGraphCursor(source, page.Next)
			return false, err
		}
		cursor = page.Next
	}
}

func sameArtist(profile, owner entity.Artist) bool {
	if profile.SoundCloudID != "" && owner.SoundCloudID != "" {
		return profile.SoundCloudID == owner.SoundCloudID
	}
	return httpsURL(owner.ProfileURL) && strings.TrimSuffix(profile.ProfileURL, "/") == strings.TrimSuffix(owner.ProfileURL, "/")
}

func closeGraphCursor(source graphSoundCloudClient, cursor string) {
	if closer, ok := source.(interface {
		CloseCursor(string)
	}); ok && cursor != "" {
		closer.CloseCursor(cursor)
	}
}
