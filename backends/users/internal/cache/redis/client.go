package redisclient

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	"github.com/redis/go-redis/v9"
)

const (
	pingTimeout = 5 * time.Second
)

var (
	ErrEmptyCacheConfig = errors.New("config")
)

func NewClient(ctx context.Context, cfg *config.Cache) (*redis.Client, error) {
	if cfg == nil {
		return nil, ErrEmptyCacheConfig
	}

	client := redis.NewClient(getOpts(cfg))

	pingContext, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()

	if err := client.Ping(pingContext).Err(); err != nil {
		return nil, fmt.Errorf("can't ping redis: %w", err)
	}

	return client, nil
}

func getOpts(cfg *config.Cache) *redis.Options {
	return &redis.Options{
		Addr: fmt.Sprintf("%s:%d",
			cfg.Redis.Host,
			cfg.Redis.Port,
		),
		Username: cfg.Redis.Credentials.User,
		Password: cfg.Redis.Credentials.Password,
		DB:       cfg.Redis.DB,
	}
}
