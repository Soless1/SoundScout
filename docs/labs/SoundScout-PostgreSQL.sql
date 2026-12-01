-- SoundScout / Лабораторная №3 / PostgreSQL 17+
-- Создание в пустой схеме. Время хранится с часовым поясом.
BEGIN;
CREATE SCHEMA soundscout;
SET search_path = soundscout, public;

CREATE TABLE jobs (
    job_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    status_code varchar(24) NOT NULL DEFAULT 'created',
    track_limit integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    finished_at timestamptz,
    completion_reason varchar(24),
    error_message text,
    CONSTRAINT ck_jobs_status CHECK (status_code IN ('created', 'running', 'completed', 'cancelled', 'failed')),
    CONSTRAINT ck_jobs_limit CHECK (track_limit BETWEEN 1 AND 1000),
    CONSTRAINT ck_jobs_started CHECK (started_at IS NULL OR started_at >= created_at),
    CONSTRAINT ck_jobs_finished CHECK (finished_at IS NULL OR finished_at >= COALESCE(started_at, created_at)),
    CONSTRAINT ck_jobs_lifecycle CHECK (
        (status_code = 'created' AND started_at IS NULL AND finished_at IS NULL) OR
        (status_code = 'running' AND started_at IS NOT NULL AND finished_at IS NULL) OR
        (status_code IN ('completed', 'failed') AND started_at IS NOT NULL AND finished_at IS NOT NULL) OR
        (status_code = 'cancelled' AND finished_at IS NOT NULL)
    ),
    CONSTRAINT ck_jobs_completion CHECK (
        (status_code = 'completed' AND completion_reason IS NOT NULL AND completion_reason IN ('limit_reached', 'exhausted')) OR
        (status_code <> 'completed' AND completion_reason IS NULL)
    ),
    CONSTRAINT ck_jobs_failure CHECK (status_code <> 'failed' OR NULLIF(btrim(error_message), '') IS NOT NULL)
);

CREATE TABLE tags (
    tag_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL,
    CONSTRAINT ck_tags_name CHECK (name = btrim(name) AND length(name) > 0)
);
CREATE UNIQUE INDEX ux_tags_name_ci ON tags (lower(name));

CREATE TABLE job_tags (
    job_id bigint NOT NULL,
    tag_id bigint NOT NULL,
    PRIMARY KEY (job_id, tag_id),
    CONSTRAINT fk_job_tags_job FOREIGN KEY (job_id) REFERENCES jobs(job_id) ON DELETE CASCADE,
    CONSTRAINT fk_job_tags_tag FOREIGN KEY (tag_id) REFERENCES tags(tag_id) ON DELETE RESTRICT
);

CREATE TABLE artists (
    artist_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    soundcloud_id text NOT NULL UNIQUE,
    alias text NOT NULL,
    profile_url text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ck_artists_sc CHECK (length(btrim(soundcloud_id)) > 0),
    CONSTRAINT ck_artists_alias CHECK (length(btrim(alias)) > 0),
    CONSTRAINT ck_artists_url CHECK (profile_url ~ '^https://[^[:space:]]+$')
);

CREATE TABLE tracks (
    track_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    soundcloud_id text NOT NULL UNIQUE,
    artist_id bigint NOT NULL,
    title text NOT NULL,
    track_url text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT fk_tracks_artist FOREIGN KEY (artist_id) REFERENCES artists(artist_id) ON DELETE RESTRICT,
    CONSTRAINT ck_tracks_sc CHECK (length(btrim(soundcloud_id)) > 0),
    CONSTRAINT ck_tracks_title CHECK (length(btrim(title)) > 0),
    CONSTRAINT ck_tracks_url CHECK (track_url ~ '^https://[^[:space:]]+$')
);

CREATE TABLE track_tags (
    track_id bigint NOT NULL,
    tag_id bigint NOT NULL,
    PRIMARY KEY (track_id, tag_id),
    CONSTRAINT fk_track_tags_track FOREIGN KEY (track_id) REFERENCES tracks(track_id) ON DELETE CASCADE,
    CONSTRAINT fk_track_tags_tag FOREIGN KEY (tag_id) REFERENCES tags(tag_id) ON DELETE RESTRICT
);

CREATE TABLE telegram_contacts (
    contact_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    artist_id bigint NOT NULL,
    canonical_url text NOT NULL,
    source_url text NOT NULL,
    discovered_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_contacts_artist_url UNIQUE (artist_id, canonical_url),
    CONSTRAINT fk_contacts_artist FOREIGN KEY (artist_id) REFERENCES artists(artist_id) ON DELETE RESTRICT,
    CONSTRAINT ck_contacts_url CHECK (canonical_url ~ '^https://t[.]me/[^[:space:]]+$'),
    CONSTRAINT ck_contacts_source CHECK (source_url ~ '^https://[^[:space:]]+$')
);

-- Одна строка на обработанный исходный трек в рамках задания.
-- matched связывает найденный трек с заданием. no_match / failed сохраняют
-- только идентификатор исходного трека и итог обработки.
CREATE TABLE job_items (
    job_id bigint NOT NULL,
    soundcloud_track_id text NOT NULL,
    outcome varchar(16) NOT NULL,
    track_id bigint,
    processed_at timestamptz NOT NULL DEFAULT now(),
    error_message text,
    PRIMARY KEY (job_id, soundcloud_track_id),
    CONSTRAINT uq_job_items_track UNIQUE (job_id, track_id),
    CONSTRAINT fk_job_items_job FOREIGN KEY (job_id) REFERENCES jobs(job_id) ON DELETE CASCADE,
    CONSTRAINT fk_job_items_track FOREIGN KEY (track_id) REFERENCES tracks(track_id) ON DELETE RESTRICT,
    CONSTRAINT ck_job_items_sc CHECK (length(btrim(soundcloud_track_id)) > 0),
    CONSTRAINT ck_job_items_outcome CHECK (outcome IN ('matched', 'no_match', 'failed')),
    CONSTRAINT ck_job_items_link CHECK (
        (outcome = 'matched' AND track_id IS NOT NULL) OR
        (outcome IN ('no_match', 'failed') AND track_id IS NULL)
    ),
    CONSTRAINT ck_job_items_error CHECK (
        (outcome = 'failed' AND NULLIF(btrim(error_message), '') IS NOT NULL) OR
        (outcome <> 'failed' AND error_message IS NULL)
    )
);

-- Индексы под историю, обратные связи и фильтры интерфейса.
-- Индексы PRIMARY KEY / UNIQUE создаются PostgreSQL автоматически.
CREATE INDEX ix_tracks_artist ON tracks (artist_id, track_id);
CREATE INDEX ix_track_tags_tag ON track_tags (tag_id, track_id);

-- Статистика выводится из сохранённых результатов.
-- Контакты задания определяются через исполнителей найденных треков.
-- discovered_at ограничивает появление новых контактов в завершённом задании.
CREATE VIEW job_statistics AS
WITH item_counts AS (
    SELECT job_id, count(*) AS processed_tracks,
        count(*) FILTER (WHERE outcome = 'matched') AS matched_tracks
    FROM job_items GROUP BY job_id
), job_artist_ids AS (
    SELECT DISTINCT i.job_id, t.artist_id
    FROM job_items AS i JOIN tracks AS t ON t.track_id = i.track_id
), artist_counts AS (
    SELECT job_id, count(*) AS found_artists FROM job_artist_ids GROUP BY job_id
), contact_counts AS (
    SELECT a.job_id, count(c.contact_id) AS found_contacts
    FROM job_artist_ids AS a
    JOIN jobs AS j ON j.job_id = a.job_id
    JOIN telegram_contacts AS c ON c.artist_id = a.artist_id
        AND c.discovered_at <= COALESCE(j.finished_at, now())
    GROUP BY a.job_id
)
SELECT j.job_id, j.status_code, j.track_limit, j.created_at, j.started_at, j.finished_at,
    COALESCE(i.processed_tracks, 0) AS processed_tracks,
    COALESCE(i.matched_tracks, 0) AS matched_tracks,
    COALESCE(a.found_artists, 0) AS found_artists,
    COALESCE(c.found_contacts, 0) AS found_contacts,
    EXTRACT(EPOCH FROM (COALESCE(j.finished_at, now()) - j.started_at)) AS duration_seconds
FROM jobs AS j
LEFT JOIN item_counts AS i ON i.job_id = j.job_id
LEFT JOIN artist_counts AS a ON a.job_id = j.job_id
LEFT JOIN contact_counts AS c ON c.job_id = j.job_id;
COMMIT;

-- Правила сервиса
-- Создание jobs и хотя бы одного job_tags выполняется в одной транзакции.
-- Параметры редактируются в состоянии created.
-- Запись job_items блокирует jobs FOR UPDATE, проверяет running и count < track_limit.
-- Повторная запись идемпотентна по PK (job_id, soundcloud_track_id).
-- При matched сервис сверяет исходный SoundCloud ID с tracks.soundcloud_id
-- и проверяет пересечение job_tags / track_tags по tag_id.
-- Отмена меняет статус и finished_at под той же блокировкой, результаты сохраняются.
-- Контакты — общий каталог. Для задания выбираются контакты исполнителей его треков.
-- Сервис нормализует Telegram username в URL https://t.me/username,
-- приводит username к нижнему регистру, сохраняет регистр invite-кодов.
-- Ошибки запросов и графики доступны из crawl_events ClickHouse.
-- Время в запросах ограничивается интервалом [from, to), SQL использует параметры.
