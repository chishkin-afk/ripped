package pgclient

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pingTimeout = 5 * time.Second
)

var (
	ErrEmptyPersisenceConfig = errors.New("persistence config is nil")
)

func NewPool(ctx context.Context, cfg *config.Persistence) (*pgxpool.Pool, error) {
	if cfg == nil {
		return nil, ErrEmptyPersisenceConfig
	}

	cfgPool, err := pgxpool.ParseConfig(getDataSourceName(cfg))
	if err != nil {
		return nil, fmt.Errorf("can't parse pool config: %w", err)
	}

	cfgPool.MaxConns = int32(cfg.Postgres.Conns.Max)
	cfgPool.MaxConnIdleTime = cfg.Postgres.Conns.MaxIdleTime
	cfgPool.MaxConnLifetime = cfg.Postgres.Conns.MaxLifetime

	pool, err := pgxpool.NewWithConfig(ctx, cfgPool)
	if err != nil {
		return nil, fmt.Errorf("can't create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("can't ping pool: %w", err)
	}

	return pool, nil
}

func Migrate(cfg *config.Persistence) error {
	if cfg == nil {
		return ErrEmptyPersisenceConfig
	}

	m, err := migrate.New("file://"+filepath.Clean(cfg.MigrationsPath), getDataSourceName(cfg))
	if err != nil {
		return fmt.Errorf("can't create migration: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("can't up migrations: %w", err)
	}

	return nil
}

func getDataSourceName(cfg *config.Persistence) string {
	if cfg == nil {
		return ""
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Postgres.Credentials.User,
		cfg.Postgres.Credentials.Password,
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.DB,
		cfg.Postgres.SSLMode,
	)
}
