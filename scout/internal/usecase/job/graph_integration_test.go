//go:build integration

package job_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/app"
	"github.com/Soless1/SoundScout/scout/internal/controller"
	catalogcontroller "github.com/Soless1/SoundScout/scout/internal/controller/catalog"
	jobcontroller "github.com/Soless1/SoundScout/scout/internal/controller/job"
	statisticscontroller "github.com/Soless1/SoundScout/scout/internal/controller/statistics"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	catalogrepo "github.com/Soless1/SoundScout/scout/internal/repository/catalog"
	jobrepo "github.com/Soless1/SoundScout/scout/internal/repository/job"
	"github.com/Soless1/SoundScout/scout/internal/repository/transactor"
	"github.com/Soless1/SoundScout/scout/internal/usecase/catalog"
	"github.com/Soless1/SoundScout/scout/internal/usecase/job"
	"github.com/Soless1/SoundScout/scout/internal/usecase/statistics"
	"github.com/Soless1/SoundScout/scout/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func TestGraphPipeline(t *testing.T) {
	address := os.Getenv("TEST_DATABASE_URL")
	if address == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err = migrations.Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	jobs := jobrepo.NewPostgresRepository(pool)
	collection := catalogrepo.NewPostgresRepository(pool)
	svc := job.NewJobService(jobs, collection, transactor.NewTransactor(pool), demo.NewClient(10*time.Millisecond), &events{}, zap.NewNop(), 5)
	defer func() {
		if err := svc.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	server := httptest.NewServer(app.NewHTTPHandler(controller.New(jobcontroller.NewJobServer(svc, zap.NewNop()), catalogcontroller.NewCatalogServer(catalog.NewCatalogService(collection, jobs), zap.NewNop()), statisticscontroller.NewStatisticsServer(statistics.NewStatisticsService(jobs, unavailableAnalytics{}, zap.NewNop()), zap.NewNop()), pipelineAuth{}, pipelineAdmin{}), pool, "demo", "", 5))
	defer server.Close()
	for _, options := range [][2]int{{0, 1}, {101, 1}, {1, 0}, {1, 21}} {
		if _, err = svc.CreateGraphJob(ctx, []string{"hyperpop"}, options[0], options[1], 0, false); err == nil {
			t.Fatal("invalid N/M accepted")
		}
	}
	item, err := svc.CreateGraphJob(ctx, []string{"hyperpop"}, 2, 2, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if item.CrawlMode != "graph" || item.SeedArtistLimit != 2 || item.TracksPerArtist != 2 {
		t.Fatalf("options not saved: %+v", item)
	}
	if _, err = svc.StartJob(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		item, err = svc.GetJob(ctx, item.ID)
		if err != nil {
			t.Fatal(err)
		}
		if item.Status != "running" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if item.Status != "completed" || item.ProcessedTracks != 4 || item.ProcessedProfiles != 6 || item.FoundArtists != 6 || item.FoundContacts != 6 || item.FailedProfiles != 0 {
		t.Fatalf("graph traversal lost or repeated vertices: %+v", item)
	}
	artists, total, err := collection.ListArtists(ctx, entity.ResultFilter{
		JobID: item.ID,
		Page:  1,
		Size:  50,
		Tag:   "hyperpop",
	})
	if err != nil || total != 6 {
		t.Fatalf("graph profiles not in catalog: %+v %v", artists, err)
	}
	contacts, total, err := collection.ListContacts(ctx, entity.ResultFilter{
		JobID: item.ID,
		Page:  1,
		Size:  50,
	})
	if err != nil || total != 6 || len(contacts) != 6 {
		t.Fatalf("graph contacts not linked to job: %+v %v", contacts, err)
	}
	origins := map[string]int{}
	withoutTracks := 0
	for _, a := range artists {
		origins[a.OriginKind]++
		if a.OriginURL == "" {
			t.Fatal("profile origin URL missing")
		}
		if a.TrackCount == 0 {
			withoutTracks++
		}
	}
	if origins["search"] != 2 || origins["comment"] != 2 || origins["follower"] != 2 {
		t.Fatalf("graph edges lost: %v", origins)
	}
	if withoutTracks != 4 {
		t.Fatalf("people without tracks were not saved: %d", withoutTracks)
	}
	response, err := http.Get(server.URL + "/api/v1/config")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	limited, err := svc.CreateGraphJob(ctx, []string{"hyperpop"}, 2, 2, 3, false)
	if err != nil {
		t.Fatal(err)
	}
	if limited.ProfileLimit != 3 {
		t.Fatalf("profile limit not saved: %+v", limited)
	}
	if _, err = svc.StartJob(ctx, limited.ID); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		limited, err = svc.GetJob(ctx, limited.ID)
		if err != nil {
			t.Fatal(err)
		}
		if limited.Status != entity.JobStatusRunning {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if limited.Status != entity.JobStatusCompleted || limited.ProcessedProfiles != 3 || limited.CompletionReason != "limit_reached" {
		t.Fatalf("profile limit not respected: %+v", limited)
	}
	cancelled, err := svc.CreateGraphJob(ctx, []string{"hyperpop"}, 12, 20, 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.StartJob(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(40 * time.Millisecond)
	before, err := svc.CancelJob(ctx, cancelled.ID)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	after, err := svc.GetJob(ctx, cancelled.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != "cancelled" || after.ProcessedProfiles != before.ProcessedProfiles || after.ProcessedTracks != before.ProcessedTracks {
		t.Fatalf("graph cancellation did not stop writes: %+v %+v", before, after)
	}
}
