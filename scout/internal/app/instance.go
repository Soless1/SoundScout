package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

func acquireInstanceLock(ctx context.Context, pool *pgxpool.Pool) (*pgxpool.Conn, error) {
	lock, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	var acquired bool
	if err := lock.QueryRow(ctx, "SELECT pg_try_advisory_lock(73182041)").Scan(&acquired); err != nil {
		lock.Release()
		return nil, err
	}
	if !acquired {
		lock.Release()
		return nil, errors.New("another SoundScout instance is already running")
	}
	return lock, nil
}

func releaseInstanceLock(lock *pgxpool.Conn) {
	_, _ = lock.Exec(context.Background(), "SELECT pg_advisory_unlock(73182041)")
	lock.Release()
}
