package user

import (
	"context"
	"errors"

	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/repository/user/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *postgresRepository {
	return &postgresRepository{
		queries: sqlc.New(pool),
		pool:    pool,
	}
}

func (r *postgresRepository) CreateUser(ctx context.Context, login, hash string) (entity.User, error) {
	row, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Login:        login,
		PasswordHash: hash,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return entity.User{}, entity.ErrLoginTaken
	}
	return toUser(row), err
}

func (r *postgresRepository) GetUserByLogin(ctx context.Context, login string) (entity.User, error) {
	row, err := r.queries.GetUserByLogin(ctx, login)
	return toUser(row), authError(err)
}

func (r *postgresRepository) GetUser(ctx context.Context, id int64) (entity.User, error) {
	row, err := r.queries.GetUser(ctx, id)
	return toUser(row), authError(err)
}

func (r *postgresRepository) BootstrapAdmin(ctx context.Context, login, hash string) error {
	return r.queries.BootstrapAdmin(ctx, sqlc.BootstrapAdminParams{
		Login:        login,
		PasswordHash: hash,
	})
}

func (r *postgresRepository) ListUsers(ctx context.Context, page, size int) ([]entity.User, error) {
	rows, err := r.queries.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  int32(size),
		Offset: int32((page - 1) * size),
	})
	if err != nil {
		return nil, err
	}
	users := make([]entity.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUser(row))
	}
	return users, nil
}

func (r *postgresRepository) UpdateUser(ctx context.Context, id int64, role string, blocked bool) (entity.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return entity.User{}, err
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()
	queries := r.queries.WithTx(tx)
	if err = queries.LockAdminChanges(ctx); err != nil {
		return entity.User{}, err
	}
	before, err := queries.GetUser(ctx, id)
	if err != nil {
		return entity.User{}, authError(err)
	}
	if before.Role == entity.RoleAdmin && !before.Blocked && (role != entity.RoleAdmin || blocked) {
		count, countErr := queries.CountAdmins(ctx)
		if countErr != nil {
			return entity.User{}, countErr
		}
		if count <= 1 {
			return entity.User{}, entity.ErrLastAdmin
		}
	}
	row, err := queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		UserID:  id,
		Role:    role,
		Blocked: blocked,
	})
	if err != nil {
		return entity.User{}, err
	}
	if blocked {
		if err = queries.DeleteUserSessions(ctx, id); err != nil {
			return entity.User{}, err
		}
	}
	return toUser(row), tx.Commit(ctx)
}

func (r *postgresRepository) GetLimits(ctx context.Context) (entity.SearchLimits, error) {
	row, err := r.queries.GetLimits(ctx)
	return entity.SearchLimits{
		SeedLimit:       int(row.SeedLimit),
		TracksPerArtist: int(row.TracksPerArtist),
		ProfileLimit:    int(row.ProfileLimit),
		ConcurrentJobs:  int(row.ConcurrentJobs),
	}, err
}

func (r *postgresRepository) UpdateLimits(ctx context.Context, limits entity.SearchLimits) error {
	return r.queries.UpdateLimits(ctx, sqlc.UpdateLimitsParams{
		SeedLimit:       int32(limits.SeedLimit),
		TracksPerArtist: int32(limits.TracksPerArtist),
		ProfileLimit:    int32(limits.ProfileLimit),
		ConcurrentJobs:  int32(limits.ConcurrentJobs),
	})
}

func (r *postgresRepository) Overview(ctx context.Context) (entity.SystemOverview, error) {
	row, err := r.queries.Overview(ctx)
	return entity.SystemOverview{
		Users:       row.Users,
		Jobs:        row.Jobs,
		RunningJobs: row.RunningJobs,
		FailedJobs:  row.FailedJobs,
	}, err
}

func toUser(row sqlc.SoundscoutUser) entity.User {
	return entity.User{
		ID:           row.UserID,
		Login:        row.Login,
		Role:         row.Role,
		Blocked:      row.Blocked,
		PasswordHash: row.PasswordHash,
	}
}

func authError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.ErrUnauthorized
	}
	return err
}
