-- SoundScout / Лабораторная №3 / ClickHouse
CREATE DATABASE IF NOT EXISTS soundscout;
CREATE TABLE soundscout.crawl_events
(
    event_id UUID,
    job_id UInt64,
    occurred_at DateTime64(3, 'UTC'),
    worker_id UInt8,
    event_type LowCardinality(String),
    entity_type LowCardinality(String),
    soundcloud_entity_id String,
    duration_ms Nullable(UInt32),
    http_status Nullable(UInt16),
    error_message Nullable(String),
    CONSTRAINT ck_event_job CHECK job_id > 0,
    CONSTRAINT ck_event_worker CHECK worker_id BETWEEN 0 AND 5,
    CONSTRAINT ck_event_duration CHECK isNull(duration_ms) OR duration_ms <= 10000,
    CONSTRAINT ck_event_http CHECK isNull(http_status) OR http_status BETWEEN 100 AND 599,
    CONSTRAINT ck_event_error CHECK event_type != 'request_failed' OR (isNotNull(error_message) AND length(error_message) > 0)
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(occurred_at)
ORDER BY (job_id, occurred_at, event_type, event_id);

-- Входной поток ClickHouse читает Kafka самостоятельно.
-- kafka:9092 — имя брокера в локальной сети Docker Compose.
-- Топик soundscout.events создаётся до запуска потока.
CREATE TABLE soundscout.crawl_events_kafka
(
    event_id UUID,
    job_id UInt64,
    occurred_at DateTime64(3, 'UTC'),
    worker_id UInt8,
    event_type String,
    entity_type String,
    soundcloud_entity_id String,
    duration_ms Nullable(UInt32),
    http_status Nullable(UInt16),
    error_message Nullable(String)
)
ENGINE = Kafka
SETTINGS
    kafka_broker_list = 'kafka:9092',
    kafka_topic_list = 'soundscout.events',
    kafka_group_name = 'soundscout-clickhouse',
    kafka_format = 'JSONEachRow',
    kafka_num_consumers = 1,
    kafka_max_block_size = 1000,
    kafka_flush_interval_ms = 5000;

-- Подключение MV запускает фоновое чтение Kafka движком ClickHouse.
CREATE MATERIALIZED VIEW soundscout.crawl_events_mv
TO soundscout.crawl_events
AS SELECT
    event_id,
    job_id,
    occurred_at,
    worker_id,
    event_type,
    entity_type,
    soundcloud_entity_id,
    duration_ms,
    http_status,
    error_message
FROM soundscout.crawl_events_kafka;

-- job_id совпадает с jobs.job_id PostgreSQL. Между СУБД связь логическая.
-- worker_id = 0 для координатора, 1..5 для воркеров.
-- Типы событий: track_processed, track_found, artist_found, contact_found,
-- request_completed, request_failed, job_started, job_finished.
-- track_processed публикуется при фиксации результата job_items и нужен
-- для графика всех обработанных треков, включая no_match и failed.
-- entity_type и soundcloud_entity_id описывают диагностическое событие,
-- принадлежность результатов заданию определяется через job_items PostgreSQL.
-- Go публикует события в Kafka, ключ сообщения — строковое представление job_id.
-- Одно событие — один JSON-объект с перечисленными выше полями.
-- occurred_at передаётся в UTC, строкой YYYY-MM-DD HH:MM:SS.mmm.
-- ClickHouse собирает блоки до 1000 событий или сбрасывает накопленный блок через 5 секунд.
-- Для локального проекта выбран один топик, одна партиция и один consumer.
-- Публикация ожидает подтверждения брокера и повторяется при временной ошибке.
-- Запись PostgreSQL и публикация Kafka — отдельные операции.
-- Доставка в ClickHouse может повторить событие после сбоя.
-- Повторная отправка сохраняет event_id. Ключ MergeTree задаёт сортировку.
-- Для точной аналитики повторные события исключаются по event_id в подзапросе:
-- SELECT ... FROM (SELECT DISTINCT event_id, job_id, occurred_at, event_type,
-- duration_ms, http_status, error_message FROM soundscout.crawl_events) GROUP BY ...
-- Ошибки задания: uniqExactIf(event_id, event_type = 'request_failed').
-- TTL не задан, срок хранения в ТЗ не установлен.
-- Сохранённые результаты и прогресс доступны из PostgreSQL независимо от
-- задержки загрузки аналитических событий в ClickHouse.
