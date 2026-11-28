package analytics

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/Soless1/SoundScout/scout/internal/entity"
)

const requestTimeout = 3 * time.Second

//go:embed queries.sql
var queries string

type clickhouseRepository struct {
	connection driver.Conn
}

type metricsRow struct {
	Errors  uint64  `ch:"errors"`
	Average float64 `ch:"average"`
	Maximum uint32  `ch:"maximum"`
	Updated string  `ch:"updated"`
}

type intervalRow struct {
	FromSeconds int64  `ch:"from_seconds"`
	Count       uint64 `ch:"count"`
}

type errorRow struct {
	OccurredAt string `ch:"occurred_at"`
	EntityID   string `ch:"entity_id"`
	HTTPStatus uint16 `ch:"http_status"`
	Message    string `ch:"message"`
}

func NewClickHouseRepository(connection driver.Conn) *clickhouseRepository {
	return &clickhouseRepository{connection: connection}
}

func (r *clickhouseRepository) GetAnalytics(ctx context.Context, job entity.Job) (entity.Analytics, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	processedEvent := "track_processed"
	if job.CrawlMode == entity.CrawlGraph {
		processedEvent = "profile_processed"
	}
	parameters := clickhouse.Parameters{"job_id": strconv.FormatInt(job.ID, 10), "processed_event": processedEvent}
	if job.StartedAt != nil {
		parameters["started_at"] = job.StartedAt.UTC().Format("2006-01-02 15:04:05")
	}
	ctx = clickhouse.Context(ctx, clickhouse.WithParameters(parameters))
	result := entity.Analytics{
		Intervals: []entity.Interval{},
		Errors:    []entity.RequestError{},
	}
	var metrics metricsRow
	if err := r.connection.QueryRow(ctx, query("GetMetrics")).ScanStruct(&metrics); err != nil {
		return result, fmt.Errorf("get analytics metrics: %w", err)
	}
	result.RequestErrors = int64(metrics.Errors)
	result.AverageRequestMS = metrics.Average
	result.MaxRequestMS = metrics.Maximum
	result.UpdatedAt = metrics.Updated
	if job.StartedAt != nil {
		var rows []intervalRow
		if err := r.connection.Select(ctx, &rows, query("ListIntervals")); err != nil {
			return result, fmt.Errorf("list analytics intervals: %w", err)
		}
		for _, row := range rows {
			result.Intervals = append(result.Intervals, entity.Interval{
				FromSeconds: row.FromSeconds,
				Count:       int64(row.Count),
			})
		}
	}
	var errors []errorRow
	if err := r.connection.Select(ctx, &errors, query("ListErrors")); err != nil {
		return result, fmt.Errorf("list analytics errors: %w", err)
	}
	for _, row := range errors {
		result.Errors = append(result.Errors, entity.RequestError(row))
	}
	result.Available = true
	return result, nil
}

func query(name string) string {
	for _, statement := range strings.Split(queries, "-- name: ")[1:] {
		header, body, _ := strings.Cut(statement, "\n")
		if strings.Fields(header)[0] == name {
			return strings.TrimSuffix(strings.TrimSpace(body), ";")
		}
	}
	panic("unknown analytics query: " + name)
}
