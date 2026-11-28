package catalog

import (
	"context"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/repository/catalog/sqlc"
	"github.com/Soless1/SoundScout/scout/internal/repository/transactor"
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

func (r *postgresRepository) UpsertTag(ctx context.Context, tag string) (int64, error) {
	return r.getQueries(ctx).UpsertTag(ctx, tag)
}

func (r *postgresRepository) SaveMatch(ctx context.Context, item entity.Item) (int64, error) {
	queries := r.getQueries(ctx)
	artistID, err := queries.UpsertArtist(ctx, sqlc.UpsertArtistParams{
		SoundcloudID:   item.Artist.SoundCloudID,
		Alias:          item.Artist.Alias,
		ProfileUrl:     item.Artist.ProfileURL,
		FollowersCount: toNullableInt(item.Artist.FollowersCount),
	})
	if err != nil {
		return 0, err
	}
	trackID, err := queries.UpsertTrack(ctx, sqlc.UpsertTrackParams{
		SoundcloudID: item.Track.SoundCloudID,
		ArtistID:     artistID,
		Title:        item.Track.Title,
		TrackUrl:     item.Track.URL,
	})
	if err != nil {
		return 0, err
	}
	if err := queries.DeleteTrackTags(ctx, trackID); err != nil {
		return 0, err
	}
	for _, tag := range item.Track.Tags {
		tagID, err := queries.UpsertTag(ctx, tag)
		if err != nil {
			return 0, err
		}
		if err := queries.AddTrackTag(ctx, sqlc.AddTrackTagParams{
			TrackID: trackID,
			TagID:   tagID,
		}); err != nil {
			return 0, err
		}
	}
	for _, contact := range item.Contacts {
		if _, err := queries.UpsertContact(ctx, sqlc.UpsertContactParams{
			ArtistID:     artistID,
			CanonicalUrl: contact.URL,
			SourceUrl:    contact.SourceURL,
		}); err != nil {
			return 0, err
		}
	}
	return trackID, nil
}

func (r *postgresRepository) ListArtists(ctx context.Context, f entity.ResultFilter) ([]entity.Artist, int64, error) {
	params := sqlc.ListArtistsParams{
		JobID:        f.JobID,
		Tag:          f.Tag,
		PageSize:     int32(f.Size),
		PageOffset:   int32((f.Page - 1) * f.Size),
		MinFollowers: toNullableInt(f.MinFollowers),
		MaxFollowers: toNullableInt(f.MaxFollowers),
		SortOrder:    f.Sort,
	}
	if f.HasContact != nil {
		params.HasContact = pgtype.Bool{
			Bool:  *f.HasContact,
			Valid: true,
		}
	}
	rows, err := r.getQueries(ctx).ListArtists(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if len(rows) == 0 && f.Page > 1 {
		params.PageOffset, params.PageSize = 0, 1
		first, err := r.getQueries(ctx).ListArtists(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]entity.Artist, 0, len(rows))
	for _, row := range rows {
		total = row.Total
		items = append(items, entity.Artist{
			ID:             row.ArtistID,
			SoundCloudID:   row.SoundcloudID,
			Alias:          row.Alias,
			ProfileURL:     row.ProfileUrl,
			Tags:           row.Tags,
			TrackCount:     row.TrackCount,
			HasContact:     row.HasContact,
			FollowersCount: fromNullableInt(row.FollowersCount),
			OriginKind:     row.OriginKind,
			OriginURL:      row.OriginUrl,
		})
	}
	return items, total, nil
}

func (r *postgresRepository) ListTracks(ctx context.Context, f entity.ResultFilter) ([]entity.Track, int64, error) {
	queries := r.getQueries(ctx)
	exists, err := queries.ArtistInJob(ctx, sqlc.ArtistInJobParams{
		JobID:    f.JobID,
		ArtistID: f.ArtistID,
	})
	if err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, entity.ErrArtistNotFound
	}
	params := sqlc.ListTracksParams{
		JobID:      f.JobID,
		ArtistID:   f.ArtistID,
		Tag:        f.Tag,
		PageSize:   int32(f.Size),
		PageOffset: int32((f.Page - 1) * f.Size),
	}
	rows, err := queries.ListTracks(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if len(rows) == 0 && f.Page > 1 {
		params.PageOffset, params.PageSize = 0, 1
		first, err := queries.ListTracks(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]entity.Track, 0, len(rows))
	for _, row := range rows {
		total = row.Total
		items = append(items, entity.Track{
			ID:           row.TrackID,
			SoundCloudID: row.SoundcloudID,
			ArtistID:     row.ArtistID,
			Title:        row.Title,
			URL:          row.TrackUrl,
			Tags:         row.Tags,
		})
	}
	return items, total, nil
}

func (r *postgresRepository) ListContacts(ctx context.Context, f entity.ResultFilter) ([]entity.Contact, int64, error) {
	params := sqlc.ListContactsParams{
		JobID:        f.JobID,
		Tag:          f.Tag,
		PageSize:     int32(f.Size),
		PageOffset:   int32((f.Page - 1) * f.Size),
		MinFollowers: toNullableInt(f.MinFollowers),
		MaxFollowers: toNullableInt(f.MaxFollowers),
		SortOrder:    f.Sort,
	}
	rows, err := r.getQueries(ctx).ListContacts(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if len(rows) == 0 && f.Page > 1 {
		params.PageOffset, params.PageSize = 0, 1
		first, err := r.getQueries(ctx).ListContacts(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]entity.Contact, 0, len(rows))
	for _, row := range rows {
		total = row.Total
		items = append(items, entity.Contact{
			ID:             row.ContactID,
			ArtistID:       row.ArtistID,
			Alias:          row.Alias,
			URL:            row.CanonicalUrl,
			SourceURL:      row.SourceUrl,
			DiscoveredAt:   row.DiscoveredAt.Time,
			Tags:           row.Tags,
			FollowersCount: fromNullableInt(row.FollowersCount),
		})
	}
	return items, total, nil
}

func toNullableInt(value *int64) pgtype.Int8 {
	if value == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{
		Int64: *value,
		Valid: true,
	}
}

func fromNullableInt(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func (r *postgresRepository) SavePerson(ctx context.Context, jobID int64, check entity.PersonCheck) error {
	queries := r.getQueries(ctx)
	artist := check.Profile
	id, err := queries.UpsertArtist(ctx, sqlc.UpsertArtistParams{
		SoundcloudID:   artist.SoundCloudID,
		Alias:          artist.Alias,
		ProfileUrl:     artist.ProfileURL,
		FollowersCount: toNullableInt(artist.FollowersCount),
	})
	if err != nil {
		return err
	}
	if err = queries.SavePersonCheck(ctx, sqlc.SavePersonCheckParams{
		JobID:        jobID,
		ArtistID:     id,
		OriginKind:   check.Candidate.OriginKind,
		OriginUrl:    check.Candidate.OriginURL,
		ErrorMessage: check.ErrorMessage,
	}); err != nil {
		return err
	}
	for _, contact := range check.Contacts {
		contactID, err := queries.UpsertContact(ctx, sqlc.UpsertContactParams{
			ArtistID:     id,
			CanonicalUrl: contact.URL,
			SourceUrl:    contact.SourceURL,
		})
		if err != nil {
			return err
		}
		if err = queries.AddPersonContact(ctx, sqlc.AddPersonContactParams{
			JobID:     jobID,
			ArtistID:  id,
			ContactID: contactID,
		}); err != nil {
			return err
		}
	}
	return nil
}
