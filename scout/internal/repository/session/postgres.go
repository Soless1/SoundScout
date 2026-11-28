package session

import (
	"context"
	"errors"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/repository/session/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	queries *sqlc.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool) *postgresRepository {
	return &postgresRepository{queries: sqlc.New(pool)}
}

func (r *postgresRepository) CreateSession(ctx context.Context, session entity.Session, hash string) error {
	return r.queries.CreateSession(ctx, sqlc.CreateSessionParams{
		SessionID: session.ID,
		UserID:    session.UserID,
		TokenHash: hash,
		ExpiresAt: pgtype.Timestamptz{
			Time:  session.ExpiresAt,
			Valid: true,
		},
	})
}

func (r *postgresRepository) RotateSession(ctx context.Context, oldHash, newHash string) (entity.Session, error) {
	row, err := r.queries.RotateSession(ctx, sqlc.RotateSessionParams{
		OldHash: oldHash,
		NewHash: newHash,
	})
	return entity.Session{
		ID:        row.SessionID,
		UserID:    row.UserID,
		ExpiresAt: row.ExpiresAt.Time,
	}, authError(err)
}

func (r *postgresRepository) GetSessionUser(ctx context.Context, id string, userID int64) (entity.User, error) {
	row, err := r.queries.GetSessionUser(ctx, sqlc.GetSessionUserParams{
		SessionID: id,
		UserID:    userID,
	})
	return entity.User{
		ID:           row.UserID,
		Login:        row.Login,
		Role:         row.Role,
		Blocked:      row.Blocked,
		PasswordHash: row.PasswordHash,
	}, authError(err)
}

func (r *postgresRepository) DeleteSession(ctx context.Context, hash string) error {
	return r.queries.DeleteSession(ctx, hash)
}

func (r *postgresRepository) DeleteExpiredSessions(ctx context.Context) error {
	return r.queries.DeleteExpiredSessions(ctx)
}

func authError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.ErrUnauthorized
	}
	return err
}
