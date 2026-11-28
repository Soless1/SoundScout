-- name: GetMetrics :one
SELECT countIf(event_type = 'request_failed') AS errors,
    if(count(duration_ms) = 0, 0, avg(duration_ms)) AS average,
    ifNull(max(duration_ms), 0) AS maximum,
    if(count() = 0, '', formatDateTime(max(occurred_at), '%Y-%m-%dT%H:%i:%SZ', 'UTC')) AS updated
FROM (
    SELECT DISTINCT event_id, occurred_at, event_type, duration_ms
    FROM soundscout.crawl_events WHERE job_id = {job_id:UInt64}
);

-- name: ListIntervals :many
SELECT toInt64(intDiv(greatest(dateDiff('second', {started_at:DateTime}, occurred_at), 0), 30) * 30) AS from_seconds,
    count() AS count
FROM (
    SELECT DISTINCT event_id, occurred_at, event_type
    FROM soundscout.crawl_events WHERE job_id = {job_id:UInt64}
)
WHERE event_type = {processed_event:String}
GROUP BY from_seconds ORDER BY from_seconds;

-- name: ListErrors :many
SELECT formatDateTime(occurred_at, '%Y-%m-%dT%H:%i:%SZ', 'UTC') AS occurred_at,
    soundcloud_entity_id AS entity_id, ifNull(http_status, 0) AS http_status,
    ifNull(error_message, '') AS message
FROM (
    SELECT DISTINCT event_id, occurred_at, event_type, soundcloud_entity_id, http_status, error_message
    FROM soundscout.crawl_events WHERE job_id = {job_id:UInt64}
)
WHERE event_type = 'request_failed'
ORDER BY occurred_at DESC, event_id LIMIT 20;
