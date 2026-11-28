-- name: UpsertTag :one
INSERT INTO soundscout.tags (name) VALUES ($1)
ON CONFLICT (lower(name)) DO UPDATE SET name = soundscout.tags.name RETURNING tag_id;

-- name: UpsertArtist :one
INSERT INTO soundscout.artists (soundcloud_id, alias, profile_url, followers_count) VALUES ($1, $2, $3, sqlc.narg(followers_count)::bigint)
ON CONFLICT (soundcloud_id) DO UPDATE SET alias = EXCLUDED.alias,
       profile_url = EXCLUDED.profile_url, followers_count = COALESCE(EXCLUDED.followers_count, soundscout.artists.followers_count), updated_at = now() RETURNING artist_id;

-- name: UpsertTrack :one
INSERT INTO soundscout.tracks (soundcloud_id, artist_id, title, track_url) VALUES ($1, $2, $3, $4)
ON CONFLICT (soundcloud_id) DO UPDATE SET title = EXCLUDED.title,
       track_url = EXCLUDED.track_url, artist_id = EXCLUDED.artist_id, updated_at = now() RETURNING track_id;

-- name: DeleteTrackTags :exec
DELETE FROM soundscout.track_tags WHERE track_id = $1;

-- name: AddTrackTag :exec
INSERT INTO soundscout.track_tags (track_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UpsertContact :one
INSERT INTO soundscout.telegram_contacts (artist_id, canonical_url, source_url) VALUES ($1, $2, $3)
ON CONFLICT (artist_id, canonical_url) DO UPDATE SET source_url = EXCLUDED.source_url RETURNING contact_id;

-- name: ListArtists :many
WITH found AS (
 SELECT artist_id FROM soundscout.job_result_artists ra WHERE ra.job_id=sqlc.arg(job_id)
 AND (sqlc.arg(tag)::text='' OR EXISTS(SELECT 1 FROM soundscout.job_result_tags rt JOIN soundscout.tags tg USING(tag_id)
 WHERE rt.job_id=ra.job_id AND rt.artist_id=ra.artist_id AND lower(tg.name)=lower(sqlc.arg(tag))))
), listed AS (
    SELECT a.*, EXISTS(SELECT 1 FROM soundscout.job_result_contacts rc JOIN soundscout.telegram_contacts c USING(contact_id)
 WHERE rc.job_id=sqlc.arg(job_id) AND c.artist_id=a.artist_id) AS has_contact
    FROM soundscout.artists a JOIN found f USING(artist_id)
)
SELECT a.*,
 COALESCE((SELECT ja.origin_kind FROM soundscout.job_artists ja WHERE ja.job_id=sqlc.arg(job_id) AND ja.artist_id=a.artist_id),'')::text AS origin_kind,
 COALESCE((SELECT ja.origin_url FROM soundscout.job_artists ja WHERE ja.job_id=sqlc.arg(job_id) AND ja.artist_id=a.artist_id),'')::text AS origin_url,
 (SELECT count(*) FROM soundscout.job_items i JOIN soundscout.tracks t USING(track_id)
            WHERE i.job_id = sqlc.arg(job_id) AND t.artist_id = a.artist_id)::bigint AS track_count,
       ARRAY(SELECT DISTINCT tg.name FROM soundscout.job_result_tags rt JOIN soundscout.tags tg USING(tag_id)
 WHERE rt.job_id=sqlc.arg(job_id) AND rt.artist_id=a.artist_id ORDER BY tg.name)::text[] AS tags,
       count(*) OVER()::bigint AS total
FROM listed a WHERE (sqlc.narg(has_contact)::boolean IS NULL OR a.has_contact = sqlc.narg(has_contact))
AND (sqlc.narg(min_followers)::bigint IS NULL OR a.followers_count >= sqlc.narg(min_followers))
 AND (sqlc.narg(max_followers)::bigint IS NULL OR a.followers_count <= sqlc.narg(max_followers))
ORDER BY CASE WHEN sqlc.arg(sort_order)::text = 'followers_asc' THEN a.followers_count END ASC NULLS LAST,
 CASE WHEN sqlc.arg(sort_order)::text = 'followers_desc' THEN a.followers_count END DESC NULLS LAST,
 a.alias, a.artist_id LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ListTracks :many
SELECT t.*, ARRAY(SELECT tg.name FROM soundscout.track_tags tt JOIN soundscout.tags tg USING(tag_id)
                 WHERE tt.track_id = t.track_id ORDER BY tg.name)::text[] AS tags,
       count(*) OVER()::bigint AS total
FROM soundscout.tracks t JOIN soundscout.job_items i USING(track_id)
WHERE i.job_id = sqlc.arg(job_id) AND t.artist_id = sqlc.arg(artist_id)
  AND (sqlc.arg(tag)::text = '' OR EXISTS (
      SELECT 1 FROM soundscout.track_tags tt JOIN soundscout.tags tg USING(tag_id)
      WHERE tt.track_id = t.track_id AND lower(tg.name) = lower(sqlc.arg(tag))))
ORDER BY t.title, t.track_id LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: ArtistInJob :one
SELECT EXISTS(SELECT 1 FROM soundscout.job_items i JOIN soundscout.tracks t USING(track_id)
              WHERE i.job_id = $1 AND t.artist_id = $2);

-- name: ListContacts :many
SELECT c.*,a.alias,a.followers_count,
 ARRAY(SELECT DISTINCT tg.name FROM soundscout.job_result_tags rt JOIN soundscout.tags tg USING(tag_id)
 WHERE rt.job_id=sqlc.arg(job_id) AND rt.artist_id=a.artist_id ORDER BY tg.name)::text[] AS tags,
 count(*) OVER()::bigint AS total
FROM soundscout.job_result_contacts rc JOIN soundscout.telegram_contacts c USING(contact_id)
JOIN soundscout.artists a USING(artist_id)
WHERE rc.job_id=sqlc.arg(job_id)
 AND (sqlc.arg(tag)::text='' OR EXISTS(SELECT 1 FROM soundscout.job_result_tags rt JOIN soundscout.tags tg USING(tag_id)
 WHERE rt.job_id=rc.job_id AND rt.artist_id=a.artist_id AND lower(tg.name)=lower(sqlc.arg(tag))))
 AND (sqlc.narg(min_followers)::bigint IS NULL OR a.followers_count>=sqlc.narg(min_followers))
 AND (sqlc.narg(max_followers)::bigint IS NULL OR a.followers_count<=sqlc.narg(max_followers))
ORDER BY CASE WHEN sqlc.arg(sort_order)::text = 'followers_asc' THEN a.followers_count END ASC NULLS LAST,
 CASE WHEN sqlc.arg(sort_order)::text = 'followers_desc' THEN a.followers_count END DESC NULLS LAST,
 a.alias, c.contact_id LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: SavePersonCheck :exec
INSERT INTO soundscout.job_artists(job_id,artist_id,origin_kind,origin_url,error_message)
VALUES($1,$2,$3,$4,NULLIF(sqlc.arg(error_message)::text,'')) ON CONFLICT(job_id,artist_id) DO NOTHING;

-- name: AddPersonContact :exec
INSERT INTO soundscout.job_artist_contacts(job_id,artist_id,contact_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING;
