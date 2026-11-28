package app

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	adapterkafka "github.com/Soless1/SoundScout/scout/internal/adapter/events/kafka"
	"github.com/Soless1/SoundScout/scout/internal/adapter/password"
	"github.com/Soless1/SoundScout/scout/internal/adapter/token"
	"github.com/Soless1/SoundScout/scout/internal/config"
	"github.com/Soless1/SoundScout/scout/internal/controller"
	admincontroller "github.com/Soless1/SoundScout/scout/internal/controller/admin"
	authcontroller "github.com/Soless1/SoundScout/scout/internal/controller/auth"
	catalogcontroller "github.com/Soless1/SoundScout/scout/internal/controller/catalog"
	jobcontroller "github.com/Soless1/SoundScout/scout/internal/controller/job"
	statisticscontroller "github.com/Soless1/SoundScout/scout/internal/controller/statistics"
	analyticsrepo "github.com/Soless1/SoundScout/scout/internal/repository/analytics"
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
	scoutmigrations "github.com/Soless1/SoundScout/scout/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	startupTimeout    = 30 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 20 * time.Second
)

func Run(logger *zap.Logger, cfg *config.Config) {
	signalCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	group, ctx := errgroup.WithContext(signalCtx)

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	defer cancelStartup()

	pool, err := newPostgresPool(startupCtx, cfg)
	if err != nil {
		logger.Error("failed to initialize PostgreSQL", zap.Error(err))
		return
	}
	defer pool.Close()

	lock, err := acquireInstanceLock(startupCtx, pool)
	if err != nil {
		logger.Error("failed to acquire SoundScout instance lock", zap.Error(err))
		return
	}
	defer releaseInstanceLock(lock)

	if err2 := scoutmigrations.Run(startupCtx, pool); err2 != nil {
		logger.Error("failed to run SoundScout migrations", zap.Error(err2))
		return
	}
	jobTransactor := transactor.NewTransactor(pool)
	tokenManager, err := token.NewManager(cfg.Auth.JWTSecret, cfg.Auth.AccessLifetime)
	if err != nil {
		logger.Error("failed to configure JWT", zap.Error(err))
		return
	}
	userRepo := userrepo.NewPostgresRepository(pool)
	sessionRepo := sessionrepo.NewPostgresRepository(pool)
	authService, err := authusecase.NewAuthService(userRepo, sessionRepo, tokenManager, password.NewHasher(), cfg.Auth.AccessLifetime, cfg.Auth.RefreshLifetime)
	if err != nil {
		logger.Error("failed to initialize authentication", zap.Error(err))
		return
	}
	if err2 := authService.Bootstrap(startupCtx, cfg.Auth.AdminLogin, cfg.Auth.AdminPassword); err2 != nil {
		logger.Error("failed to initialize administrator", zap.Error(err2))
		return
	}
	adminService := adminusecase.NewAdminService(userRepo)

	publisher := adapterkafka.NewPublisher(cfg.KafkaBrokerAddrs(), cfg.Kafka.Topic, logger)
	defer func() {
		if err2 := publisher.Close(); err2 != nil {
			logger.Error("failed to close Kafka writer", zap.Error(err2))
		}
	}()

	source, closeSource, err := newSoundCloudClient(ctx, cfg)
	if err != nil {
		logger.Error("failed to initialize SoundCloud client", zap.Error(err))
		return
	}
	defer closeSource()

	clickHouse, err := newClickHouseConnection(cfg)
	if err != nil {
		logger.Error("failed to initialize ClickHouse", zap.Error(err))
		return
	}
	defer func() {
		_ = clickHouse.Close()
	}()

	jobRepo := jobrepo.NewPostgresRepository(pool)
	catalogRepo := catalogrepo.NewPostgresRepository(pool)
	analyticsRepo := analyticsrepo.NewClickHouseRepository(clickHouse)

	jobService := jobusecase.NewJobService(jobRepo, catalogRepo, jobTransactor, source, publisher, logger, cfg.Crawler.Workers)
	catalogService := catalogusecase.NewCatalogService(catalogRepo, jobRepo)
	statisticsService := statisticsusecase.NewStatisticsService(jobRepo, analyticsRepo, logger)

	if err := jobService.RecoverJobs(startupCtx); err != nil {
		logger.Error("failed to recover SoundScout jobs", zap.Error(err))
		return
	}

	jobServer := jobcontroller.NewJobServer(jobService, logger)
	catalogServer := catalogcontroller.NewCatalogServer(catalogService, logger)
	statisticsServer := statisticscontroller.NewStatisticsServer(statisticsService, logger)
	authServer := authcontroller.NewAuthServer(authService, logger, cfg.HTTP.AllowedOrigin, cfg.Auth.CookieSecure)
	adminServer := admincontroller.NewAdminServer(adminService, logger)
	api := controller.New(jobServer, catalogServer, statisticsServer, authServer, adminServer)

	publishCtx, stopPublisher := context.WithCancel(context.Background())
	publisherDone := make(chan struct{})
	go func() {
		defer close(publisherDone)
		_ = publisher.Run(publishCtx)
	}()
	defer func() {
		stopPublisher()
		<-publisherDone
	}()

	group.Go(func() error {
		return runRest(ctx, logger, cfg, api, pool)
	})
	if err := group.Wait(); err != nil {
		logger.Error("SoundScout server stopped with an error", zap.Error(err))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := jobService.Stop(shutdownCtx); err != nil {
		logger.Error("failed to stop crawler workers", zap.Error(err))
	}
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config, api *controller.API, pool *pgxpool.Pool) error {
	port := ":" + cfg.HTTP.Port
	server := &http.Server{
		Addr:              port,
		Handler:           NewHTTPHandler(api, pool, cfg.SoundCloud.Mode, cfg.HTTP.AllowedOrigin, cfg.Crawler.Workers),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       time.Minute,
	}
	shutdownErr := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			_ = server.Close()
		}
		shutdownErr <- err
	}()

	logger.Info("REST server is listening", zap.String("port", cfg.HTTP.Port), zap.String("source_mode", cfg.SoundCloud.Mode))

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	if ctx.Err() != nil {
		if err := <-shutdownErr; err != nil {
			return err
		}
	}
	return nil
}
