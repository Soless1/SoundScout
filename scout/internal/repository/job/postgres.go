package job

import (
	"context"
	"errors"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/repository/job/sqlc"
	"github.com/Soless1/SoundScout/scout/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	queries *sqlc.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *postgresRepository {
	return &postgresRepository{
		queries: sqlc.New(pool),
	}
}

func (r *postgresRepository) getQueries(ctx context.Context) *sqlc.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return r.queries.WithTx(tx)
	}
	return r.queries
}

func (r *postgresRepository) CreateJob(ctx context.Context, limit int) (int64, error) {
	return r.getQueries(ctx).CreateJob(ctx, int32(limit))
}

func (r *postgresRepository) AddJobTag(ctx context.Context, jobID, tagID int64) error {
	return r.getQueries(ctx).AddJobTag(ctx, sqlc.AddJobTagParams{
		JobID: jobID,
		TagID: tagID,
	})
}

func (r *postgresRepository) GetJob(ctx context.Context, id int64) (entity.Job, error) {
	row, err := r.getQueries(ctx).GetJob(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Job{}, entity.ErrJobNotFound
	}
	if err != nil {
		return entity.Job{}, err
	}
	return toJob(row), nil
}

func (r *postgresRepository) GetJobForUpdate(ctx context.Context, id int64) (entity.Job, error) {
	row, err := r.getQueries(ctx).GetJobForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Job{}, entity.ErrJobNotFound
	}
	if err != nil {
		return entity.Job{}, err
	}
	return entity.Job{
		ID:              row.JobID,
		Status:          entity.JobStatus(row.StatusCode),
		TrackLimit:      int(row.TrackLimit),
		CrawlMode:       row.CrawlMode,
		SeedArtistLimit: int(row.SeedArtistLimit),
		TracksPerArtist: int(row.TracksPerArtist),
		ProfileLimit:    int(row.ProfileLimit),
	}, nil
}

func (r *postgresRepository) ListJobs(ctx context.Context, f entity.JobFilter) ([]entity.Job, int64, error) {
	queries := r.getQueries(ctx)
	rows, err := queries.ListJobs(ctx, sqlc.ListJobsParams{
		Status:     string(f.Status),
		Tag:        f.Tag,
		PageSize:   int32(f.Size),
		PageOffset: int32((f.Page - 1) * f.Size),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := queries.CountJobs(ctx, sqlc.CountJobsParams{
		Status: string(f.Status),
		Tag:    f.Tag,
	})
	if err != nil {
		return nil, 0, err
	}
	jobs := make([]entity.Job, 0, len(rows))
	for _, row := range rows {
		jobs = append(jobs, toJob(sqlc.GetJobRow(row)))
	}
	return jobs, total, nil
}

func (r *postgresRepository) StartJob(ctx context.Context, id int64) error {
	return r.getQueries(ctx).StartJob(ctx, id)
}

func (r *postgresRepository) CancelJob(ctx context.Context, id int64) error {
	return r.getQueries(ctx).CancelJob(ctx, id)
}

func (r *postgresRepository) FinishJob(ctx context.Context, id int64, status entity.JobStatus, reason, message string) error {
	return r.getQueries(ctx).FinishJob(ctx, sqlc.FinishJobParams{
		JobID:        id,
		Status:       string(status),
		Reason:       reason,
		ErrorMessage: message,
	})
}

func (r *postgresRepository) RecoverJobs(ctx context.Context) error {
	return r.getQueries(ctx).RecoverJobs(ctx)
}

func (r *postgresRepository) CountItems(ctx context.Context, id int64) (int64, error) {
	return r.getQueries(ctx).CountItems(ctx, id)
}

func (r *postgresRepository) ItemExists(ctx context.Context, id int64, sourceID string) (bool, error) {
	return r.getQueries(ctx).ItemExists(ctx, sqlc.ItemExistsParams{
		JobID:             id,
		SoundcloudTrackID: sourceID,
	})
}

func (r *postgresRepository) SaveItem(ctx context.Context, id, trackID int64, item entity.Item) error {
	return r.getQueries(ctx).SaveItem(ctx, sqlc.SaveItemParams{
		JobID:             id,
		SoundcloudTrackID: item.SoundCloudTrackID,
		Outcome:           string(item.Outcome),
		TrackID: pgtype.Int8{
			Int64: trackID,
			Valid: trackID != 0,
		},
		ErrorMessage: pgtype.Text{
			String: item.ErrorMessage,
			Valid:  item.ErrorMessage != "",
		},
	})
}

func toJob(row sqlc.GetJobRow) entity.Job {
	return entity.Job{
		CrawlMode:         row.CrawlMode,
		SeedArtistLimit:   int(row.SeedArtistLimit),
		TracksPerArtist:   int(row.TracksPerArtist),
		ProfileLimit:      int(row.ProfileLimit),
		ProcessedProfiles: row.SProcessedProfiles,
		FailedProfiles:    row.SFailedProfiles,
		ID:                row.JobID,
		Status:            entity.JobStatus(row.StatusCode),
		Tags:              row.Tags,
		TrackLimit:        int(row.TrackLimit),
		CreatedAt:         row.CreatedAt.Time,
		StartedAt:         optionalTime(row.StartedAt),
		FinishedAt:        optionalTime(row.FinishedAt),
		CompletionReason:  row.CompletionReason.String,
		ErrorMessage:      row.ErrorMessage.String,
		ProcessedTracks:   row.SProcessedTracks,
		MatchedTracks:     row.SMatchedTracks,
		FoundArtists:      row.SFoundArtists,
		FoundContacts:     row.SFoundContacts,
	}
}

func optionalTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func (r *postgresRepository) ConfigureGraph(ctx context.Context, id int64, n, m, profileLimit int) error {
	return r.getQueries(ctx).ConfigureGraph(ctx, sqlc.ConfigureGraphParams{
		JobID:           id,
		SeedArtistLimit: int32(n),
		TracksPerArtist: int32(m),
		ProfileLimit:    int32(profileLimit),
	})
}
