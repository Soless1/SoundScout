-- +goose Up
ALTER TABLE soundscout.artists
    ADD COLUMN followers_count bigint,
    ADD CONSTRAINT ck_artists_followers_count CHECK (followers_count >= 0);

-- +goose Down
ALTER TABLE soundscout.artists DROP COLUMN followers_count;
