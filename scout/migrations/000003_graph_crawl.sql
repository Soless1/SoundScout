-- +goose Up
ALTER TABLE soundscout.jobs
 ADD COLUMN crawl_mode text NOT NULL DEFAULT 'tracks' CHECK(crawl_mode IN ('tracks','graph')),
 ADD COLUMN seed_artist_limit integer NOT NULL DEFAULT 0,
 ADD COLUMN tracks_per_artist integer NOT NULL DEFAULT 0,
 ADD CONSTRAINT ck_graph_options CHECK (
  (crawl_mode='tracks' AND seed_artist_limit=0 AND tracks_per_artist=0) OR
  (crawl_mode='graph' AND seed_artist_limit BETWEEN 1 AND 100 AND tracks_per_artist BETWEEN 1 AND 20));

CREATE TABLE soundscout.job_artists (
 job_id bigint NOT NULL REFERENCES soundscout.jobs(job_id) ON DELETE CASCADE,
 artist_id bigint NOT NULL REFERENCES soundscout.artists(artist_id),
 origin_kind text NOT NULL CHECK(origin_kind IN ('search','comment','follower')),
 origin_url text NOT NULL CHECK(origin_url ~ '^https://[^[:space:]]+$'),
 checked_at timestamptz NOT NULL DEFAULT now(),
 error_message text,
 PRIMARY KEY(job_id,artist_id)
);
CREATE TABLE soundscout.job_artist_contacts (
 job_id bigint NOT NULL,
 artist_id bigint NOT NULL,
 contact_id bigint NOT NULL REFERENCES soundscout.telegram_contacts(contact_id),
 PRIMARY KEY(job_id,contact_id),
 FOREIGN KEY(job_id,artist_id) REFERENCES soundscout.job_artists(job_id,artist_id) ON DELETE CASCADE
);

CREATE VIEW soundscout.job_result_artists AS
 SELECT DISTINCT i.job_id,t.artist_id FROM soundscout.job_items i JOIN soundscout.tracks t USING(track_id)
 UNION
 SELECT job_id,artist_id FROM soundscout.job_artists WHERE error_message IS NULL;
CREATE VIEW soundscout.job_result_tags AS
 SELECT DISTINCT i.job_id,t.artist_id,tt.tag_id FROM soundscout.job_items i JOIN soundscout.tracks t USING(track_id)
 JOIN soundscout.track_tags tt USING(track_id)
 UNION
 SELECT a.job_id,a.artist_id,jt.tag_id FROM soundscout.job_artists a JOIN soundscout.job_tags jt USING(job_id)
 WHERE a.error_message IS NULL;
CREATE VIEW soundscout.job_result_contacts AS
 SELECT a.job_id,c.contact_id FROM soundscout.job_result_artists a JOIN soundscout.jobs j USING(job_id)
 JOIN soundscout.telegram_contacts c ON c.artist_id=a.artist_id
 WHERE j.crawl_mode='tracks' AND c.discovered_at<=COALESCE(j.finished_at,now())
 UNION
 SELECT job_id,contact_id FROM soundscout.job_artist_contacts;

CREATE OR REPLACE VIEW soundscout.job_statistics AS
WITH item_counts AS (
 SELECT job_id,count(*) AS processed_tracks,count(*) FILTER(WHERE outcome='matched') AS matched_tracks
 FROM soundscout.job_items GROUP BY job_id
), artist_counts AS (
 SELECT job_id,count(*) AS found_artists FROM soundscout.job_result_artists GROUP BY job_id
), contact_counts AS (
 SELECT job_id,count(*) AS found_contacts FROM soundscout.job_result_contacts GROUP BY job_id
), profile_counts AS (
 SELECT job_id,count(*) AS processed_profiles,count(*) FILTER(WHERE error_message IS NOT NULL) AS failed_profiles
 FROM soundscout.job_artists GROUP BY job_id
)
SELECT j.job_id,j.status_code,j.track_limit,j.created_at,j.started_at,j.finished_at,
 COALESCE(i.processed_tracks,0) AS processed_tracks,COALESCE(i.matched_tracks,0) AS matched_tracks,
 COALESCE(a.found_artists,0) AS found_artists,COALESCE(c.found_contacts,0) AS found_contacts,
 EXTRACT(EPOCH FROM (COALESCE(j.finished_at,now())-j.started_at)) AS duration_seconds,
 COALESCE(p.processed_profiles,0) AS processed_profiles,COALESCE(p.failed_profiles,0) AS failed_profiles
FROM soundscout.jobs j LEFT JOIN item_counts i USING(job_id) LEFT JOIN artist_counts a USING(job_id)
LEFT JOIN contact_counts c USING(job_id) LEFT JOIN profile_counts p USING(job_id);

-- +goose Down
DROP VIEW soundscout.job_statistics;
DROP VIEW soundscout.job_result_contacts;
DROP VIEW soundscout.job_result_tags;
DROP VIEW soundscout.job_result_artists;
DROP TABLE soundscout.job_artist_contacts;
DROP TABLE soundscout.job_artists;
ALTER TABLE soundscout.jobs DROP COLUMN crawl_mode,DROP COLUMN seed_artist_limit,DROP COLUMN tracks_per_artist;
CREATE VIEW soundscout.job_statistics AS
WITH item_counts AS (
    SELECT job_id, count(*) AS processed_tracks,
        count(*) FILTER (WHERE outcome = 'matched') AS matched_tracks
    FROM soundscout.job_items GROUP BY job_id
), job_artist_ids AS (
    SELECT DISTINCT i.job_id, t.artist_id
    FROM soundscout.job_items AS i JOIN soundscout.tracks AS t ON t.track_id = i.track_id
), artist_counts AS (
    SELECT job_id, count(*) AS found_artists FROM job_artist_ids GROUP BY job_id
), contact_counts AS (
    SELECT a.job_id, count(c.contact_id) AS found_contacts
    FROM job_artist_ids AS a
    JOIN soundscout.jobs AS j ON j.job_id = a.job_id
    JOIN soundscout.telegram_contacts AS c ON c.artist_id = a.artist_id
        AND c.discovered_at <= COALESCE(j.finished_at, now())
    GROUP BY a.job_id
)
SELECT j.job_id, j.status_code, j.track_limit, j.created_at, j.started_at, j.finished_at,
    COALESCE(i.processed_tracks, 0) AS processed_tracks,
    COALESCE(i.matched_tracks, 0) AS matched_tracks,
    COALESCE(a.found_artists, 0) AS found_artists,
    COALESCE(c.found_contacts, 0) AS found_contacts,
    EXTRACT(EPOCH FROM (COALESCE(j.finished_at, now()) - j.started_at)) AS duration_seconds
FROM soundscout.jobs AS j
LEFT JOIN item_counts AS i ON i.job_id = j.job_id
LEFT JOIN artist_counts AS a ON a.job_id = j.job_id
LEFT JOIN contact_counts AS c ON c.job_id = j.job_id;
