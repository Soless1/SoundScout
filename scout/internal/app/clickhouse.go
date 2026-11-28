package app

import (
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/Soless1/SoundScout/scout/internal/config"
)

const clickHouseTimeout = 3 * time.Second

func newClickHouseConnection(cfg *config.Config) (driver.Conn, error) {
	options, err := clickhouse.ParseDSN(cfg.ClickHouse.URL)
	if err != nil {
		return nil, err
	}
	options.Auth.Username = cfg.ClickHouse.User
	options.Auth.Password = cfg.ClickHouse.Password
	options.Auth.Database = "soundscout"
	options.DialTimeout = clickHouseTimeout
	options.ReadTimeout = clickHouseTimeout
	options.MaxOpenConns = 5
	options.MaxIdleConns = 2
	return clickhouse.Open(options)
}
