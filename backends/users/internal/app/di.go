package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/chishkin-afk/ripped/backends/shared/log"
	redisclient "github.com/chishkin-afk/ripped/backends/users/internal/cache/redis"
	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	pgclient "github.com/chishkin-afk/ripped/backends/users/internal/persistence/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type DI struct {
	cfg *config.Config
	log *slog.Logger

	db    *pgxpool.Pool
	cache *redis.Client
}

// Config initializes the configuration once
// and subsequently simply returns a pointer to the user.
//
// Callig di.Config() means that all the env variables was loaded
func (di *DI) Config() *config.Config {
	if di.cfg == nil {
		cfg, err := config.ParseConfig(os.Getenv("APP_CONFIG_PATH"))
		if err != nil {
			slog.Error("can't load config",
				slog.String("error", err.Error()),
			)
			os.Exit(1)
		}

		di.cfg = cfg
	}

	return di.cfg
}

// Log initializes slog.Logger with a custom handler once
// and simply returns a pointer to the same structure to the user.
func (di *DI) Log() *slog.Logger {
	if di.log == nil {
		di.log = log.New(di.Config().App.Env)
	}

	return di.log
}

func (di *DI) DB(ctx context.Context) *pgxpool.Pool {
	if di.db == nil {
		db, err := pgclient.NewPool(ctx, &di.Config().Persistence)
		if err != nil {
			slog.Error("can't load db",
				slog.String("error", err.Error()),
			)
			os.Exit(1)
		}

		Add(func(ctx context.Context) error {
			done := make(chan struct{})

			go func() {
				defer close(done)
				db.Close()
			}()

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-done:
				return nil
			}
		})

		di.db = db
	}

	return di.db
}

func (di *DI) Cache(ctx context.Context) *redis.Client {
	if di.cache == nil {
		client, err := redisclient.NewClient(ctx, &di.Config().Cache)
		if err != nil {
			slog.Error("can't load redis client",
				slog.String("error", err.Error()),
			)
			os.Exit(1)
		}

		Add(func(ctx context.Context) error {
			errCh := make(chan error, 1)

			go func() {
				defer close(errCh)

				if err := client.Close(); err != nil {
					errCh <- err
				}
			}()

			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-errCh:
				return err
			}
		})

		di.cache = client
	}

	return di.cache
}
