package pgclient

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func TestGetDataSourceName(t *testing.T) {
	var testCases = []struct {
		name     string
		input    *config.Persistence
		expected string
	}{
		{
			name:     "empty_cfg",
			expected: "",
		},
		{
			name: "default",
			input: &config.Persistence{
				Postgres: config.Postgres{
					Host:    "localhost",
					Port:    5432,
					SSLMode: "disable",
					Credentials: config.Credentials{
						User:     "user",
						Password: "password",
					},
					DB: "database",
				},
			},
			expected: "postgres://user:password@localhost:5432/database?sslmode=disable",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := getDataSourceName(tc.input)
			if got != tc.expected {
				t.Errorf("want %s, got %s", tc.expected, got)
			}
		})
	}
}

func TestMigrate_NilConfig(t *testing.T) {
	err := Migrate(nil)

	if !errors.Is(err, ErrEmptyPersisenceConfig) {
		t.Fatalf("Migrate(nil) error = %v, want ErrEmptyPersisenceConfig", err)
	}
}

func TestMigrate_Integration(t *testing.T) {
	loadTestEnv(t)

	if os.Getenv("RUN_MIGRATION_TESTS") != "1" {
		t.Skip("set RUN_MIGRATION_TESTS=1 to run integration tests")
	}

	host := testEnv("TEST_POSTGRES_HOST", "localhost")
	portText := testEnv("TEST_POSTGRES_PORT", "5433")
	user := testEnv("TEST_POSTGRES_USER", "postgres")
	password := testEnv("TEST_POSTGRES_PASSWORD", "postgres")
	database := testEnv("TEST_POSTGRES_DB", "ripped_test")

	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("parse test postgres port: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	connCfg, err := pgx.ParseConfig("sslmode=disable")
	if err != nil {
		t.Fatalf("parse connection config: %v", err)
	}

	connCfg.Host = host
	connCfg.Port = uint16(port)
	connCfg.User = user
	connCfg.Password = password
	connCfg.Database = database
	connCfg.ConnectTimeout = 5 * time.Second

	conn, err := pgx.ConnectConfig(ctx, connCfg)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := conn.Close(cleanupCtx); err != nil {
			t.Errorf("close test connection: %v", err)
		}
	})

	schema := "migration_test_" + strconv.FormatInt(time.Now().UnixNano(), 10)
	schemaSQL := pgx.Identifier{schema}.Sanitize()

	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schemaSQL); err != nil {
		t.Fatalf("create test schema: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if _, err := conn.Exec(
			cleanupCtx,
			"DROP SCHEMA "+schemaSQL+" CASCADE",
		); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})

	t.Setenv("PGOPTIONS", "-c search_path="+schema)

	migrationsPath := t.TempDir()

	writeMigration(t, migrationsPath, "000001_create_items.up.sql", `
		CREATE TABLE migration_items (
			id BIGINT PRIMARY KEY
		);
	`)

	writeMigration(t, migrationsPath, "000001_create_items.down.sql", `
		DROP TABLE migration_items;
	`)

	cfg := &config.Persistence{
		MigrationsPath: migrationsPath,
		Postgres: config.Postgres{
			Host:    host,
			Port:    port,
			SSLMode: "disable",
			Credentials: config.Credentials{
				User:     user,
				Password: password,
			},
			DB: database,
		},
	}

	t.Run("applies migrations", func(t *testing.T) {
		if err := Migrate(cfg); err != nil {
			t.Fatalf("Migrate() error: %v", err)
		}

		var exists bool

		err := conn.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM information_schema.tables
				WHERE table_schema = $1
				  AND table_name = 'migration_items'
			)
		`, schema).Scan(&exists)
		if err != nil {
			t.Fatalf("check migrated table: %v", err)
		}
		if !exists {
			t.Fatal("migration_items table was not created")
		}
	})

	t.Run("repeated migration succeeds", func(t *testing.T) {
		if err := Migrate(cfg); err != nil {
			t.Fatalf("repeated Migrate() error: %v", err)
		}
	})
}

func TestNewPool_NilConfig(t *testing.T) {
	pool, err := NewPool(context.Background(), nil)

	if pool != nil {
		pool.Close()
		t.Fatal("expected nil pool")
	}
	if !errors.Is(err, ErrEmptyPersisenceConfig) {
		t.Fatalf(
			"NewPool() error = %v, want ErrEmptyPersisenceConfig",
			err,
		)
	}
}

func TestNewPool_Integration(t *testing.T) {
	loadTestEnv(t)

	if os.Getenv("RUN_POSTGRES_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_TESTS=1 to run integration tests")
	}

	port, err := strconv.Atoi(testEnv("TEST_POSTGRES_PORT", "5433"))
	if err != nil {
		t.Fatalf("parse test postgres port: %v", err)
	}
	if port < 1 || port > 65535 {
		t.Fatalf("invalid test postgres port: %d", port)
	}

	cfg := &config.Persistence{
		Postgres: config.Postgres{
			Host:    testEnv("TEST_POSTGRES_HOST", "localhost"),
			Port:    port,
			SSLMode: "disable",
			Credentials: config.Credentials{
				User:     testEnv("TEST_POSTGRES_USER", "postgres"),
				Password: testEnv("TEST_POSTGRES_PASSWORD", "postgres"),
			},
			DB: testEnv("TEST_POSTGRES_DB", "ripped_test"),
			Conns: config.PostgresConns{
				Max:         3,
				MaxIdleTime: time.Minute,
				MaxLifetime: time.Hour,
			},
		},
	}

	t.Run("connects and applies settings", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		pool, err := NewPool(ctx, cfg)
		if err != nil {
			t.Fatalf("NewPool() error: %v", err)
		}
		if pool == nil {
			t.Fatal("expected non-nil pool")
		}
		t.Cleanup(pool.Close)

		got := pool.Config()

		if got.MaxConns != int32(cfg.Postgres.Conns.Max) {
			t.Errorf(
				"MaxConns = %d, want %d",
				got.MaxConns,
				cfg.Postgres.Conns.Max,
			)
		}
		if got.MaxConnIdleTime != cfg.Postgres.Conns.MaxIdleTime {
			t.Errorf(
				"MaxConnIdleTime = %v, want %v",
				got.MaxConnIdleTime,
				cfg.Postgres.Conns.MaxIdleTime,
			)
		}
		if got.MaxConnLifetime != cfg.Postgres.Conns.MaxLifetime {
			t.Errorf(
				"MaxConnLifetime = %v, want %v",
				got.MaxConnLifetime,
				cfg.Postgres.Conns.MaxLifetime,
			)
		}

		var database, user string

		err = pool.QueryRow(
			ctx,
			"SELECT current_database(), current_user",
		).Scan(&database, &user)
		if err != nil {
			t.Fatalf("query through pool: %v", err)
		}

		if database != cfg.Postgres.DB {
			t.Errorf("database = %q, want %q", database, cfg.Postgres.DB)
		}
		if user != cfg.Postgres.Credentials.User {
			t.Errorf(
				"user = %q, want %q",
				user,
				cfg.Postgres.Credentials.User,
			)
		}
	})

	t.Run("canceled context returns error and nil pool", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		pool, err := NewPool(ctx, cfg)

		if pool != nil {
			pool.Close()
			t.Fatal("expected nil pool")
		}
		if !errors.Is(err, context.Canceled) {
			t.Fatalf(
				"NewPool() error = %v, want context.Canceled",
				err,
			)
		}
	})
}

func testEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func writeMigration(t *testing.T, dir, name, content string) {
	t.Helper()

	path := filepath.Join(dir, name)

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write migration %s: %v", name, err)
	}
}

func loadTestEnv(t *testing.T) {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}

	for {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !info.IsDir() {
			if err := godotenv.Load(filepath.Join(dir, ".env")); err != nil {
				t.Fatalf("load root .env: %v", err)
			}
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("find repository root: %v", err)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repository root not found")
		}

		dir = parent
	}
}
