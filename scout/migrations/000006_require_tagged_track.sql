-- +goose Up
ALTER TABLE soundscout.jobs
 ADD COLUMN require_tagged_track boolean NOT NULL DEFAULT false,
 ADD CONSTRAINT jobs_tagged_track_mode_check CHECK (crawl_mode = 'graph' OR NOT require_tagged_track);

-- +goose Down
ALTER TABLE soundscout.jobs DROP COLUMN require_tagged_track;
