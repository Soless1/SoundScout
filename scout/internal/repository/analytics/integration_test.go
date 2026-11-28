//go:build integration

package analytics

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/google/uuid"
)

func TestClickHouseAnalytics(t *testing.T) {
	address := os.Getenv("TEST_CLICKHOUSE_URL")
	if address == "" {
		t.Skip("set TEST_CLICKHOUSE_URL for an integration test database")
	}
	options, err := clickhouse.ParseDSN(address)
	if err != nil {
		t.Fatal(err)
	}
	connection, err := clickhouse.Open(options)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	jobID := time.Now().UnixNano()
	started := time.Now().UTC().Truncate(time.Second)
	defer func() {
		cleanup := clickhouse.Context(context.Background(), clickhouse.WithParameters(clickhouse.Parameters{"job_id": strconv.FormatInt(jobID, 10)}), clickhouse.WithSettings(clickhouse.Settings{"mutations_sync": 2}))
		if err := connection.Exec(cleanup, "ALTER TABLE soundscout.crawl_events DELETE WHERE job_id = {job_id:UInt64}"); err != nil {
			t.Error(err)
		}
	}()
	trackEvent := uuid.NewString()
	for _, row := range []struct {
		id, kind string
		duration *uint32
		status   *uint16
		message  *string
	}{
		{trackEvent, "track_processed", nil, nil, nil},
		{trackEvent, "track_processed", nil, nil, nil},
		{uuid.NewString(), "request_completed", pointer(uint32(100)), pointer(uint16(200)), nil},
		{uuid.NewString(), "request_failed", pointer(uint32(200)), pointer(uint16(429)), pointer("rate limited")},
	} {
		err := connection.Exec(context.Background(), "INSERT INTO soundscout.crawl_events (event_id, job_id, occurred_at, worker_id, event_type, entity_type, soundcloud_entity_id, duration_ms, http_status, error_message) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", row.id, uint64(jobID), started.Add(time.Second), uint8(1), row.kind, "track", "fixture", row.duration, row.status, row.message)
		if err != nil {
			t.Fatal(err)
		}
	}
	repository := NewClickHouseRepository(connection)
	result, err := repository.GetAnalytics(context.Background(), entity.Job{
		ID:        jobID,
		StartedAt: &started,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Available || result.RequestErrors != 1 || result.AverageRequestMS != 150 || result.MaxRequestMS != 200 {
		t.Fatalf("incorrect metrics: %+v", result)
	}
	if len(result.Intervals) != 1 || result.Intervals[0].Count != 1 || result.Intervals[0].FromSeconds != 0 {
		t.Fatalf("duplicates not removed: %+v", result.Intervals)
	}
	if len(result.Errors) != 1 || result.Errors[0].HTTPStatus != 429 || result.Errors[0].Message != "rate limited" {
		t.Fatalf("incorrect error mapping: %+v", result.Errors)
	}
	empty, err := repository.GetAnalytics(context.Background(), entity.Job{ID: jobID + 1})
	if err != nil || !empty.Available || empty.RequestErrors != 0 || len(empty.Intervals) != 0 || len(empty.Errors) != 0 {
		t.Fatalf("incorrect empty result: %+v %v", empty, err)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := repository.GetAnalytics(cancelled, entity.Job{ID: jobID}); err == nil {
		t.Fatal("cancelled context was ignored")
	}
}

func pointer[T any](value T) *T {
	return &value
}
