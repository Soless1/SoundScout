-- +goose Up
ALTER TABLE soundscout.jobs
 ADD COLUMN profile_limit integer NOT NULL DEFAULT 0,
 ADD CONSTRAINT jobs_profile_limit_check CHECK (
  profile_limit BETWEEN 0 AND 100000 AND (crawl_mode = 'graph' OR profile_limit = 0));

-- +goose Down
ALTER TABLE soundscout.jobs DROP COLUMN profile_limit;
