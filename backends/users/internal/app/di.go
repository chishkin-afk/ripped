package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/chishkin-afk/ripped/backends/shared/log"
	"github.com/chishkin-afk/ripped/backends/users/internal/application/services"
	redisclient "github.com/chishkin-afk/ripped/backends/users/internal/cache/redis"
	userredis "github.com/chishkin-afk/ripped/backends/users/internal/cache/user"
	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	pgclient "github.com/chishkin-afk/ripped/backends/users/internal/persistence/postgres"
	userpg "github.com/chishkin-afk/ripped/backends/users/internal/persistence/user"
	httpserver "github.com/chishkin-afk/ripped/backends/users/internal/server/http"
	"github.com/chishkin-afk/ripped/backends/users/internal/server/http/handlers"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type DI struct {
	cfg *config.Config
	log *slog.Logger

	db    *pgxpool.Pool
	cache *redis.Client

	pgRepository    *userpg.Repository
	redisRepository *userredis.Repository
	service         *services.Service
	handlers        *gin.Engine
	server          *httpserver.Server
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

func (di *DI) PGRepository(ctx context.Context) *userpg.Repository {
	if di.pgRepository == nil {
		di.pgRepository = userpg.New(di.Log(), di.DB(ctx))
	}

	return di.pgRepository
}

func (di *DI) RedisRepository(ctx context.Context) *userredis.Repository {
	if di.redisRepository == nil {
		di.redisRepository = userredis.New(di.Log(), di.Cache(ctx))
	}

	return di.redisRepository
}

func (di *DI) Service(ctx context.Context) *services.Service {
	if di.service == nil {
		di.service = services.New(
			di.Log(),
			di.PGRepository(ctx),
			di.RedisRepository(ctx),
		)
	}

	return di.service
}

func (di *DI) Handlers(ctx context.Context) *gin.Engine {
	if di.handlers == nil {
		di.handlers = handlers.New(&di.Config().App, di.Service(ctx))
	}

	return di.handlers
}

func (di *DI) Server(ctx context.Context) *httpserver.Server {
	if di.server == nil {
		server := httpserver.New(
			&di.Config().Server,
			di.Log(),
			di.Handlers(ctx),
		)

		Add(server.Shutdown)

		di.server = server
	}

	return di.server
}
