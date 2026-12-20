package redisclient

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/chishkin-afk/ripped/backends/users/internal/config"
	"github.com/chishkin-afk/ripped/backends/users/testhelpers"
)

func TestNewClient_NilConfig(t *testing.T) {
	_, err := NewClient(context.Background(), nil)

	if !errors.Is(err, ErrEmptyCacheConfig) {
		t.Fatalf("NewClient(nil) error = %v, want ErrEmptyCacheConfig", err)
	}
}

func TestNewClient_Integration(t *testing.T) {
	testhelpers.LoadTestEnv(t)

	if os.Getenv("RUN_REDIS_TESTS") != "1" {
		t.Skip("set RUN_REDIS_TESTS=1 to run integration tests")
	}

	portText := testhelpers.TestEnv("TEST_REDIS_PORT", "6379")
	database, _ := strconv.Atoi(testhelpers.TestEnv("TEST_REDIS_DB", "0"))

	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("parse test redis port: %v", err)
	}

	cfg := config.Cache{
		Redis: config.Redis{
			Host: testhelpers.TestEnv("TEST_REDIS_HOST", "localhost"),
			Port: port,
			Credentials: config.Credentials{
				User:     testhelpers.TestEnv("TEST_REDIS_USER", "default"),
				Password: testhelpers.TestEnv("TEST_REDIS_PASSWORD", ""),
			},
			DB: database,
		},
	}

	t.Run("connect test redis", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		client, err := NewClient(ctx, &cfg)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		if client == nil {
			t.Fatalf("expected non-nil client: %v", err)
		}

		t.Cleanup(func() {
			client.Close()
		})
	})
}
