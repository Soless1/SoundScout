package config

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v10"
)

const (
	SourceDemo    = "demo"
	SourceLive    = "live"
	SourceBrowser = "browser"
	WorkerCount   = 5
)

type (
	Config struct {
		Auth struct {
			JWTSecret       string        `env:"AUTH_JWT_SECRET"`
			AccessLifetime  time.Duration `env:"AUTH_ACCESS_LIFETIME" envDefault:"15m"`
			RefreshLifetime time.Duration `env:"AUTH_REFRESH_LIFETIME" envDefault:"168h"`
			CookieSecure    bool          `env:"AUTH_COOKIE_SECURE" envDefault:"false"`
			AdminLogin      string        `env:"AUTH_ADMIN_LOGIN" envDefault:"admin"`
			AdminPassword   string        `env:"AUTH_ADMIN_PASSWORD"`
		}

		HTTP struct {
			Port            string        `env:"HTTP_PORT" envDefault:"8080"`
			ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
			AllowedOrigin   string        `env:"HTTP_ALLOWED_ORIGIN" envDefault:"http://localhost:5173"`
		}

		PG struct {
			Host     string `env:"POSTGRES_HOST" envDefault:"localhost"`
			Port     string `env:"POSTGRES_PORT" envDefault:"5432"`
			DB       string `env:"POSTGRES_DB" envDefault:"soundscout"`
			User     string `env:"POSTGRES_USER" envDefault:"soundscout"`
			Password string `env:"POSTGRES_PASSWORD" envDefault:"soundscout"`

			HealthCheckPeriod time.Duration `env:"POSTGRES_HEALTH_CHECK_PERIOD" envDefault:"30s"`
			MaxConnIdleTime   time.Duration `env:"POSTGRES_MAX_CONN_IDLE_TIME" envDefault:"5m"`
			MaxConnLifetime   time.Duration `env:"POSTGRES_MAX_CONN_LIFETIME" envDefault:"0s"`
			MaxConns          int32         `env:"POSTGRES_MAX_CONNS" envDefault:"8"`
			MinConns          int32         `env:"POSTGRES_MIN_CONNS" envDefault:"1"`
		}

		Crawler struct {
			Workers int `env:"CRAWLER_WORKERS" envDefault:"5"`
		}

		SoundCloud struct {
			Mode             string        `env:"SOUNDCLOUD_MODE" envDefault:"demo"`
			AccessToken      string        `env:"SOUNDCLOUD_ACCESS_TOKEN"`
			ClientID         string        `env:"SOUNDCLOUD_CLIENT_ID"`
			ClientSecret     string        `env:"SOUNDCLOUD_CLIENT_SECRET"`
			Timeout          time.Duration `env:"SOUNDCLOUD_TIMEOUT" envDefault:"10s"`
			RPS              float64       `env:"SOUNDCLOUD_RPS" envDefault:"2"`
			Retries          int           `env:"SOUNDCLOUD_RETRIES" envDefault:"3"`
			DemoDelay        time.Duration `env:"SOUNDCLOUD_DEMO_DELAY" envDefault:"120ms"`
			BrowserPath      string        `env:"SOUNDCLOUD_BROWSER_PATH"`
			BrowserTimeout   time.Duration `env:"SOUNDCLOUD_BROWSER_TIMEOUT" envDefault:"30s"`
			BrowserNoSandbox bool          `env:"SOUNDCLOUD_BROWSER_NO_SANDBOX" envDefault:"false"`
		}

		Kafka struct {
			Brokers string `env:"KAFKA_BROKERS" envDefault:"localhost:29092"`
			Topic   string `env:"KAFKA_EVENTS_TOPIC" envDefault:"soundscout.events"`
		}

		ClickHouse struct {
			URL      string `env:"CLICKHOUSE_URL" envDefault:"http://localhost:8123"`
			User     string `env:"CLICKHOUSE_USER" envDefault:"soundscout"`
			Password string `env:"CLICKHOUSE_PASSWORD" envDefault:"soundscout"`
		}
	}
)

func (c *Config) ConstructPostgresURL() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.PG.User, c.PG.Password),
		Host:     net.JoinHostPort(c.PG.Host, c.PG.Port),
		Path:     "/" + c.PG.DB,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

func (c *Config) KafkaBrokerAddrs() []string {
	parts := strings.Split(c.Kafka.Brokers, ",")
	brokers := make([]string, 0, len(parts))
	for _, part := range parts {
		if broker := strings.TrimSpace(part); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	return brokers
}

func New() (*Config, error) {
	var cfg Config

	err := env.Parse(&cfg)
	if err != nil {
		return nil, err
	}
	if cfg.SoundCloud.Mode != SourceDemo && cfg.SoundCloud.Mode != SourceLive && cfg.SoundCloud.Mode != SourceBrowser {
		return nil, errors.New("SOUNDCLOUD_MODE must be demo, live or browser")
	}
	if cfg.SoundCloud.Mode == SourceLive && cfg.SoundCloud.AccessToken == "" && (cfg.SoundCloud.ClientID == "" || cfg.SoundCloud.ClientSecret == "") {
		return nil, errors.New("configure SoundCloud access token or client credentials for live mode")
	}
	if cfg.SoundCloud.Timeout <= 0 || cfg.SoundCloud.Timeout > 10*time.Second || cfg.SoundCloud.RPS <= 0 || cfg.SoundCloud.Retries < 0 {
		return nil, errors.New("invalid SoundCloud timeout, rate or retry configuration")
	}
	if cfg.SoundCloud.BrowserTimeout <= 0 || cfg.SoundCloud.BrowserTimeout > 2*time.Minute {
		return nil, errors.New("browser timeout must be between zero and two minutes")
	}
	if cfg.Crawler.Workers != WorkerCount || cfg.SoundCloud.DemoDelay < 0 || cfg.SoundCloud.DemoDelay > cfg.SoundCloud.Timeout {
		return nil, errors.New("configure five crawler workers and a demo delay within the request timeout")
	}
	if len(cfg.KafkaBrokerAddrs()) == 0 || cfg.Kafka.Topic == "" {
		return nil, errors.New("kafka brokers and events topic are required")
	}
	return &cfg, nil
}
