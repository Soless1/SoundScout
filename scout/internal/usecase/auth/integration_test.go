//go:build integration

package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Soless1/SoundScout/scout/internal/adapter/password"
	"github.com/Soless1/SoundScout/scout/internal/adapter/soundcloud/demo"
	"github.com/Soless1/SoundScout/scout/internal/adapter/token"
	"github.com/Soless1/SoundScout/scout/internal/app"
	"github.com/Soless1/SoundScout/scout/internal/controller"
	admincontroller "github.com/Soless1/SoundScout/scout/internal/controller/admin"
	authcontroller "github.com/Soless1/SoundScout/scout/internal/controller/auth"
	catalogcontroller "github.com/Soless1/SoundScout/scout/internal/controller/catalog"
	jobcontroller "github.com/Soless1/SoundScout/scout/internal/controller/job"
	statisticscontroller "github.com/Soless1/SoundScout/scout/internal/controller/statistics"
	"github.com/Soless1/SoundScout/scout/internal/entity"
	catalogrepo "github.com/Soless1/SoundScout/scout/internal/repository/catalog"
	jobrepo "github.com/Soless1/SoundScout/scout/internal/repository/job"
	sessionrepo "github.com/Soless1/SoundScout/scout/internal/repository/session"
	"github.com/Soless1/SoundScout/scout/internal/repository/transactor"
	userrepo "github.com/Soless1/SoundScout/scout/internal/repository/user"
	adminusecase "github.com/Soless1/SoundScout/scout/internal/usecase/admin"
	authusecase "github.com/Soless1/SoundScout/scout/internal/usecase/auth"
	catalogusecase "github.com/Soless1/SoundScout/scout/internal/usecase/catalog"
	jobusecase "github.com/Soless1/SoundScout/scout/internal/usecase/job"
	statisticsusecase "github.com/Soless1/SoundScout/scout/internal/usecase/statistics"
	"github.com/Soless1/SoundScout/scout/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type events struct{}

func (events) Publish(context.Context, entity.Event) error {
	return nil
}

type analytics struct{}

func (analytics) GetAnalytics(context.Context, entity.Job) (entity.Analytics, error) {
	return entity.Analytics{
		Intervals: []entity.Interval{},
		Errors:    []entity.RequestError{},
	}, nil
}

func TestAuthenticationAndIsolation(t *testing.T) {
	address := os.Getenv("TEST_AUTH_DATABASE_URL")
	if address == "" {
		t.Skip("set TEST_AUTH_DATABASE_URL to a dedicated empty database")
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
	logger := zap.NewNop()
	users := userrepo.NewPostgresRepository(pool)
	sessions := sessionrepo.NewPostgresRepository(pool)
	tokens, err := token.NewManager(token.Random(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	auth, err := authusecase.NewAuthService(users, sessions, tokens, password.NewHasher(), time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	adminPassword := "integration-only-admin-password"
	if err = auth.Bootstrap(ctx, "admin", adminPassword); err != nil {
		t.Fatal(err)
	}
	jobs := jobrepo.NewPostgresRepository(pool)
	catalog := catalogrepo.NewPostgresRepository(pool)
	service := jobusecase.NewJobService(jobs, catalog, transactor.NewTransactor(pool), demo.NewClient(50*time.Millisecond), events{}, logger, 5)
	defer func() {
		if err := service.Stop(ctx); err != nil {
			t.Error(err)
		}
	}()
	api := controller.New(
		jobcontroller.NewJobServer(service, logger),
		catalogcontroller.NewCatalogServer(catalogusecase.NewCatalogService(catalog, jobs), logger),
		statisticscontroller.NewStatisticsServer(statisticsusecase.NewStatisticsService(jobs, analytics{}, logger), logger),
		authcontroller.NewAuthServer(auth, logger, "http://localhost:5173", true),
		admincontroller.NewAdminServer(adminusecase.NewAdminService(users), logger),
	)
	server := httptest.NewTLSServer(app.NewHTTPHandler(api, pool, "demo", "http://localhost:5173", 5))
	defer server.Close()
	newClient := func() *http.Client {
		client := &http.Client{Transport: server.Client().Transport}
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		client.Jar = jar
		client.Timeout = 10 * time.Second
		return client
	}
	call := func(client *http.Client, access, method, path string, body any, want int, result any) []*http.Cookie {
		t.Helper()
		var reader io.Reader
		if body != nil {
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = bytes.NewReader(data)
		}
		req, err := http.NewRequest(method, server.URL+"/api/v1"+path, reader)
		if err != nil {
			t.Fatal(err)
		}
		if access != "" {
			req.Header.Set("Authorization", "Bearer "+access)
		}
		req.Header.Set("Content-Type", "application/json")
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != want {
			t.Fatalf("%s %s: got %d, want %d; %s", method, path, response.StatusCode, want, data)
		}
		if strings.Contains(string(data), "password_hash") || strings.Contains(string(data), "refresh_token") {
			t.Fatalf("secret exposed: %s", data)
		}
		if result != nil {
			if err := json.Unmarshal(data, result); err != nil {
				t.Fatal(err)
			}
		}
		return response.Cookies()
	}
	adminClient, aClient, bClient := newClient(), newClient(), newClient()
	var admin, a, b entity.Credentials
	call(aClient, "", "GET", "/jobs", nil, 401, nil)
	call(adminClient, "", "POST", "/auth/login", map[string]string{"login": "admin", "password": adminPassword}, 200, &admin)
	call(aClient, "", "POST", "/auth/register", map[string]string{"login": "alice", "password": "alice-long-password", "role": "admin"}, 400, nil)
	cookies := call(aClient, "", "POST", "/auth/register", map[string]string{"login": "alice-" + token.Random()[:8], "password": "alice-long-password"}, 201, &a)
	call(bClient, "", "POST", "/auth/register", map[string]string{"login": "bob-" + token.Random()[:8], "password": "bob-long-password"}, 201, &b)
	if a.User.Role != entity.RoleUser || b.User.Role != entity.RoleUser {
		t.Fatal("registration granted admin")
	}
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("unsafe refresh cookie: %+v", cookies)
	}
	oldRefresh := cookies[0].Value
	csrf, err := http.NewRequest("POST", server.URL+"/api/v1/auth/refresh", nil)
	if err != nil {
		t.Fatal(err)
	}
	csrf.Header.Set("Origin", "https://untrusted.example")
	csrfResponse, err := aClient.Do(csrf)
	if err != nil {
		t.Fatal(err)
	}
	_ = csrfResponse.Body.Close()
	if csrfResponse.StatusCode != 403 {
		t.Fatal("cross-origin refresh accepted")
	}
	var item struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
	}
	call(aClient, a.AccessToken, "POST", "/jobs", map[string]any{"tags": []string{"hyperpop"}, "track_limit": 1000}, 201, &item)
	if item.UserID != fmt.Sprint(a.User.ID) {
		t.Fatal("wrong owner")
	}
	for _, path := range []string{"", "/artists", "/artists/1/tracks", "/contacts", "/statistics"} {
		call(bClient, b.AccessToken, "GET", "/jobs/"+item.ID+path, nil, 404, nil)
	}
	for _, action := range []string{"start", "cancel"} {
		call(bClient, b.AccessToken, "POST", "/jobs/"+item.ID+"/"+action, nil, 404, nil)
	}
	var listing struct {
		Total int64 `json:"total"`
	}
	call(bClient, b.AccessToken, "GET", "/jobs", nil, 200, &listing)
	if listing.Total != 0 {
		t.Fatal("foreign jobs in history")
	}
	call(adminClient, admin.AccessToken, "GET", "/jobs/"+item.ID, nil, 200, nil)
	call(aClient, a.AccessToken, "GET", "/admin/users", nil, 403, nil)
	call(adminClient, admin.AccessToken, "POST", "/admin/users/1", map[string]any{"role": "user", "blocked": false}, 409, nil)
	call(adminClient, admin.AccessToken, "POST", "/admin/limits", entity.SearchLimits{
		SeedLimit:       2,
		TracksPerArtist: 2,
		ProfileLimit:    3,
		ConcurrentJobs:  1,
	}, 200, nil)
	call(aClient, a.AccessToken, "POST", "/jobs", map[string]any{"tags": []string{"hyperpop"}, "crawl_mode": "graph", "seed_artist_limit": 2, "tracks_per_artist": 2, "profile_limit": 4}, 409, nil)
	// Two simultaneous starts for one owner must not exceed the configured limit.
	var second struct {
		ID string `json:"id"`
	}
	call(aClient, a.AccessToken, "POST", "/jobs", map[string]any{"tags": []string{"hyperpop"}, "track_limit": 1000}, 201, &second)
	statuses := make(chan int, 2)
	var group sync.WaitGroup
	for _, id := range []string{item.ID, second.ID} {
		group.Add(1)
		go func(id string) {
			defer group.Done()
			req, err := http.NewRequest("POST", server.URL+"/api/v1/jobs/"+id+"/start", nil)
			if err != nil {
				statuses <- 0
				return
			}
			req.Header.Set("Authorization", "Bearer "+a.AccessToken)
			response, err := aClient.Do(req)
			if err != nil {
				statuses <- 0
				return
			}
			defer response.Body.Close()
			statuses <- response.StatusCode
		}(id)
	}
	group.Wait()
	firstStatus, secondStatus := <-statuses, <-statuses
	if !((firstStatus == 202 && secondStatus == 409) || (firstStatus == 409 && secondStatus == 202)) {
		t.Fatalf("parallel limit: %d %d", firstStatus, secondStatus)
	}
	call(adminClient, admin.AccessToken, "POST", "/jobs/"+item.ID+"/cancel", nil, 200, nil)
	call(adminClient, admin.AccessToken, "POST", "/jobs/"+second.ID+"/cancel", nil, 200, nil)
	var renewed entity.Credentials
	call(aClient, "", "POST", "/auth/refresh", nil, 200, &renewed)
	if renewed.AccessToken == "" {
		t.Fatal("refresh returned no access JWT")
	}
	replay := newClient()
	req, _ := http.NewRequest("POST", server.URL+"/api/v1/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  "soundscout_refresh",
		Value: oldRefresh,
	})
	response, err := replay.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal("refresh token replay accepted")
	}
	// A role change is effective even for an already-issued JWT.
	call(adminClient, admin.AccessToken, "POST", "/admin/users/"+fmt.Sprint(b.User.ID), map[string]any{"role": "admin", "blocked": false}, 200, nil)
	call(bClient, b.AccessToken, "GET", "/admin/users", nil, 200, nil)
	call(adminClient, admin.AccessToken, "POST", "/admin/users/"+fmt.Sprint(b.User.ID), map[string]any{"role": "user", "blocked": false}, 200, nil)
	call(bClient, b.AccessToken, "GET", "/admin/users", nil, 403, nil)
	call(adminClient, admin.AccessToken, "POST", "/admin/users/"+fmt.Sprint(b.User.ID), map[string]any{"role": "user", "blocked": true}, 200, nil)
	call(bClient, b.AccessToken, "GET", "/jobs", nil, 401, nil)
	call(bClient, "", "POST", "/auth/refresh", nil, 401, nil)
	call(aClient, "", "POST", "/auth/logout", nil, 200, nil)
	call(aClient, renewed.AccessToken, "GET", "/jobs", nil, 401, nil)
	call(aClient, "", "POST", "/auth/refresh", nil, 401, nil)
}
