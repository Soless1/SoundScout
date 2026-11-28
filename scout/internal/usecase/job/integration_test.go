//go:build integration

package job_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/app"
	"github.com/Soless1/SoundScout/scout/internal/controller"
	catalogcontroller "github.com/Soless1/SoundScout/scout/internal/controller/catalog"
	jobcontroller "github.com/Soless1/SoundScout/scout/internal/controller/job"
	statisticscontroller "github.com/Soless1/SoundScout/scout/internal/controller/statistics"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	"github.com/Soless1/SoundScout/scout/internal/port"
	catalogRepository "github.com/Soless1/SoundScout/scout/internal/repository/catalog"
	jobRepository "github.com/Soless1/SoundScout/scout/internal/repository/job"
	"github.com/Soless1/SoundScout/scout/internal/repository/transactor"
	"github.com/Soless1/SoundScout/scout/internal/usecase/catalog"
	"github.com/Soless1/SoundScout/scout/internal/usecase/job"
	"github.com/Soless1/SoundScout/scout/internal/usecase/statistics"
	"github.com/Soless1/SoundScout/scout/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type soundCloudClient interface {
	Search(ctx context.Context, tag string, cursor string) (port.SearchPage, error)
	Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error)
}

type source struct {
	soundCloudClient
	active, maximum atomic.Int32
}

func (s *source) Search(ctx context.Context, tag, cursor string) (port.SearchPage, error) {
	if tag == "forbidden" {
		return port.SearchPage{}, entity.ErrSourceAccess
	}
	page, err := s.soundCloudClient.Search(ctx, tag, cursor)
	if len(page.Tracks) > 0 {
		page.Tracks = append(page.Tracks, page.Tracks[0])
	}
	return page, err
}

func (s *source) Profile(ctx context.Context, artist entity.Artist) (entity.Artist, error) {
	active := s.active.Add(1)
	defer s.active.Add(-1)
	for maximum := s.maximum.Load(); active > maximum; maximum = s.maximum.Load() {
		if s.maximum.CompareAndSwap(maximum, active) {
			break
		}
	}
	return s.soundCloudClient.Profile(ctx, artist)
}

type events struct {
	mu    sync.Mutex
	items []entity.Event
}

func (e *events) Publish(_ context.Context, event entity.Event) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.items = append(e.items, event)
	return nil
}

type unavailableAnalytics struct{}

func (unavailableAnalytics) GetAnalytics(context.Context, entity.Job) (entity.Analytics, error) {
	return entity.Analytics{}, fmt.Errorf("unavailable")
}

func TestPipeline(t *testing.T) {
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("set TEST_DATABASE_URL to a dedicated PostgreSQL test database")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := migrations.Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	jobs := jobRepository.NewPostgresRepository(pool)
	collection := catalogRepository.NewPostgresRepository(pool)
	source := &source{soundCloudClient: demo.NewClient(25 * time.Millisecond)}
	events := &events{}
	service := job.NewJobService(jobs, collection, transactor.NewTransactor(pool), source, events, zap.NewNop(), 5)
	defer func() {
		if err := service.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(app.NewHTTPHandler(controller.New(jobcontroller.NewJobServer(service, zap.NewNop()), catalogcontroller.NewCatalogServer(catalog.NewCatalogService(collection, jobs), zap.NewNop()), statisticscontroller.NewStatisticsServer(statistics.NewStatisticsService(jobs, unavailableAnalytics{}, zap.NewNop()), zap.NewNop()), pipelineAuth{}, pipelineAdmin{}), pool, "demo", "", 5))
	defer server.Close()
	call := func(method, path, body string, want int) map[string]any {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/v1"+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var value map[string]any
		if err := json.NewDecoder(response.Body).Decode(&value); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != want {
			t.Fatalf("%s %s: status=%d want=%d body=%v", method, path, response.StatusCode, want, value)
		}
		return value
	}
	await := func(id int64) entity.Job {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			item, err := service.GetJob(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if item.Status != entity.JobStatusRunning {
				return item
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("crawler did not finish")
		return entity.Job{}
	}
	call("POST", "/jobs", `{"tags":[],"track_limit":0}`, 400)
	call("POST", "/jobs", `{"tags":["x"],"track_limit":1,"unexpected":true}`, 400)
	call("POST", "/jobs", `{"tags":["x"],"track_limit":1} {}`, 400)
	call("GET", "/jobs?status=invalid", "", 400)
	call("GET", "/jobs?page=-1", "", 400)
	call("GET", "/jobs/9223372036854775807", "", 404)
	created := call("POST", "/jobs", `{"tags":[" HYPERPOP ","hyperpop","#madk1d"],"track_limit":30}`, 201)
	idText := created["id"].(string)
	var firstID int64
	if _, err := fmt.Sscan(idText, &firstID); err != nil {
		t.Fatal(err)
	}
	if len(created["tags"].([]any)) != 2 {
		t.Fatal("tags are not normalized and deduplicated")
	}
	call("POST", "/jobs/"+idText+"/start", "", 202)
	call("POST", "/jobs/"+idText+"/start", "", 202)
	second, err := service.CreateJob(ctx, []string{"electronic", "ambient"}, 30)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.StartJob(ctx, second.ID); err != nil {
		t.Fatal(err)
	}
	first, other := await(firstID), await(second.ID)
	if first.Status != entity.JobStatusCompleted || first.ProcessedTracks != 30 || first.MatchedTracks != 30 || first.CompletionReason != "limit_reached" || other.ProcessedTracks != 30 {
		t.Fatalf("incorrect terminal jobs: %+v %+v", first, other)
	}
	if source.maximum.Load() != 5 {
		t.Fatalf("want five concurrent profile operations, got %d", source.maximum.Load())
	}
	call("POST", "/jobs/"+idText+"/start", "", 409)
	artists := call("GET", "/jobs/"+idText+"/artists?has_contact=true", "", 200)
	if artists["total"].(float64) < 1 {
		t.Fatal("no contacts in demo results")
	}
	artistID := artists["items"].([]any)[0].(map[string]any)["id"].(string)
	tracks := call("GET", "/jobs/"+idText+"/artists/"+artistID+"/tracks", "", 200)
	if tracks["total"].(float64) < 1 {
		t.Fatal("missing artist tracks")
	}
	call("GET", "/jobs/"+idText+"/artists/9223372036854775807/tracks", "", 404)
	contacts := call("GET", "/jobs/"+idText+"/contacts", "", 200)
	if int64(contacts["total"].(float64)) != first.FoundContacts {
		t.Fatal("statistics and contacts disagree")
	}

	for _, bad := range []string{"min_followers=-1", "max_followers=abc", "min_followers=500&max_followers=10", "sort=unsafe", "max_followers=1.5"} {
		call("GET", "/jobs/"+idText+"/artists?"+bad, "", 400)
		call("GET", "/jobs/"+idText+"/contacts?"+bad, "", 400)
	}
	for _, kind := range []string{"artists", "contacts"} {
		filtered := call("GET", "/jobs/"+idText+"/"+kind+"?min_followers=25&max_followers=5000&sort=followers_desc&page_size=1", "", 200)
		if filtered["total"].(float64) < 2 {
			t.Fatalf("followers filter lost results: %v", filtered)
		}
		rows := filtered["items"].([]any)
		if len(rows) != 1 || rows[0].(map[string]any)["followers_count"].(float64) != 5000 {
			t.Fatalf("followers order or pagination failed: %v", filtered)
		}
		next := call("GET", "/jobs/"+idText+"/"+kind+"?min_followers=25&max_followers=5000&sort=followers_desc&page_size=1&page=2", "", 200)
		if next["total"] != filtered["total"] {
			t.Fatal("followers pagination changed total")
		}
		ascending := call("GET", "/jobs/"+idText+"/"+kind+"?min_followers=25&max_followers=5000&sort=followers_asc", "", 200)
		last := float64(-1)
		for _, raw := range ascending["items"].([]any) {
			count := raw.(map[string]any)["followers_count"].(float64)
			if count < 25 || count > 5000 || count < last {
				t.Fatal("followers filter or ascending order failed")
			}
			last = count
		}
		if _, err := pool.Exec(ctx, "UPDATE soundscout.artists SET followers_count=0 WHERE soundcloud_id='demo-artist-2'"); err != nil {
			t.Fatal(err)
		}
		zero := call("GET", "/jobs/"+idText+"/"+kind+"?max_followers=0", "", 200)
		if zero["total"].(float64) != 1 {
			t.Fatalf("zero follower count not retained: %v", zero)
		}
		if _, err := pool.Exec(ctx, "UPDATE soundscout.artists SET followers_count=25 WHERE soundcloud_id='demo-artist-2'"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, "UPDATE soundscout.artists SET followers_count=NULL WHERE soundcloud_id='demo-artist-2'"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"artists", "contacts"} {
		all := call("GET", "/jobs/"+idText+"/"+kind+"?sort=followers_desc", "", 200)
		rows := all["items"].([]any)
		if rows[len(rows)-1].(map[string]any)["followers_count"] != nil {
			t.Fatal("unknown followers not placed last")
		}
		bounded := call("GET", "/jobs/"+idText+"/"+kind+"?min_followers=0", "", 200)
		if bounded["total"].(float64) != all["total"].(float64)-1 {
			t.Fatal("unknown followers treated as zero")
		}
	}
	if _, err := pool.Exec(ctx, "UPDATE soundscout.artists SET followers_count=25 WHERE soundcloud_id='demo-artist-2'"); err != nil {
		t.Fatal(err)
	}

	stats := call("GET", "/jobs/"+idText+"/statistics", "", 200)
	if stats["analytics"].(map[string]any)["available"].(bool) {
		t.Fatal("expected graceful analytics degradation")
	}
	call("GET", "/jobs/"+idText+"/artists?has_contact=invalid", "", 400)
	unknown, _ := service.CreateJob(ctx, []string{"unknown-demo-tag"}, 10)
	_, _ = service.StartJob(ctx, unknown.ID)
	if item := await(unknown.ID); item.Status != entity.JobStatusCompleted || item.CompletionReason != "exhausted" || item.ProcessedTracks != 0 {
		t.Fatalf("incorrect empty search: %+v", item)
	}
	failed, _ := service.CreateJob(ctx, []string{"forbidden"}, 10)
	_, _ = service.StartJob(ctx, failed.ID)
	if item := await(failed.ID); item.Status != entity.JobStatusFailed || !strings.Contains(item.ErrorMessage, "SoundCloud") {
		t.Fatalf("incorrect failure: %+v", item)
	}
	cancelled, _ := service.CreateJob(ctx, []string{"independent"}, 240)
	_, _ = service.StartJob(ctx, cancelled.ID)
	time.Sleep(100 * time.Millisecond)
	if _, err := service.CancelJob(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	stopped := await(cancelled.ID)
	time.Sleep(100 * time.Millisecond)
	again, _ := service.GetJob(ctx, cancelled.ID)
	if stopped.Status != entity.JobStatusCancelled || stopped.ProcessedTracks == 0 || stopped.ProcessedTracks != again.ProcessedTracks {
		t.Fatalf("cancellation lost or changed results: %+v %+v", stopped, again)
	}
	if err := service.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	orphan, err := service.CreateJob(ctx, []string{"recovery"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.StartJob(ctx, orphan.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.RecoverJobs(ctx); err != nil {
		t.Fatal(err)
	}
	recovered, err := service.GetJob(ctx, orphan.ID)
	if err != nil || recovered.Status != entity.JobStatusFailed || recovered.ErrorMessage == "" {
		t.Fatalf("recovery failed: %+v %v", recovered, err)
	}
	persisted, err := service.GetJob(ctx, firstID)
	if err != nil || persisted.ProcessedTracks != first.ProcessedTracks {
		t.Fatalf("recovery changed completed results: %+v %v", persisted, err)
	}
	events.mu.Lock()
	defer events.mu.Unlock()
	seen := map[string]bool{}
	processed := int64(0)
	for _, event := range events.items {
		if seen[event.ID] {
			t.Fatal("duplicate event UUID")
		}
		seen[event.ID] = true
		if event.JobID == uint64(firstID) && event.Type == "track_processed" {
			processed++
		}
	}
	if processed != first.ProcessedTracks {
		t.Fatalf("processed event count %d differs from saved %d", processed, first.ProcessedTracks)
	}
}

// Pipeline tests exercise the crawler as an internal administrator.
// Authentication and isolation are covered by the dedicated auth integration test.
type pipelineAuth struct{}

func (pipelineAuth) Register(_ *http.ServeMux) {}

func (pipelineAuth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(entity.WithUser(r.Context(), entity.User{
			ID:   1,
			Role: entity.RoleAdmin,
		})))
	})
}

type pipelineAdmin struct{}

func (pipelineAdmin) Register(_ *http.ServeMux) {}
