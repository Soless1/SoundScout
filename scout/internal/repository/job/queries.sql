-- name: CreateJob :one
INSERT INTO soundscout.jobs (track_limit) VALUES ($1) RETURNING job_id;

-- name: AddJobTag :exec
INSERT INTO soundscout.job_tags (job_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: GetJobForUpdate :one
SELECT * FROM soundscout.jobs WHERE job_id = $1 FOR UPDATE;

-- name: GetJob :one
SELECT j.job_id, j.status_code, j.track_limit, j.created_at, j.started_at, j.finished_at,
       j.completion_reason, j.error_message,j.crawl_mode,j.seed_artist_limit,j.tracks_per_artist,j.profile_limit,
 s.processed_profiles::bigint,s.failed_profiles::bigint,
       s.processed_tracks::bigint, s.matched_tracks::bigint,
       s.found_artists::bigint, s.found_contacts::bigint,
       ARRAY(SELECT t.name FROM soundscout.tags t JOIN soundscout.job_tags jt USING(tag_id)
             WHERE jt.job_id = j.job_id ORDER BY t.name)::text[] AS tags
FROM soundscout.jobs j JOIN soundscout.job_statistics s USING(job_id)
WHERE j.job_id = $1;

-- name: ListJobs :many
SELECT j.job_id, j.status_code, j.track_limit, j.created_at, j.started_at, j.finished_at,
       j.completion_reason, j.error_message,j.crawl_mode,j.seed_artist_limit,j.tracks_per_artist,j.profile_limit,
 s.processed_profiles::bigint,s.failed_profiles::bigint,
       s.processed_tracks::bigint, s.matched_tracks::bigint,
       s.found_artists::bigint, s.found_contacts::bigint,
       ARRAY(SELECT t.name FROM soundscout.tags t JOIN soundscout.job_tags jt USING(tag_id)
             WHERE jt.job_id = j.job_id ORDER BY t.name)::text[] AS tags
FROM soundscout.jobs j JOIN soundscout.job_statistics s USING(job_id)
WHERE (sqlc.arg(status)::text = '' OR j.status_code = sqlc.arg(status))
  AND (sqlc.arg(tag)::text = '' OR EXISTS (
      SELECT 1 FROM soundscout.job_tags jt JOIN soundscout.tags t USING(tag_id)
      WHERE jt.job_id = j.job_id AND lower(t.name) = lower(sqlc.arg(tag))))
ORDER BY j.created_at DESC, j.job_id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountJobs :one
SELECT count(*) FROM soundscout.jobs j
WHERE (sqlc.arg(status)::text = '' OR j.status_code = sqlc.arg(status))
  AND (sqlc.arg(tag)::text = '' OR EXISTS (
      SELECT 1 FROM soundscout.job_tags jt JOIN soundscout.tags t USING(tag_id)
      WHERE jt.job_id = j.job_id AND lower(t.name) = lower(sqlc.arg(tag))));

-- name: StartJob :exec
UPDATE soundscout.jobs SET status_code = 'running', started_at = now() WHERE job_id = $1;

-- name: CancelJob :exec
UPDATE soundscout.jobs SET status_code = 'cancelled', finished_at = now()
WHERE job_id = $1 AND status_code IN ('created', 'running');

-- name: FinishJob :exec
UPDATE soundscout.jobs SET status_code = sqlc.arg(status), finished_at = now(),
       completion_reason = NULLIF(sqlc.arg(reason)::text, ''),
       error_message = NULLIF(sqlc.arg(error_message)::text, '')
WHERE job_id = sqlc.arg(job_id) AND status_code = 'running';

-- name: RecoverJobs :exec
UPDATE soundscout.jobs SET status_code = 'failed', finished_at = now(),
       error_message = 'Приложение перезапущено во время поиска'
WHERE status_code = 'running';

-- name: CountItems :one
SELECT count(*) FROM soundscout.job_items WHERE job_id = $1;

-- name: ItemExists :one
SELECT EXISTS(SELECT 1 FROM soundscout.job_items WHERE job_id = $1 AND soundcloud_track_id = $2);

-- name: SaveItem :exec
INSERT INTO soundscout.job_items (job_id, soundcloud_track_id, outcome, track_id, error_message)
VALUES ($1, $2, $3, $4, $5);

-- name: ConfigureGraph :exec
UPDATE soundscout.jobs SET crawl_mode='graph',seed_artist_limit=$2,tracks_per_artist=$3,profile_limit=$4 WHERE job_id=$1;
