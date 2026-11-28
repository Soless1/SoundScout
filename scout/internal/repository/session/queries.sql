-- name: CreateSession :exec
INSERT INTO soundscout.sessions (session_id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4);

-- name: RotateSession :one
UPDATE soundscout.sessions s SET token_hash = sqlc.arg(new_hash)
FROM soundscout.users u
WHERE s.token_hash = sqlc.arg(old_hash) AND s.expires_at > now() AND u.user_id = s.user_id AND NOT u.blocked
RETURNING s.session_id, s.user_id, s.expires_at;

-- name: GetSessionUser :one
SELECT u.* FROM soundscout.users u JOIN soundscout.sessions s USING(user_id)
WHERE s.session_id = $1 AND u.user_id = $2 AND s.expires_at > now() AND NOT u.blocked;

-- name: DeleteSession :exec
DELETE FROM soundscout.sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM soundscout.sessions WHERE expires_at <= now();
