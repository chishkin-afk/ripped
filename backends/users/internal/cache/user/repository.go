package userredis

import (
	"context"
	"log/slog"
	"time"
	"uuid"

	"github.com/chishkin-afk/ripped/backends/users/internal/domain/user"
	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Set(ctx context.Context, key string, value any, exp time.Duration) *redis.StatusCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	TxPipeline() redis.Pipeliner
	Watch(
		ctx context.Context,
		fn func(*redis.Tx) error,
		keys ...string,
	) error
}

type Repository struct {
	log   *slog.Logger
	cache Cache
}

func New(log *slog.Logger, cache Cache) *Repository {
	return &Repository{
		log:   log,
		cache: cache,
	}
}

func (r *Repository) VerifyAndConsume(ctx context.Context, code string, email user.Email) error {
	panic("not implemented")
}

func (r *Repository) SaveCode(ctx context.Context, code string, email user.Email) error {
	panic("not implemented")
}

func (r *Repository) Save(ctx context.Context, usr *user.User) error {
	panic("not implemented")
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	panic("not implemented")
}

func (r *Repository) Get(ctx context.Context, id uuid.UUID) error {
	panic("not implemented")
}
