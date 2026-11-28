-- name: CreateUser :one
INSERT INTO soundscout.users (login, password_hash) VALUES ($1, $2) RETURNING *;

-- name: GetUserByLogin :one
SELECT * FROM soundscout.users WHERE login = $1;

-- name: GetUser :one
SELECT * FROM soundscout.users WHERE user_id = $1;

-- name: BootstrapAdmin :exec
UPDATE soundscout.users SET login = $1, password_hash = $2 WHERE user_id = 1 AND password_hash = '';

-- name: ListUsers :many
SELECT * FROM soundscout.users ORDER BY user_id LIMIT $1 OFFSET $2;

-- name: LockAdminChanges :exec
SELECT pg_advisory_xact_lock(73182042);

-- name: CountAdmins :one
SELECT count(*) FROM soundscout.users WHERE role = 'admin' AND NOT blocked;

-- name: UpdateUser :one
UPDATE soundscout.users SET role = $2, blocked = $3 WHERE user_id = $1 RETURNING *;

-- name: DeleteUserSessions :exec
DELETE FROM soundscout.sessions WHERE user_id = $1;

-- name: GetLimits :one
SELECT seed_limit, tracks_per_artist, profile_limit, concurrent_jobs FROM soundscout.search_limits WHERE singleton;

-- name: UpdateLimits :exec
UPDATE soundscout.search_limits SET seed_limit = $1, tracks_per_artist = $2, profile_limit = $3, concurrent_jobs = $4 WHERE singleton;

-- name: Overview :one
SELECT
 (SELECT count(*) FROM soundscout.users)::bigint AS users,
 count(*)::bigint AS jobs,
 count(*) FILTER (WHERE status_code = 'running')::bigint AS running_jobs,
 count(*) FILTER (WHERE status_code = 'failed')::bigint AS failed_jobs
FROM soundscout.jobs;
