-- +goose Up
CREATE TABLE soundscout.users (
 user_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 login text NOT NULL UNIQUE,
 password_hash text NOT NULL,
 role text NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
 blocked boolean NOT NULL DEFAULT false,
 created_at timestamptz NOT NULL DEFAULT now()
);

-- Claimed once at startup using configured bootstrap credentials.
INSERT INTO soundscout.users (login, password_hash, role) VALUES ('admin', '', 'admin');

CREATE TABLE soundscout.sessions (
 session_id text PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES soundscout.users(user_id),
 token_hash text NOT NULL UNIQUE,
 expires_at timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_sessions_user ON soundscout.sessions(user_id);
CREATE INDEX ix_sessions_expires ON soundscout.sessions(expires_at);

ALTER TABLE soundscout.jobs ADD COLUMN user_id bigint NOT NULL DEFAULT 1 REFERENCES soundscout.users(user_id);
ALTER TABLE soundscout.jobs ALTER COLUMN user_id DROP DEFAULT;
CREATE INDEX ix_jobs_user_created ON soundscout.jobs(user_id, created_at DESC, job_id DESC);

CREATE TABLE soundscout.search_limits (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 seed_limit integer NOT NULL DEFAULT 100 CHECK (seed_limit BETWEEN 1 AND 100),
 tracks_per_artist integer NOT NULL DEFAULT 20 CHECK (tracks_per_artist BETWEEN 1 AND 20),
 profile_limit integer NOT NULL DEFAULT 1000 CHECK (profile_limit BETWEEN 1 AND 100000),
 concurrent_jobs integer NOT NULL DEFAULT 2 CHECK (concurrent_jobs BETWEEN 1 AND 100)
);
INSERT INTO soundscout.search_limits DEFAULT VALUES;

-- +goose Down
DROP TABLE soundscout.search_limits;
ALTER TABLE soundscout.jobs DROP COLUMN user_id;
DROP TABLE soundscout.sessions;
DROP TABLE soundscout.users;
